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
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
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
		if _, err = s.Capture(t.Context(), domain.Scope{Include: []string{"service"}}); !errors.Is(err, ErrUnsafe) {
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

func TestLocalRejectsDirectoryRedirectDuringSelection(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"pkg", ".git"} {
		if err := os.Mkdir(filepath.Join(dir, p), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p, "file"), []byte(p), 0600); err != nil {
			t.Fatal(err)
		}
	}
	local := Local{Dir: dir, Policy: Policy{Include: func(p string) bool {
		if p == "pkg/file" {
			if err := os.Rename(filepath.Join(dir, "pkg"), filepath.Join(dir, "retired")); err != nil {
				t.Fatal(err)
			}
			if err := os.Symlink(".git", filepath.Join(dir, "pkg")); err != nil {
				t.Fatal(err)
			}
		}
		return true
	}}}
	session, err := local.Open(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := session.Close(); err != nil {
			t.Error(err)
		}
	}()
	snap, err := session.Capture(t.Context(), domain.Scope{Include: []string{"pkg/file"}})
	if err == nil {
		_ = snap.Close()
		t.Fatal("published substituted directory")
	}
}

type shortSource struct {
	t       *testing.T
	bytes   int
	failure error
}

func (s *shortSource) Read(p []byte) (int, error) {
	if len(p) > chunk {
		s.t.Fatalf("read request %d exceeds %d", len(p), chunk)
	}
	if s.bytes == 0 {
		return 0, s.failure
	}
	n := min(len(p), s.bytes)
	s.bytes -= n
	clear(p[:n])
	return n, nil
}

func TestStagePartialInputAndLostOwnership(t *testing.T) {
	for _, failure := range []error{io.ErrUnexpectedEOF, errors.New("synthetic: no space left")} {
		parent := t.TempDir()
		s, err := newStage(WithParent(t.Context(), parent), "")
		if err != nil {
			t.Fatal(err)
		}
		err = s.Add(t.Context(), "file", &shortSource{t, chunk + 1, failure}, 2*chunk)
		if !errors.Is(err, ErrRead) || len(s.entries) != 0 {
			t.Fatal(err)
		}
		for name, want := range map[string]os.FileMode{".": 0700, "files": 0700, "files/file": 0600} {
			info, e := s.root.Stat(name)
			if e != nil || info.Mode().Perm() != want {
				t.Fatal(name, info, e)
			}
		}
		if err = os.Rename(s.dir, s.dir+"-lost"); err != nil {
			t.Fatal(err)
		}
		if err = os.Mkdir(s.dir, 0700); err != nil {
			t.Fatal(err)
		}
		for range 2 {
			if !errors.Is(s.Close(), ErrCleanup) {
				t.Fatal("lost cleanup failure")
			}
		}
		if _, err = os.Stat(s.dir); err != nil {
			t.Fatal("removed foreign directory")
		}
	}
}

func TestPublishChecksStagedIdentity(t *testing.T) {
	parent := t.TempDir()
	s, err := newStage(WithParent(t.Context(), parent), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if err = s.Add(t.Context(), "a", strings.NewReader(""), 0); err != nil {
		t.Fatal(err)
	}
	if err = os.Rename(s.dir, s.dir+"-lost"); err != nil {
		t.Fatal(err)
	}
	if _, err = s.Seal(t.Context(), "revision"); !errors.Is(err, ErrUnsafe) {
		t.Fatal("published replaced root", err)
	}
}

func TestAbandonOwnerRetainsLeasedStorage(t *testing.T) {
	parent := t.TempDir()
	snap, err := (Local{Dir: t.TempDir()}).Capture(WithParent(t.Context(), parent))
	if err != nil {
		t.Fatal(err)
	}
	if err = AbandonOwner(snap); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(filepath.Join(parent, "snapshot", "manifest")); err != nil {
		t.Fatal(err)
	}
	if _, _, err = snap.ReadConfig(t.Context()); !errors.Is(err, ErrUnsafe) {
		t.Fatal("retained reader")
	}
}

func TestIndependentStreamsDrainBeforeClose(t *testing.T) {
	s, err := newStage(WithParent(t.Context(), t.TempDir()), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	for _, name := range []string{"a", "b", "c", "d"} {
		if err = s.Add(t.Context(), name, &shortSource{t, 1 << 20, io.EOF}, 1<<20); err != nil {
			t.Fatal(err)
		}
	}
	snap, err := s.Seal(t.Context(), "revision")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	var reached sync.WaitGroup
	reached.Add(4)
	together := make(chan struct{})
	go func() { reached.Wait(); close(together) }()
	err = snap.WalkIndependent(ctx, func(_ string, _ int64, r io.Reader) error {
		reached.Done()
		select {
		case <-together:
		case <-ctx.Done():
			return ctx.Err()
		}
		_, e := io.Copy(io.Discard, r)
		return e
	})
	if err != nil {
		t.Fatal(err)
	}
}
