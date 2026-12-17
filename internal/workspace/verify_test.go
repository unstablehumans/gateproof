package workspace

import (
	"bytes"
	"context"
	"errors"
	"io"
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
		err := verify(t.Context(), w, fixtureFiles(files), added)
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
	if err := verify(ctx, w, fixtureFiles(files), added); !errors.Is(err, context.Canceled) {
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
	data := []byte("several chunks")
	if err := compareInput(&cancelOnRead{Context: t.Context()}, bytes.NewReader(data), bytes.NewReader(data), int64(len(data)), make([]byte, 2), make([]byte, 2)); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func fixtureFiles(files map[string][]byte) fileWalk {
	return func(_ context.Context, visit func(string, int64, io.Reader) error) error {
		for name, payload := range files {
			if err := visit(name, int64(len(payload)), bytes.NewReader(payload)); err != nil {
				return err
			}
		}
		return nil
	}
}

type boundedInput struct {
	io.Reader
	t *testing.T
}

func (r boundedInput) Read(p []byte) (int, error) {
	if len(p) > 64*1024 {
		r.t.Fatalf("read request too large: %d bytes", len(p))
	}
	return r.Reader.Read(p)
}

func TestVerifyStreamsAcrossBoundaries(t *testing.T) {
	w, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	data := bytes.Repeat([]byte{7}, 2*64*1024+1)
	ref := func(_ context.Context, visit func(string, int64, io.Reader) error) error {
		return visit("dir/file", int64(len(data)), boundedInput{bytes.NewReader(data), t})
	}
	altered := bytes.Clone(data)
	altered[64*1024] = 8
	for _, test := range []struct {
		name    string
		current []byte
		valid   bool
	}{
		{"matching", data, true},
		{"short", data[:len(data)-1], false},
		{"long", append(bytes.Clone(data), 7), false},
		{"altered", altered, false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := w.WriteFile("dir/file", test.current, 0o600); err != nil {
				t.Fatal(err)
			}
			if err := verify(t.Context(), w, ref, nil); (err == nil) != test.valid {
				t.Fatalf("verify = %v, want valid=%t", err, test.valid)
			}
		})
	}
	if err := verify(t.Context(), w, ref, map[string][]byte{"dir/file": data}); err == nil {
		t.Fatal("allowed overlapping addition")
	}
}
