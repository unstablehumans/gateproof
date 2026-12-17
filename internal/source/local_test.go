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
	t.Cleanup(func() {
		if e := a.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(source.FixtureFiles(t, a)) != 3 || string(source.FixtureFiles(t, a)["pkg/new.go"]) != "pkg/new.go" || len(a.Revision) != 64 {
		t.Fatal(a)
	}
	source.FixtureFiles(t, a)["main.go"][0] = 'X'
	t.Chdir(dir)
	l.Dir = ""
	put(t, dir, "ignored.dat", "ignored")
	b, err := l.Capture(t.Context())
	t.Cleanup(func() {
		if e := b.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil || b.Revision != a.Revision || string(source.FixtureFiles(t, b)["main.go"]) != "main.go" {
		t.Fatal(b, err)
	}
	other := t.TempDir()
	for _, name := range []string{".gateproof.yaml", "pkg/new.go", "main.go"} {
		put(t, other, name, name)
	}
	l.Dir = other
	c, err := l.Capture(t.Context())
	t.Cleanup(func() {
		if e := c.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil || c.Revision != a.Revision {
		t.Fatal(c, err)
	}
	put(t, other, "main.go", "edited")
	d, err := l.Capture(t.Context())
	t.Cleanup(func() {
		if e := d.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil || d.Revision == c.Revision {
		t.Fatal(d, err)
	}
	if err := os.Rename(filepath.Join(other, "main.go"), filepath.Join(other, "other.go")); err != nil {
		t.Fatal(err)
	}
	e, err := l.Capture(t.Context())
	t.Cleanup(func() {
		if e := e.Close(); e != nil {
			t.Error(e)
		}
	})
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
			t.Cleanup(func() {
				if e := got.Close(); e != nil {
					t.Error(e)
				}
			})
			if err == nil || source.FixtureFiles(t, got) != nil {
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
	// Secret-shaped contents in a non-credential file name are project
	// material: captured, never analyzed.
	put(t, dir, "token.go", "-----BEGIN "+"PRIVATE KEY-----\ngp-synthetic")
	got, err := l.Capture(t.Context())
	t.Cleanup(func() {
		if e := got.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if data, ok := source.FixtureFiles(t, got)["token.go"]; !ok || !strings.Contains(string(data), "PRIVATE KEY") {
		t.Fatalf("secret-shaped content must be captured as project material: %v", source.FixtureFiles(t, got))
	}
	l.Dir = dir + "/missing"
	if _, err := l.Capture(t.Context()); err == nil {
		t.Fatal("missing source accepted")
	}
}

func TestLocalCredentialLikeNames(t *testing.T) {
	dir := t.TempDir()
	keep := []string{
		"internal/env/env.go", "credentials/credentials.go", "secrets/secret.go",
		"secret/secrets.go", "id_rsa.go", "env.go", "credential.go",
	}
	exclude := []string{
		".env", ".env.prod", "nested/.ENV.local", ".aws/credentials",
		"nested/credentials", "credentials.json", "credentials.dev.yaml",
		"secret.toml", "secrets.yml", ".secrets", "id_rsa", "id_ed25519.bak", "signing.key",
	}
	for _, name := range append(keep, exclude...) {
		put(t, dir, name, "fixture")
	}
	snap, err := (source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}).Capture(t.Context())
	t.Cleanup(func() {
		if e := snap.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range keep {
		if _, ok := source.FixtureFiles(t, snap)[name]; !ok {
			t.Errorf("dropped selected file %s", name)
		}
	}
	for _, name := range exclude {
		if _, ok := source.FixtureFiles(t, snap)[name]; ok {
			t.Errorf("included sensitive file %s", name)
		}
	}
}

// TestSuspectedSecretContentIsCaptured pins the documented selection
// boundary: file contents are never analyzed for secret-like patterns, so
// a file with credential-shaped contents is captured like any other file.
func TestSuspectedSecretContentIsCaptured(t *testing.T) {
	dir := t.TempDir()
	const name = "pkg/login_test.go"
	const content = "password = \"gp-synthetic-password\""
	put(t, dir, "main.go", "package main")
	put(t, dir, name, content)
	snap, err := (source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}).Capture(t.Context())
	t.Cleanup(func() {
		if e := snap.Close(); e != nil {
			t.Error(e)
		}
	})
	if err != nil {
		t.Fatalf("capture failed on secret-shaped content: %v", err)
	}
	if got := source.FixtureFiles(t, snap)[name]; string(got) != content {
		t.Fatalf("captured %q, want the original bytes", got)
	}
	if _, ok := source.FixtureFiles(t, snap)["main.go"]; !ok {
		t.Error("sibling file missing from the snapshot")
	}
}
