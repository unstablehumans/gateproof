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

	"golang.org/x/sys/unix"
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
	roots := map[string]root{}
	var want int64
	for _, path := range []string{a, b, file, symlink} {
		st, err := os.Lstat(path)
		if err != nil {
			t.Fatal(err)
		}
		if st.IsDir() {
			roots[path] = root{info: st}
		}
		want += st.Sys().(*syscall.Stat_t).Blocks * 512
	}
	n, _, err := occupied(t.Context(), roots)
	if err != nil || n != want {
		t.Fatalf("size %d want %d err %v", n, want, err)
	}
	delete(roots, b)
	if _, _, err := occupied(t.Context(), roots); err == nil {
		t.Fatal("accepted external hard link")
	}
	cancelled, stop := context.WithCancel(t.Context())
	stop()
	if _, _, err := occupied(cancelled, roots); !errors.Is(err, context.Canceled) {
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
	if _, _, err := occupied(t.Context(), map[string]root{dir: {info: st}}); err == nil {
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
	roots := map[string]root{dir: {info: st}}
	b.ReportAllocs()
	for b.Loop() {
		if _, _, err := occupied(b.Context(), roots); err != nil {
			b.Fatal(err)
		}
	}
}

func TestLayout(t *testing.T) {
	dir := t.TempDir()
	var want Breakdown
	files := map[string]*int64{
		"snapshot/objects":                      &want.AcquisitionBytes,
		"snapshot/files/build/file":             &want.SnapshotBytes,
		"snapshot/manifest":                     &want.SnapshotBytes,
		"work/assessment-a/workspace-a/mod/a":   &want.WorkspaceBytes,
		"work/assessment-a/workspace-b/build/b": &want.WorkspaceBytes,
		"work/assessment-a/command-c/home/file": &want.TemporaryBytes,
		"work/mod/pkg":                          &want.DependencyCacheBytes,
		"work/build/object":                     &want.BuildCacheBytes,
		"work/review.yaml":                      &want.OtherBytes,
		"unclassified":                          &want.OtherBytes,
	}
	for name := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, make([]byte, 8192), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Link(filepath.Join(dir, "work/mod/pkg"), filepath.Join(dir, "work/build/linked")); err != nil {
		t.Fatal(err)
	}
	files["work/mod/pkg"] = &want.OtherBytes
	if err := os.Link(filepath.Join(dir, "work/build/object"), filepath.Join(dir, "work/build/same")); err != nil {
		t.Fatal(err)
	}
	roots := map[string]root{}
	check := func() {
		t.Helper()
		want = Breakdown{}
		for name, allocation := range files {
			st, err := os.Lstat(filepath.Join(dir, name))
			if err != nil {
				t.Fatal(err)
			}
			*allocation += st.Sys().(*syscall.Stat_t).Blocks * 512
			if name == "" {
				roots[dir] = root{info: st, layout: JobLayout(Caches{Dependency: "mod", Build: "build"})}
			}
		}
		n, b, err := occupied(t.Context(), roots)
		if err != nil || b == nil || *b != want || !b.matches(&n) {
			t.Fatalf("got %+v (%d), want %+v err %v", b, n, want, err)
		}
	}
	for _, name := range []string{"", "work", "work/assessment-a"} {
		files[name] = &want.OtherBytes
	}
	for _, name := range []string{"snapshot", "snapshot/files", "snapshot/files/build"} {
		files[name] = &want.SnapshotBytes
	}
	for _, name := range []string{"workspace-a", "workspace-a/mod", "workspace-b", "workspace-b/build"} {
		files["work/assessment-a/"+name] = &want.WorkspaceBytes
	}
	files["work/build"] = &want.BuildCacheBytes
	files["work/mod"] = &want.DependencyCacheBytes
	files["work/assessment-a/command-c"] = &want.TemporaryBytes
	files["work/assessment-a/command-c/home"] = &want.TemporaryBytes
	check()
	if err := os.RemoveAll(filepath.Join(dir, "work/assessment-a/command-c")); err != nil {
		t.Fatal(err)
	}
	for name, p := range files {
		if p == &want.TemporaryBytes {
			delete(files, name)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "work/build/object"), make([]byte, 65536), 0600); err != nil {
		t.Fatal(err)
	}
	check()
}

func TestLinkOrderAndAllocationLimit(t *testing.T) {
	for _, roles := range [][]role{{dependency, build, dependency}, {build, dependency, build}, {other, build, dependency}} {
		w := diskWalk{volume: &syscall.Stat_t{}, links: map[uint64]linked{}}
		st := unix.Stat_t{Nlink: 3, Blocks: 4}
		for _, r := range roles {
			if err := w.count(&st, r); err != nil {
				t.Fatal(err)
			}
		}
		if w.total != 2048 || w.details != (Breakdown{OtherBytes: 2048}) {
			t.Fatalf("%v: %+v", roles, w.details)
		}
		if w.count(&unix.Stat_t{Nlink: 1, Blocks: 1<<44 - 1}, other) == nil {
			t.Fatal("accepted aggregate overflow")
		}
	}
}
