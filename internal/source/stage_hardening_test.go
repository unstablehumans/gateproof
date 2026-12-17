package source

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestSessionReadConfigRespectsCallerDeadline(t *testing.T) {
	c, stop := (Policy{}).start(t.Context())
	defer stop()
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	deadline, _ := ctx.Deadline()
	s := &session{
		capture: c,
		cancel:  stop,
		read: func(readCtx context.Context) ([]byte, bool, error) {
			got, ok := readCtx.Deadline()
			if !ok || !got.Equal(deadline) {
				t.Errorf("read deadline = %v, want %v", got, deadline)
			}
			cancel()
			select {
			case <-readCtx.Done():
				return nil, false, readCtx.Err()
			case <-time.After(100 * time.Millisecond):
				return []byte("late"), true, nil
			}
		},
		release: func() error { return ErrCleanup },
	}
	if data, present, err := s.ReadConfig(ctx); !errors.Is(err, context.Canceled) || present || data != nil {
		t.Errorf("late result = %q, present = %t, error = %v", data, present, err)
	}
	if err := s.Close(); !errors.Is(err, ErrCleanup) {
		t.Fatalf("close error = %v", err)
	}
}

func TestCaptureFailurePreservesCleanupOnCancellation(t *testing.T) {
	c, cancel := (Policy{}).start(t.Context())
	cancel()
	err := c.failure(errors.Join(ErrRead, ErrCleanup))
	if !errors.Is(err, context.Canceled) || !errors.Is(err, ErrCleanup) {
		t.Fatalf("failure = %v", err)
	}
}

func TestBorrowRejectsManifestLinks(t *testing.T) {
	for _, test := range []struct {
		name string
		link func(oldname, newname string) error
	}{
		{name: "symbolic", link: func(oldname, newname string) error { return os.Symlink(filepath.Base(oldname), newname) }},
		{name: "hard", link: os.Link},
	} {
		t.Run(test.name, func(t *testing.T) {
			parent := t.TempDir()
			s, err := newStage(WithParent(t.Context(), parent), "")
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := s.Close(); err != nil {
					t.Error(err)
				}
			}()
			if err := s.Add(t.Context(), "file", strings.NewReader("a"), 1); err != nil {
				t.Fatal(err)
			}
			_, err = s.Seal(t.Context(), "revision")
			if err != nil {
				t.Fatal(err)
			}
			manifest := filepath.Join(s.dir, "manifest")
			same := filepath.Join(s.dir, "same")
			if err := os.Rename(manifest, same); err != nil {
				t.Fatal(err)
			}
			if err := test.link(same, manifest); err != nil {
				t.Skipf("cannot create %s link: %v", test.name, err)
			}
			borrowed, err := Borrow(t.Context(), parent, s.descriptor)
			defer func() { _ = borrowed.Close() }()
			if !errors.Is(err, ErrUnsafe) {
				t.Errorf("linked manifest accepted: %v", err)
			}
		})
	}
}

func TestBorrowCanceledWhileReadingManifest(t *testing.T) {
	parent := t.TempDir()
	s, err := newStage(WithParent(t.Context(), parent), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if err := s.Add(t.Context(), "a", strings.NewReader("a"), 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Seal(t.Context(), "revision"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	borrowed, err := Borrow(ctx, parent, s.descriptor)
	defer func() { _ = borrowed.Close() }()
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("borrow error = %v", err)
	}
}

func TestNewStageRejectsAncestorAlias(t *testing.T) {
	original := t.TempDir()
	sub := filepath.Join(original, "inside")
	if err := os.Mkdir(sub, 0700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(filepath.Dir(original), "alias")
	if err := os.Symlink(original, alias); err != nil {
		t.Skipf("cannot create symbolic link: %v", err)
	}
	s, err := newStage(WithParent(t.Context(), filepath.Join(alias, "inside")), original)
	if s != nil {
		t.Cleanup(func() { _ = s.Close() })
	}
	if !errors.Is(err, ErrUnsafe) {
		t.Fatalf("created stage inside checkout: %v", err)
	}
	if _, err := os.Stat(filepath.Join(sub, "snapshot")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("stage directory exists: %v", err)
	}
}

func TestReadConfigRejectsFileSymlinkToOriginalInode(t *testing.T) {
	s, err := newStage(WithParent(t.Context(), t.TempDir()), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if err := s.Add(t.Context(), configName, strings.NewReader("a"), 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Seal(t.Context(), "revision"); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(s.dir, "files", configName)
	replacement := filepath.Join(s.dir, "retained")
	if err := os.Rename(file, replacement); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("../retained", file); err != nil {
		t.Skipf("cannot create symbolic link: %v", err)
	}
	if _, _, err := s.ReadConfig(t.Context()); !errors.Is(err, ErrUnsafe) {
		t.Fatalf("ReadConfig accepted file symlink: %v", err)
	}
}

type manifestChangeContext struct {
	context.Context
	onSecondCheck func()
	checks        int
}

func (c *manifestChangeContext) Err() error {
	c.checks++
	if c.checks == 2 {
		c.onSecondCheck()
	}
	return c.Context.Err()
}

func TestBorrowRejectsManifestChangedDuringRead(t *testing.T) {
	parent := t.TempDir()
	s, err := newStage(WithParent(t.Context(), parent), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = s.Close() }()
	if err := s.Add(t.Context(), "a", strings.NewReader("a"), 1); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Seal(t.Context(), "revision"); err != nil {
		t.Fatal(err)
	}
	old, err := s.root.ReadFile("manifest")
	if err != nil {
		t.Fatal(err)
	}
	changed := strings.Replace(string(old), `"Name":"a"`, `"Name":"b"`, 1)
	if changed == string(old) {
		t.Fatal("fixture manifest was unchanged")
	}
	ctx := &manifestChangeContext{Context: t.Context(), onSecondCheck: func() {
		if err := s.root.WriteFile("manifest", []byte(changed), 0600); err != nil {
			t.Fatal(err)
		}
		dir := filepath.Join(s.dir, "files")
		if err := os.Rename(filepath.Join(dir, "a"), filepath.Join(dir, "b")); err != nil {
			t.Fatal(err)
		}
	}}
	borrowed, err := Borrow(ctx, parent, s.descriptor)
	defer func() { _ = borrowed.Close() }()
	if !errors.Is(err, ErrUnsafe) || ctx.checks < 2 {
		t.Fatalf("changed manifest accepted: %v", err)
	}
}
