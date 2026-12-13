//go:build linux || darwin

package workspace

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"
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
	if _, err := Files(t.Context(), w); err == nil {
		t.Fatal("accepted named pipe")
	}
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
	if _, err := Files(t.Context(), w); err == nil {
		t.Fatal("snapshot read an external hard link")
	}
}
