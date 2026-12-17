package storage

import (
	"bytes"
	"context"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestAccounting(t *testing.T) {
	b, e := New(t.TempDir(), 1, 0)
	if e != nil {
		t.Fatal(e)
	}
	b.ceiling = Margin + 100
	b.free = func() int64 { return Margin + 100 }
	for _, n := range []int64{-1, math.MaxInt64} {
		if _, e = b.Estimate(n); e == nil {
			t.Fatal(n)
		}
	}
	c := b.NewCharge()
	if e = c.Add(80); e != nil {
		t.Fatal(e)
	}
	b.free = func() int64 { return Margin + 20 }
	if e = c.update(80); e != nil {
		t.Fatal(e)
	}
	x, e := b.Acquire(context.Background(), 20)
	if e != nil {
		t.Fatal(e)
	}
	if _, e = b.Acquire(context.Background(), 21); !errors.Is(e, ErrLimit) {
		t.Fatal(e)
	}
	if e = x.Release(nil); e != nil {
		t.Fatal(e)
	}
}

func TestSlotWaitCancellationAndClose(t *testing.T) {
	b, e := New(t.TempDir(), 2, Margin+100)
	if e != nil {
		t.Fatal(e)
	}
	first, e := b.Acquire(t.Context(), 70)
	if e != nil {
		t.Fatal(e)
	}
	run := func(ctx context.Context, size int64) <-chan error {
		done := make(chan error, 1)
		go func() {
			c, e := b.Acquire(ctx, size)
			if e == nil {
				e = c.Release(nil)
			}
			done <- e
		}()
		return done
	}
	wait := func(n int) {
		t.Helper()
		deadline := time.Now().Add(2 * time.Second)
		for time.Now().Before(deadline) {
			b.mu.Lock()
			got := len(b.queue)
			b.mu.Unlock()
			if got == n {
				return
			}
			runtime.Gosched()
		}
		t.Fatal("request did not wait")
	}
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	expensive := run(ctx, 50)
	wait(1)
	small := run(t.Context(), 10)
	wait(2)
	cancel()
	if !errors.Is(<-expensive, context.Canceled) {
		t.Fatal("cancellation lost")
	}
	if e = <-small; e != nil {
		t.Fatal(e)
	}
	next := run(t.Context(), 60)
	wait(1)
	b.Close()
	if !errors.Is(<-next, ErrLimit) {
		t.Fatal("waiter survived close")
	}
	if e = first.Release(nil); e != nil {
		t.Fatal(e)
	}
}
func TestCeilingGrowthAndShrinkage(t *testing.T) {
	for _, limit := range []int64{0, 1 << 30} {
		b, e := New(t.TempDir(), 2, limit)
		if e != nil {
			t.Fatal(e)
		}
		b.free = func() int64 { return 100 << 30 }
		ceiling := b.Ceiling()
		if ceiling > Maximum || limit != 0 && ceiling > limit {
			t.Fatal(ceiling)
		}
		c := b.NewCharge()
		if e = c.Add(ceiling - Margin); e != nil {
			t.Fatal(e)
		}
		if e = c.update(ceiling - Margin + 1); !errors.Is(e, ErrLimit) {
			t.Fatal(e)
		}
	}
	b, e := New(t.TempDir(), 1, 0)
	if e != nil {
		t.Fatal(e)
	}
	b.free = func() int64 { return Margin + 1 }
	if _, e = b.Acquire(t.Context(), 2); !errors.Is(e, ErrLimit) {
		t.Fatal(e)
	}
}

func TestVolumePolicy(t *testing.T) {
	for _, tc := range []struct{ free, limit, want int64 }{
		{100 << 30, 0, 4 << 30}, {2 << 30, 0, 2 << 30}, {2 << 30, 1 << 30, 1 << 30}, {-1, 0, 0}, {100 << 30, -1, 0}, {Margin, 0, 0},
	} {
		free := tc.free
		b, err := newBudget("root", 2, tc.limit, func(path string) (int64, int64, int64) {
			if path == "other" {
				return free, 4096, 2
			}
			return free, 4096, 1
		})
		if tc.want == 0 {
			if !errors.Is(err, ErrLimit) {
				t.Fatal(tc, err)
			}
			continue
		}
		if err != nil || b.Ceiling() != tc.want {
			t.Fatal(tc, err)
		}
		for _, item := range []struct{ n, want int64 }{{0, 4096}, {1, 8192}, {4096, 8192}, {4097, 12288}} {
			if n, e := b.Estimate(item.n); e != nil || n != item.want {
				t.Fatal(n, e)
			}
		}
		free = 100 << 30
		if b.Capacity(tc.want-Margin) != 1 {
			t.Fatal("growth raised initial ceiling")
		}
		if err = b.Check("other"); !errors.Is(err, ErrLimit) {
			t.Fatal(err)
		}
	}
}

func TestExactSpaceDuringConcurrentMaterialization(t *testing.T) {
	const slot = 1 << 20
	parent := t.TempDir()
	b, err := New(parent, 2, Margin+2*slot)
	if err != nil {
		t.Fatal(err)
	}
	var external int64
	b.free = func() int64 {
		n, e := measure(parent, b.device)
		if e != nil {
			t.Fatal(e)
		}
		info, e := os.Stat(parent)
		if e != nil {
			t.Fatal(e)
		}
		return Margin + 2*slot - (n - allocated(info, b.device)) - external
	}
	first, err := b.Acquire(t.Context(), slot)
	if err != nil {
		t.Fatal(err)
	}
	materialize := func(c *Charge, name string) string {
		dir := filepath.Join(parent, name)
		finish := c.BeginDirectory()
		if err := os.Mkdir(dir, 0700); err != nil {
			t.Fatal(err)
		}
		id, e := os.Lstat(dir)
		if e != nil {
			t.Fatal(e)
		}
		finish(dir, id)
		if e = os.WriteFile(filepath.Join(dir, "payload"), bytes.Repeat([]byte{1}, 64<<10), 0600); e != nil {
			t.Fatal(e)
		}
		return dir
	}
	one := materialize(first, "restoring")
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	second, err := b.Acquire(ctx, slot)
	if err != nil {
		t.Fatal("double debit on admission", err)
	}
	two := materialize(second, "creating")
	if err = first.Observe(one); err != nil {
		t.Fatal("double debit during write", err)
	}
	if err = os.WriteFile(filepath.Join(one, "new"), bytes.Repeat([]byte{2}, 128<<10), 0600); err != nil {
		t.Fatal(err)
	}
	if err = second.Observe(two); err != nil {
		t.Fatal("double debit after growth", err)
	}
	external = 4096
	if err = first.Observe(one); !errors.Is(err, ErrLimit) {
		t.Fatal("ignored external writer", err)
	}
}

func TestCacheRootSubstitution(t *testing.T) {
	parent := t.TempDir()
	b, err := New(parent, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(parent, "cache")
	if err = b.ReserveCaches(path); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err = b.ObserveCaches(); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(path, path+".old"); err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(path, 0700); err != nil {
		t.Fatal(err)
	}
	if err = b.ObserveCaches(); !errors.Is(err, ErrLimit) {
		t.Fatal("cache replacement accepted", err)
	}
}
