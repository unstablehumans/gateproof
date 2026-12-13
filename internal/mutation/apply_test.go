package mutation_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/mutation"
)

func newWorkspace(t *testing.T) *language.Workspace {
	t.Helper()

	workspace, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	return workspace
}

func TestApplyCreatesNewFiles(t *testing.T) {
	workspace := newWorkspace(t)

	operations := []mutation.AddFile{
		{Path: "crypto/weak_hash.go", Content: "package crypto\n"},
		{Path: "crypto/weak_hash_test.go", Content: "package crypto\n"},
	}

	if err := mutation.Apply(workspace, operations); err != nil {
		t.Fatalf("Apply failed: %v", err)
	}

	for _, op := range operations {
		got, err := workspace.ReadFile(op.Path)
		if err != nil {
			t.Fatalf("ReadFile(%q) failed: %v", op.Path, err)
		}
		if string(got) != op.Content {
			t.Errorf("file %q content = %q, want %q", op.Path, got, op.Content)
		}
	}
}

func TestApplyRejectsExistingTargetAndLeavesWorkspaceUnchanged(t *testing.T) {
	workspace := newWorkspace(t)
	existingContent := "original\n"
	if err := workspace.WriteFile("crypto/exists.go", []byte(existingContent), 0o600); err != nil {
		t.Fatalf("seed existing file: %v", err)
	}

	operations := []mutation.AddFile{
		{Path: "crypto/new_file.go", Content: "package crypto\n"},
		{Path: "crypto/exists.go", Content: "mutated\n"},
	}

	err := mutation.Apply(workspace, operations)
	if !errors.Is(err, mutation.ErrExistingFile) {
		t.Fatalf("Apply error = %v, want ErrExistingFile", err)
	}

	got, readErr := workspace.ReadFile("crypto/exists.go")
	if readErr != nil {
		t.Fatalf("ReadFile existing: %v", readErr)
	}
	if string(got) != existingContent {
		t.Errorf("existing file content = %q, want %q", got, existingContent)
	}

	if exists, _ := workspace.Exists("crypto/new_file.go"); exists {
		t.Error("mutation partially applied: new file was created despite rejection")
	}
}

func TestApplyRejectsEscapingPath(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(base, "workspace")
	if err := os.MkdirAll(root, 0o750); err != nil {
		t.Fatalf("mkdir root: %v", err)
	}
	workspace, err := language.OpenWorkspace(root)
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}

	operations := []mutation.AddFile{
		{Path: "../escape.txt", Content: "escaped\n"},
	}

	err = mutation.Apply(workspace, operations)
	if !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Fatalf("Apply error = %v, want ErrEscapesWorkspace", err)
	}

	if _, statErr := os.Stat(filepath.Join(base, "escape.txt")); !errors.Is(statErr, os.ErrNotExist) {
		t.Error("file was written outside the workspace despite rejection")
	}
}

func TestApplyRejectsDuplicatePaths(t *testing.T) {
	workspace := newWorkspace(t)

	operations := []mutation.AddFile{
		{Path: "crypto/weak_hash.go", Content: "first\n"},
		{Path: "crypto/weak_hash.go", Content: "second\n"},
	}

	err := mutation.Apply(workspace, operations)
	if err == nil {
		t.Fatal("Apply accepted duplicate paths, want error")
	}

	if exists, _ := workspace.Exists("crypto/weak_hash.go"); exists {
		t.Error("file was created despite duplicate-path rejection")
	}
}

func TestApplyWithNoOperationsIsNoOp(t *testing.T) {
	workspace := newWorkspace(t)

	if err := mutation.Apply(workspace, nil); err != nil {
		t.Fatalf("Apply with no operations failed: %v", err)
	}
}
