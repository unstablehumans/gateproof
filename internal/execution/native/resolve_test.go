package native_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/execution/native"
)

func TestResolveFindsExecutableOnPath(t *testing.T) {
	dir := t.TempDir()
	bin := filepath.Join(dir, "tool")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // G306: the fixture tool needs the execute bit
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)

	path, err := native.Resolve("tool")
	if err != nil {
		t.Fatalf("Resolve failed: %v", err)
	}
	if path != bin {
		t.Errorf("Resolve = %q, want %q", path, bin)
	}
}

func TestResolveRejectsMissingExecutable(t *testing.T) {
	t.Setenv("PATH", t.TempDir())

	_, err := native.Resolve("absent-tool")
	if err == nil {
		t.Fatal("Resolve succeeded for a missing executable")
	}
	if !strings.Contains(err.Error(), "absent-tool") {
		t.Errorf("error %q does not name the program", err.Error())
	}
}
