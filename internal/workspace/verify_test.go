package workspace

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/unstablehumans/gateproof/internal/language"
)

func TestVerifyTree(t *testing.T) {
	w, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	files := map[string][]byte{"base": []byte("same")}
	added := map[string][]byte{"dir/test": []byte("marker")}
	check := func(want bool) {
		t.Helper()
		err := Verify(t.Context(), w, files, added)
		if (err == nil) != want {
			t.Fatalf("Verify = %v, want valid=%t", err, want)
		}
	}
	write := func(name, value string) {
		t.Helper()
		if err := w.WriteFile(name, []byte(value), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("base", "same")
	check(false)
	write("dir/test", "marker")
	check(true)
	write("base", "diff")
	check(false)
	write("base", "same")
	write("dir/test", "marker!")
	check(false)
	write("dir/test", "marker")
	write("extra", "")
	check(false)
	if err := os.Remove(filepath.Join(w.Root(), "extra")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("base", filepath.Join(w.Root(), "link")); err != nil {
		t.Fatal(err)
	}
	files["link"] = files["base"]
	check(false)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := Verify(ctx, w, files, added); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

type cancelOnRead struct {
	context.Context
	calls int
}

func (c *cancelOnRead) Err() error {
	c.calls++
	if c.calls > 1 {
		return context.Canceled
	}
	return nil
}

func TestCompareInterruptedBetweenChunks(t *testing.T) {
	dir := t.TempDir()
	data := []byte("several chunks")
	if err := os.WriteFile(filepath.Join(dir, "input"), data, 0600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = root.Close() }()
	if err := compareFile(&cancelOnRead{Context: t.Context()}, root, "input", data, make([]byte, 2)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
