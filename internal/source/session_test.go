package source

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

func TestSessionDrift(t *testing.T) {
	for _, initial := range []string{"", "first"} {
		dir := t.TempDir()
		write := func(s string) {
			if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"), []byte(s), 0600); err != nil {
				t.Fatal(err)
			}
		}
		if initial != "" {
			write(initial)
		}
		s, err := (Local{Dir: dir}).Open(t.Context())
		if err != nil {
			t.Fatal(err)
		}
		b, ok, err := s.ReadConfig(t.Context())
		if err != nil || ok != (initial != "") || string(b) != initial {
			t.Fatal(err)
		}
		write("second")
		if _, err = s.Capture(t.Context()); !errors.Is(err, ErrUnsafe) {
			t.Fatal(err)
		}
		if err = s.Close(); err != nil {
			t.Fatal(err)
		}
	}
}
func TestPrivateSnapshot(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "a"), []byte("abc"), 0600); err != nil {
		t.Fatal(err)
	}
	l := Local{Dir: dir, Policy: Policy{Include: func(string) bool { return true }}}
	if _, err := l.Capture(WithParent(t.Context(), dir)); !errors.Is(err, ErrUnsafe) {
		t.Fatal(err)
	}
	parent := t.TempDir()
	snap, err := l.Capture(WithParent(t.Context(), parent))
	if err != nil {
		t.Fatal(err)
	}
	if err = os.RemoveAll(dir); err != nil {
		t.Fatal(err)
	}
	d, err := Describe(snap)
	if err != nil {
		t.Fatal(err)
	}
	borrowed, err := Borrow(t.Context(), parent, d)
	if err != nil {
		t.Fatal(err)
	}
	var wg sync.WaitGroup
	for range 4 {
		wg.Go(func() {
			if e := borrowed.Walk(t.Context(), func(_ string, _ int64, r io.Reader) error {
				var b strings.Builder
				_, e := io.Copy(&b, r)
				if b.String() != "abc" {
					t.Error(b.String())
				}
				return e
			}); e != nil {
				t.Error(e)
			}
		})
	}
	wg.Wait()
	if err = borrowed.Close(); err != nil {
		t.Fatal(err)
	}
	if err = os.WriteFile(filepath.Join(parent, "snapshot", "files", "a"), []byte("xyz"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err = Borrow(context.Background(), parent, d); err == nil {
		t.Fatal("accepted altered content")
	}
	if err = errors.Join(snap.Close(), snap.Close()); err != nil {
		t.Fatal(err)
	}
}
