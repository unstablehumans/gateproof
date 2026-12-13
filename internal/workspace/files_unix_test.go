//go:build linux || darwin

package workspace

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"

	"github.com/unstablehumans/gateproof/internal/execution"
)

func TestEntryBoundaries(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(t.Context(), map[string][]byte{"a": {0}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(w.Root(), "A")); err == nil {
		if _, err := m.Create(t.Context(), map[string][]byte{"a": {0}, "A": {1}}); err == nil {
			t.Error("accepted a host alias")
		}
	}
	if err := syscall.Mkfifo(filepath.Join(w.Root(), "fifo"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err = Files(t.Context(), w)
	requireInvalidEntry(t, err, "fifo")
}

func TestCopyRejectsExternalHardLink(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	outside := filepath.Join(t.TempDir(), "external")
	if err := os.WriteFile(outside, []byte("synthetic"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(outside, filepath.Join(w.Root(), "alias")); err != nil {
		t.Fatal(err)
	}
	_, err = Files(t.Context(), w)
	requireInvalidEntry(t, err, "alias")
}

func requireInvalidEntry(t *testing.T, err error, name string) {
	t.Helper()
	var pathErr *fs.PathError
	if !errors.As(err, &pathErr) || pathErr.Op != "open" || pathErr.Path != name || !errors.Is(err, fs.ErrInvalid) {
		t.Fatalf("want invalid entry at %q, got %v", name, err)
	}
}

func TestCopyIdentifiesNestedSymlink(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(t.Context(), map[string][]byte{"nested/file": {0}})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("file", filepath.Join(w.Root(), "nested/link")); err != nil {
		t.Fatal(err)
	}
	_, err = Files(t.Context(), w)
	requireInvalidEntry(t, err, "nested/link")
}

func TestClosePreservesPrivateParentFailure(t *testing.T) {
	m, dir, err := NewAssessment(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	leftover := filepath.Join(dir, "leftover")
	if err := os.WriteFile(leftover, nil, 0600); err != nil {
		t.Fatal(err)
	}
	err = m.Close()
	if !errors.Is(err, execution.ErrCleanup) || !errors.Is(err, syscall.ENOTEMPTY) || strings.Contains(err.Error(), filepath.Dir(dir)) {
		t.Fatalf("want cleanup cause without host path, got %v", err)
	}
	if err := os.Remove(leftover); err != nil {
		t.Fatal(err)
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestOpenRejectsReplacedEntryByName(t *testing.T) {
	root, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if err := root.WriteFile("target", nil, 0600); err != nil {
		t.Fatal(err)
	}
	info, err := root.Lstat("target")
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Rename("target", "original"); err != nil {
		t.Fatal(err)
	}
	if err := root.WriteFile("target", nil, 0600); err != nil {
		t.Fatal(err)
	}
	_, err = openChecked(root, "target", info)
	requireInvalidEntry(t, err, "target")
}
