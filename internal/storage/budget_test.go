package storage

import (
	"context"
	"errors"
	"math"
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
