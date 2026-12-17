package workspace

import (
	"bytes"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/execution"
)

func TestCreatePrivateIndependentCopies(t *testing.T) {
	parent := t.TempDir()
	source := filepath.Join(parent, "source")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(source, "original"), []byte("source"), 0o600); err != nil {
		t.Fatal(err)
	}
	m, err := New(filepath.Join(parent, "scratch"), source)
	if err != nil {
		t.Fatal(err)
	}
	a, err := m.Create(context.Background(), map[string][]byte{"nested/file": []byte("bytes")})
	if err != nil {
		t.Fatal(err)
	}
	b, err := m.Create(context.Background(), map[string][]byte{"nested/file": []byte("bytes")})
	if err != nil {
		t.Fatal(err)
	}
	if a.Root() == b.Root() {
		t.Fatal("workspaces share a root")
	}
	info, err := os.Stat(a.Root())
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm()&0o077 != 0 {
		t.Fatalf("workspace mode %o is not private", info.Mode().Perm())
	}
	got, err := a.ReadFile("nested/file")
	if err != nil || string(got) != "bytes" {
		t.Fatalf("read = %q, %v", got, err)
	}
	if err := a.WriteFile("nested/file", []byte("changed"), 0o600); err != nil {
		t.Fatal(err)
	}
	got, err = b.ReadFile("nested/file")
	if err != nil || string(got) != "bytes" {
		t.Fatalf("second copy = %q, %v", got, err)
	}
	got, err = os.ReadFile(filepath.Join(source, "original")) //nolint:gosec // test fixture path is controlled
	if err != nil || string(got) != "source" {
		t.Fatalf("source = %q, %v", got, err)
	}
	if err := m.Release(context.Background(), a); err != nil {
		t.Fatal(err)
	}
	if err := m.Release(context.Background(), b); err != nil {
		t.Fatal(err)
	}
}

func TestRejectsSourceOverlap(t *testing.T) {
	parent := t.TempDir()
	source := filepath.Join(parent, "project")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := New(filepath.Join(source, "scratch"), source); err == nil {
		t.Fatal("expected overlapping parent rejection")
	}
}

func TestRejectsUnsafeEntries(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	for _, files := range []map[string][]byte{{"../escape": []byte("x")}, {"a/../b": []byte("x")}, {"a\\b": []byte("x")}} {
		if _, err := m.Create(context.Background(), files); err == nil {
			t.Fatalf("accepted unsafe paths: %v", files)
		}
	}
}

func TestCreateRejectsCollisionsAndRollsBack(t *testing.T) {
	parent := t.TempDir()
	m, err := New(parent, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, files := range []map[string][]byte{{"node": []byte("file"), "node/child": []byte("child")}, {"node/child": []byte("child"), "node": []byte("file")}} {
		if _, err := m.Create(context.Background(), files); err == nil {
			t.Fatalf("accepted file-directory collision: %v", files)
		}
	}
	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("partial workspaces remain: %v", entries)
	}
}

