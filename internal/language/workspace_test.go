package language_test

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"testing"

	"github.com/unstablehumans/gateproof/internal/language"
)

// newTestWorkspace creates a workspace under a temporary base directory plus
// a sibling directory outside the workspace root.
func newTestWorkspace(t *testing.T) (workspace *language.Workspace, outside string) {
	t.Helper()

	base := t.TempDir()
	root := filepath.Join(base, "workspace")
	outside = filepath.Join(base, "outside")
	if err := os.MkdirAll(root, 0o750); err != nil {
		t.Fatalf("mkdir workspace root: %v", err)
	}
	if err := os.MkdirAll(outside, 0o750); err != nil {
		t.Fatalf("mkdir outside: %v", err)
	}

	workspace, err := language.OpenWorkspace(root)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	return workspace, outside
}

func TestOpenWorkspaceRejectsMissingRoot(t *testing.T) {
	_, err := language.OpenWorkspace(filepath.Join(t.TempDir(), "missing"))
	if err == nil {
		t.Fatal("OpenWorkspace on missing root succeeded, want error")
	}
}

func TestWorkspaceResolveRejectsEscapingPaths(t *testing.T) {
	workspace, _ := newTestWorkspace(t)

	tests := []struct {
		name  string
		input string
	}{
		{name: "parent traversal", input: ".."},
		{name: "grandparent traversal", input: "../.."},
		{name: "nested traversal", input: "src/../../.."},
		{name: "traversal suffix", input: "src/../../escape"},
		{name: "absolute path", input: "/etc/passwd"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := workspace.Resolve(tt.input)
			if !errors.Is(err, language.ErrEscapesWorkspace) {
				t.Fatalf("Resolve(%q) error = %v, want ErrEscapesWorkspace", tt.input, err)
			}
		})
	}
}

func TestWorkspaceResolveAcceptsInsidePaths(t *testing.T) {
	workspace, _ := newTestWorkspace(t)

	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{name: "nested path", input: "src/pkg/file.go", expected: filepath.Join("src", "pkg", "file.go")},
		{name: "inner traversal stays inside", input: "src/../pkg/file.go", expected: filepath.Join("pkg", "file.go")},
		{name: "slash path", input: "src/main.go", expected: filepath.Join("src", "main.go")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := workspace.Resolve(tt.input)
			if err != nil {
				t.Fatalf("Resolve(%q) failed: %v", tt.input, err)
			}
			expected := filepath.Join(workspace.Root(), filepath.FromSlash(tt.expected))
			if got != expected {
				t.Errorf("Resolve(%q) = %q, want %q", tt.input, got, expected)
			}
		})
	}
}

func TestWorkspaceWriteAndReadFileRoundTrip(t *testing.T) {
	workspace, _ := newTestWorkspace(t)
	content := []byte("package main\n")

	if err := workspace.WriteFile("src/pkg/main.go", content, 0o644); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	got, err := workspace.ReadFile("src/pkg/main.go")
	if err != nil {
		t.Fatalf("ReadFile failed: %v", err)
	}
	if string(got) != string(content) {
		t.Errorf("ReadFile = %q, want %q", got, content)
	}
}

func TestWorkspaceReadFileRejectsEscape(t *testing.T) {
	workspace, outside := newTestWorkspace(t)

	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("topsecret"), 0o600); err != nil {
		t.Fatalf("write secret: %v", err)
	}

	_, err := workspace.ReadFile("../outside/secret.txt")
	if !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Fatalf("ReadFile escape error = %v, want ErrEscapesWorkspace", err)
	}
}

func TestWorkspaceWriteFileRejectsEscape(t *testing.T) {
	workspace, outside := newTestWorkspace(t)

	sentinel := filepath.Join(outside, "sentinel.txt")
	if err := os.WriteFile(sentinel, []byte("unchanged"), 0o600); err != nil {
		t.Fatalf("write sentinel: %v", err)
	}

	err := workspace.WriteFile("../outside/sentinel.txt", []byte("clobbered"), 0o600)
	if !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Fatalf("WriteFile escape error = %v, want ErrEscapesWorkspace", err)
	}

	got, readErr := os.ReadFile(sentinel) //nolint:gosec // G304: test fixture path; reading outside is the assertion itself
	if readErr != nil {
		t.Fatalf("read sentinel: %v", readErr)
	}
	if string(got) != "unchanged" {
		t.Errorf("sentinel = %q, want %q", got, "unchanged")
	}

	err = workspace.WriteFile("../outside/created.txt", []byte("new"), 0o600)
	if !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Fatalf("WriteFile escape error = %v, want ErrEscapesWorkspace", err)
	}
	if _, statErr := os.Stat(filepath.Join(outside, "created.txt")); !errors.Is(statErr, os.ErrNotExist) {
		t.Errorf("file outside workspace was created, want rejection")
	}
}

