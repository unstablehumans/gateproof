//go:build linux || darwin

package usage

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
)

func TestOccupiedBlocks(t *testing.T) {
	a, b, out := t.TempDir(), t.TempDir(), t.TempDir()
	file := filepath.Join(a, "sparse")
	link := filepath.Join(b, "other")
	symlink := filepath.Join(b, "link")
	for _, err := range []error{
		os.WriteFile(file, []byte("x"), 0600), os.Truncate(file, 1<<28),
		os.Link(file, link), os.Symlink(out, symlink), os.WriteFile(filepath.Join(out, "outside"), make([]byte, 8192), 0600),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	roots := map[string]os.FileInfo{}
	var want int64
	for _, path := range []string{a, b, file, symlink} {
		st, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if st.IsDir() {
			roots[path] = st
		}
		want += st.Sys().(*syscall.Stat_t).Blocks * 512
	}
	n, err := occupied(t.Context(), roots)
	if err != nil || n != want {
		t.Fatalf("size %d want %d err %v", n, want, err)
	}
	delete(roots, b)
	if _, err := occupied(t.Context(), roots); err == nil {
		t.Fatal("accepted external hard link")
	}
	cancelled, stop := context.WithCancel(t.Context())
	stop()
	if _, err := occupied(cancelled, roots); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled: %v", err)
	}
}

func TestOccupiedRejectsReplacedRoot(t *testing.T) {
	dir := t.TempDir()
	st, err := os.Stat(dir)
	if err != nil {
		t.Fatal(err)
	}
	replaced := filepath.Join(t.TempDir(), "renamed")
	if err := os.Rename(dir, replaced); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(dir, 0700); err != nil {
		t.Fatal(err)
	}
	if _, err := occupied(t.Context(), map[string]os.FileInfo{dir: st}); err == nil {
		t.Fatal("accepted replaced directory")
	}
}

func BenchmarkOccupied10000Files(b *testing.B) {
	dir := b.TempDir()
	for i := range 10000 {
		if err := os.WriteFile(filepath.Join(dir, strconv.Itoa(i)), []byte("x"), 0600); err != nil {
			b.Fatal(err)
		}
	}
	st, err := os.Stat(dir)
	if err != nil {
		b.Fatal(err)
	}
	roots := map[string]os.FileInfo{dir: st}
	b.ReportAllocs()
	for b.Loop() {
		if _, err := occupied(b.Context(), roots); err != nil {
			b.Fatal(err)
		}
	}
}