func TestReleaseOwnershipAndCloseRetry(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(context.Background(), map[string][]byte{"file": []byte("x")})
	if err != nil {
		t.Fatal(err)
	}
	other, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	if err := other.Release(context.Background(), w); err == nil {
		t.Fatal("released foreign workspace")
	}
	if err := m.Release(context.Background(), w); err != nil {
		t.Fatal(err)
	}
	if err := m.Release(context.Background(), w); err != nil {
		t.Fatalf("second release: %v", err)
	}
	w, err = m.Create(context.Background(), map[string][]byte{"file": []byte("x")})
	if err != nil {
		t.Fatal(err)
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(w.Root()); !os.IsNotExist(err) {
		t.Fatalf("Close left workspace: %v", err)
	}
}

func TestReleaseRemovesGateLeftReadOnlyTree(t *testing.T) {
	// A gate can leave a read-only directory tree behind, the way the Go
	// module cache does; release still removes the owned tree.
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(context.Background(), map[string][]byte{"file": []byte("x")})
	if err != nil {
		t.Fatal(err)
	}
	cache := filepath.Join(w.Root(), "home", "go", "pkg", "mod", "cache")
	dirs := []string{
		filepath.Join(w.Root(), "home", "go", "pkg", "mod"),
		filepath.Join(w.Root(), "home", "go", "pkg", "mod", "cache"),
		cache,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(cache, "x.zip"), []byte("payload"), 0o444); err != nil { //nolint:gosec // G306: module cache files are read-only
		t.Fatal(err)
	}
	for _, dir := range dirs {
		if err := os.Chmod(dir, 0o555); err != nil { //nolint:gosec // G302: the module cache layout is read-only
			t.Fatal(err)
		}
	}

	if err := m.Release(context.Background(), w); err != nil {
		t.Fatalf("release failed with a read-only tree: %v", err)
	}
	if _, err := os.Stat(w.Root()); !os.IsNotExist(err) {
		t.Fatalf("release left workspace: %v", err)
	}
}

func TestFilesRejectsLinkAndCopiesBytes(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(context.Background(), map[string][]byte{"file": []byte("safe")})
	if err != nil {
		t.Fatal(err)
	}
	files, err := Files(context.Background(), w)
	if err != nil {
		t.Fatal(err)
	}
	files["file"][0] = 'X'
	got, err := w.ReadFile("file")
	if err != nil || string(got) != "safe" {
		t.Fatalf("workspace changed through copy: %q, %v", got, err)
	}
	outside := filepath.Join(t.TempDir(), "sentinel")
	if err := os.WriteFile(outside, []byte("untouched"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outside, filepath.Join(w.Root(), "link")); err != nil {
		t.Skipf("symlink unavailable: %v", err)
	}
	if _, err := Files(context.Background(), w); err == nil {
		t.Fatal("snapshot accepted a symlink")
	}
	gotRaw, err := os.ReadFile(outside) //nolint:gosec // test fixture path is controlled
	if err != nil || string(gotRaw) != "untouched" {
		t.Fatalf("external sentinel changed: %q, %v", gotRaw, err)
	}
}

func TestCancelledCreateDoesNotAllocate(t *testing.T) {
	parent := t.TempDir()
	m, err := New(parent, "")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, err := m.Create(ctx, map[string][]byte{"file": []byte("x")}); err == nil {
		t.Fatal("Create accepted cancelled context")
	}
	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("cancelled Create allocated entries: %v", entries)
	}
}

func TestRejectOverlapBeforeCreatingParent(t *testing.T) {
	base := t.TempDir()
	source := filepath.Join(base, "source")
	if err := os.Mkdir(source, 0o700); err != nil {
		t.Fatal(err)
	}
	parent := filepath.Join(source, "missing", "scratch")
	if _, err := New(parent, source); err == nil {
		t.Fatal("accepted parent inside source")
	}
	if _, err := os.Lstat(filepath.Join(source, "missing")); !os.IsNotExist(err) {
		t.Fatalf("overlap check modified source: %v", err)
	}
}

func TestReleaseAfterCancellationAndProtectsReplacementRoot(t *testing.T) {
	parent := t.TempDir()
	m, err := New(parent, "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(context.Background(), map[string][]byte{"file": []byte("owned")})
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := m.Release(ctx, w); err != nil {
		t.Fatalf("release after cancellation: %v", err)
	}

	w, err = m.Create(context.Background(), map[string][]byte{"file": []byte("owned")})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(w.Root(), w.Root()+"-moved"); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(w.Root(), 0o700); err != nil {
		t.Fatal(err)
	}
	sentinel := filepath.Join(w.Root(), "keep")
	if err := os.WriteFile(sentinel, []byte("preserve"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := m.Release(context.Background(), w); err == nil {
		t.Fatal("released substituted root")
	} else if !errors.Is(err, execution.ErrCleanup) {
		t.Fatalf("cleanup error is not classifiable: %v", err)
	}
	got, err := os.ReadFile(sentinel) //nolint:gosec // test fixture path is controlled
	if err != nil || string(got) != "preserve" {
		t.Fatalf("replacement root was modified: %q, %v", got, err)
	}
	if err := m.Close(); err == nil {
		t.Fatal("Close did not report substituted root")
	} else if !errors.Is(err, execution.ErrCleanup) {
		t.Fatalf("Close error is not classifiable: %v", err)
	}
}

type cancelAfterFile struct {
	context.Context
	parent string
}

func (c cancelAfterFile) Err() error {
	matches, _ := filepath.Glob(filepath.Join(c.parent, "workspace-*", "first"))
	if len(matches) > 0 {
		return context.Canceled
	}
	return nil
}
func TestRollbackDuringCopy(t *testing.T) {
	parent := t.TempDir()
	m, err := New(parent, "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(cancelAfterFile{t.Context(), parent}, map[string][]byte{"first": {1}, "second": {2}})
	entries, readErr := os.ReadDir(parent)
	if readErr != nil || len(entries) != 0 || w != nil || !errors.Is(err, context.Canceled) {
		t.Fatalf("partial copy: %v %v %v", entries, err, readErr)
	}
}
func TestReleaseLeavesExternalTarget(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	external := t.TempDir()
	if err := os.Symlink(external, filepath.Join(w.Root(), "link")); err != nil {
		t.Fatal(err)
	}
	if err := m.Release(t.Context(), w); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(external); err != nil {
		t.Fatal(err)
	}
}

func TestRemovalDeadlineAndConcurrentRetry(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	w, err := m.Create(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	unblock := make(chan struct{})
	entered := make(chan struct{}, 2)
	m.remove = func(path string, identity os.FileInfo) error {
		entered <- struct{}{}
		<-unblock
		return removeAllocation(path, identity)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel()
	err = m.Release(ctx, w)
	if !errors.Is(err, execution.ErrCleanupTimeout) {
		close(unblock)
		t.Fatalf("release: %v", err)
	}
	ctx2, cancel2 := context.WithTimeout(t.Context(), 30*time.Millisecond)
	defer cancel2()
	err = m.closeContext(ctx2)
	close(unblock)
	if !errors.Is(err, execution.ErrCleanupTimeout) {
		t.Fatalf("close: %v", err)
	}
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	if len(entered) != 1 {
		t.Errorf("started %d removals for the same path", len(entered))
	}
	if _, err := os.Stat(w.Root()); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("late removal: %v", err)
	}
}

func TestStreamedAllocationRejectsSubstitutedRoot(t *testing.T) {
	parent := t.TempDir()
	m, err := New(parent, "")
	if err != nil {
		t.Fatal(err)
	}
	output, err := m.allocate(t.Context(), func(_ context.Context, visit func(string, int64, io.Reader) error) error {
		entries, err := os.ReadDir(parent)
		if err != nil {
			return err
		}
		dir := filepath.Join(parent, entries[0].Name())
		if err := os.Rename(dir, dir+"-owned"); err != nil {
			return err
		}
		if err := os.Mkdir(dir, 0o700); err != nil {
			return err
		}
		return visit("input", 1, bytes.NewReader([]byte{1}))
	})
	if output != nil || !errors.Is(err, execution.ErrCleanup) {
		t.Fatalf("allocate = %v, %v", output, err)
	}
	entries, err := os.ReadDir(parent)
	if err != nil || len(entries) != 2 {
		t.Fatalf("preservation: %v, %v", entries, err)
	}
	if _, err := os.Stat(filepath.Join(parent, entries[0].Name(), "input")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("wrote to substituted root: %v", err)
	}
}

func TestStreamedAllocationReturnsCopyAndCleanupFailures(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	m.remove = func(string, os.FileInfo) error { return execution.ErrCleanup }
	output, err := m.allocate(t.Context(), func(_ context.Context, visit func(string, int64, io.Reader) error) error {
		return visit("short", 2, bytes.NewReader([]byte{1}))
	})
	if output != nil || !errors.Is(err, io.ErrUnexpectedEOF) || !errors.Is(err, execution.ErrCleanup) {
		t.Fatalf("allocate = %v, %v", output, err)
	}
	m.remove = removeAllocation
	if err := m.Close(); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(m.parent); err != nil || len(entries) != 0 {
		t.Fatalf("close did not retry failed cleanup: %v, %v", entries, err)
	}
}

func TestParallelStreamedAllocations(t *testing.T) {
	m, err := New(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	data := bytes.Repeat([]byte{7}, 3*chunkSize+1)
	snapshot := domain.Snapshot{Files: map[string][]byte{"nested/file": data, "empty": nil}}
	for _, marker := range []byte{1, 2, 3} {
		t.Run(strconv.Itoa(int(marker)), func(t *testing.T) {
			t.Parallel()
			w, err := m.Allocate(t.Context(), snapshot)
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := m.Release(context.Background(), w); err != nil {
					t.Error(err)
				}
			})
			if err := Verify(t.Context(), w, snapshot, nil); err != nil {
				t.Fatal(err)
			}
			if err := w.WriteFile("nested/file", []byte{marker}, 0600); err != nil {
				t.Fatal(err)
			}
			current, err := w.ReadFile("nested/file")
			if err != nil || !bytes.Equal(current, []byte{marker}) || data[0] != 7 {
				t.Fatalf("shared write: %v, %v", current, err)
			}
		})
	}
}