func TestWorkspaceExists(t *testing.T) {
	workspace, _ := newTestWorkspace(t)

	if err := workspace.WriteFile("present.txt", []byte("data"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	tests := []struct {
		name     string
		input    string
		expected bool
	}{
		{name: "existing file", input: "present.txt", expected: true},
		{name: "missing file", input: "missing.txt", expected: false},
		{name: "nested missing file", input: "dir/missing.txt", expected: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := workspace.Exists(tt.input)
			if err != nil {
				t.Fatalf("Exists(%q) failed: %v", tt.input, err)
			}
			if got != tt.expected {
				t.Errorf("Exists(%q) = %t, want %t", tt.input, got, tt.expected)
			}
		})
	}
}

func TestWorkspaceRejectsSymlinkEscape(t *testing.T) {
	workspace, outside := newTestWorkspace(t)

	target := filepath.Join(outside, "real.txt")
	if err := os.WriteFile(target, []byte("secret"), 0o600); err != nil {
		t.Fatalf("write target: %v", err)
	}
	link := filepath.Join(workspace.Root(), "link.txt")
	if err := os.Symlink(target, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	_, err := workspace.Resolve("link.txt")
	if !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Errorf("Resolve symlink error = %v, want ErrEscapesWorkspace", err)
	}

	_, err = workspace.ReadFile("link.txt")
	if !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Errorf("ReadFile symlink error = %v, want ErrEscapesWorkspace", err)
	}

	err = workspace.WriteFile("link.txt", []byte("clobbered"), 0o600)
	if !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Errorf("WriteFile symlink error = %v, want ErrEscapesWorkspace", err)
	}

	got, readErr := os.ReadFile(target) //nolint:gosec // G304: test fixture path; reading outside is the assertion itself
	if readErr != nil {
		t.Fatalf("read target: %v", readErr)
	}
	if string(got) != "secret" {
		t.Errorf("symlink target = %q, want %q", got, "secret")
	}
}

func TestWorkspaceFSOpensRootDirectory(t *testing.T) {
	workspace, _ := newTestWorkspace(t)
	if err := workspace.WriteFile("file.txt", []byte("data"), 0o600); err != nil {
		t.Fatalf("WriteFile failed: %v", err)
	}

	dir, err := workspace.FS().Open(".")
	if err != nil {
		t.Fatalf("FS.Open(\".\") failed: %v", err)
	}
	defer func() {
		if closeErr := dir.Close(); closeErr != nil {
			t.Errorf("close root: %v", closeErr)
		}
	}()

	readDir, ok := dir.(fs.ReadDirFile)
	if !ok {
		t.Fatalf("FS.Open(\".\") returned %T, want fs.ReadDirFile", dir)
	}
	entries, err := readDir.ReadDir(-1)
	if err != nil {
		t.Fatalf("ReadDir failed: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "file.txt" {
		t.Errorf("root entries = %v, want [file.txt]", entries)
	}
}

func TestWorkspaceFSRejectsEscape(t *testing.T) {
	workspace, outside := newTestWorkspace(t)

	secret := filepath.Join(outside, "secret.txt")
	if err := os.WriteFile(secret, []byte("topsecret"), 0o600); err != nil {
		t.Fatalf("write secret: %v", err)
	}
	link := filepath.Join(workspace.Root(), "link.txt")
	if err := os.Symlink(secret, link); err != nil {
		t.Fatalf("symlink: %v", err)
	}

	filesystem := workspace.FS()

	_, err := filesystem.Open("../outside/secret.txt")
	if err == nil {
		t.Error("FS.Open on escaping path succeeded, want error")
	}

	_, err = filesystem.Open("link.txt")
	if !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Errorf("FS.Open symlink error = %v, want ErrEscapesWorkspace", err)
	}

	_, err = filesystem.Open("missing.txt")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("FS.Open missing error = %v, want fs.ErrNotExist", err)
	}
}
