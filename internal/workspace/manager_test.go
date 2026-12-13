package workspace

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/unstablehumans/gateproof/internal/language"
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
	_ = (*language.Workspace)(nil)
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
