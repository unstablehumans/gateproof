package source_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/source"
)

func put(t *testing.T, root, name, content string) {
	t.Helper()
	p := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
}

func TestLocalCapture(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{
		"main.go",
		"pkg/new.go",
		".gateproof.yaml",
		"ignored.dat",
		".git/config",
		".env.local",
		"id_rsa",
		".ssh/key",
		".aws/credentials",
		"a.pem",
		".netrc",
		"nested/.git-credentials",
	} {
		put(t, dir, n, n)
	}
	if err := os.Symlink(t.TempDir(), filepath.Join(dir, "outside")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(".env.local", filepath.Join(dir, "link.go")); err != nil {
		t.Fatal(err)
	}
	selectFile := func(s string) bool { return s != "ignored.dat" }
	l := source.Local{Dir: dir, Policy: source.Policy{Include: selectFile}}
	a, err := l.Capture(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Files) != 3 || string(a.Files["pkg/new.go"]) != "pkg/new.go" || len(a.Revision) != 64 {
		t.Fatal(a)
	}
	a.Files["main.go"][0] = 'X'
	t.Chdir(dir)
	l.Dir = ""
	put(t, dir, "ignored.dat", "ignored")
	b, err := l.Capture(t.Context())
	if err != nil || b.Revision != a.Revision || string(b.Files["main.go"]) != "main.go" {
		t.Fatal(b, err)
	}
	other := t.TempDir()
	for _, name := range []string{".gateproof.yaml", "pkg/new.go", "main.go"} {
		put(t, other, name, name)
	}
	l.Dir = other
	c, err := l.Capture(t.Context())
	if err != nil || c.Revision != a.Revision {
		t.Fatal(c, err)
	}
	put(t, other, "main.go", "edited")
	d, err := l.Capture(t.Context())
	if err != nil || d.Revision == c.Revision {
		t.Fatal(d, err)
	}
	if err := os.Rename(filepath.Join(other, "main.go"), filepath.Join(other, "other.go")); err != nil {
		t.Fatal(err)
	}
	e, err := l.Capture(t.Context())
	if err != nil || e.Revision == d.Revision {
		t.Fatal(e, err)
	}
}

func TestCaptureFailsClosed(t *testing.T) {
	dir := t.TempDir()
	put(t, dir, "main.go", "package main")
	put(t, dir, "go.mod", "module example")
	for name, p := range map[string]source.Policy{"entries": {MaxEntries: 1}, "bytes": {MaxBytes: 1}, "deadline": {Timeout: time.Nanosecond}} {
		t.Run(name, func(t *testing.T) {
			p.Include = func(string) bool { return true }
			got, err := (source.Local{Dir: dir, Policy: p}).Capture(t.Context())
			if err == nil || got.Files != nil {
				t.Fatal(got, err)
			}
		})
	}
	l := source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := l.Capture(ctx); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	put(t, dir, "token.go", "-----BEGIN "+"PRIVATE KEY-----\ngp-synthetic")
	if got, err := l.Capture(t.Context()); err == nil ||
		got.Files != nil ||
		strings.Contains(err.Error(), "gp-synthetic") {
		t.Fatal(got, err)
	}
	l.Dir = dir + "/missing"
	if _, err := l.Capture(t.Context()); err == nil {
		t.Fatal("missing source accepted")
	}
}
