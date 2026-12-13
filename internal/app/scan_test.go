package app_test

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/gates"
)

func toolOnPath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "tool")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir)
	return "tool"
}

func TestAuthorizeGatesApprovesDeclaredCommands(t *testing.T) {
	tool := toolOnPath(t)
	application, err := app.New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	cfg := config.Config{Gates: []gates.Gate{
		{Name: "lint", Executable: tool, Arguments: []string{"run"}},
		{Name: "vet", Executable: tool, Arguments: []string{"vet"}},
	}}

	commands, err := application.AuthorizeGates(&cfg)
	if err != nil {
		t.Fatalf("AuthorizeGates failed: %v", err)
	}
	if len(commands) != 2 {
		t.Fatalf("commands = %+v, want 2", commands)
	}
	for _, command := range commands {
		if command.Program != tool || !filepath.IsAbs(command.Path) {
			t.Errorf("command = %+v, want an absolute host path", command)
		}
	}
	if commands[0].Arguments[0] != "run" || commands[1].Arguments[0] != "vet" {
		t.Errorf("arguments = %+v, want the declared vectors", commands)
	}
}

func TestAuthorizeGatesDeduplicatesIdenticalCommands(t *testing.T) {
	tool := toolOnPath(t)
	application, err := app.New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	cfg := config.Config{Gates: []gates.Gate{
		{Name: "first", Executable: tool, Arguments: []string{"run"}},
		{Name: "second", Executable: tool, Arguments: []string{"run"}},
	}}

	commands, err := application.AuthorizeGates(&cfg)
	if err != nil {
		t.Fatalf("AuthorizeGates failed: %v", err)
	}
	if len(commands) != 1 {
		t.Fatalf("commands = %+v, want one deduplicated approval", commands)
	}
}

func TestAuthorizeGatesCoversTargetGates(t *testing.T) {
	tool := toolOnPath(t)
	application, err := app.New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	cfg := config.Config{
		Gates: []gates.Gate{{Name: "repo", Executable: tool, Arguments: []string{"repo"}}},
		Targets: []config.Target{{
			ID: "api", Language: domain.LanguageID("go"), Path: "services/api",
			Gates: []gates.Gate{{Name: "api-lint", Executable: tool, Arguments: []string{"api"}}},
		}},
	}

	commands, err := application.AuthorizeGates(&cfg)
	if err != nil {
		t.Fatalf("AuthorizeGates failed: %v", err)
	}
	if len(commands) != 2 {
		t.Fatalf("commands = %+v, want repository and target gates", commands)
	}
}

func TestAuthorizeGatesNamesMissingExecutable(t *testing.T) {
	application, err := app.New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	cfg := config.Config{Gates: []gates.Gate{
		{Name: "lint", Executable: "absent-tool", Arguments: []string{"run"}},
	}}

	_, err = application.AuthorizeGates(&cfg)
	if err == nil {
		t.Fatal("AuthorizeGates approved a missing executable")
	}
	for _, fragment := range []string{"lint", "absent-tool"} {
		if !strings.Contains(err.Error(), fragment) {
			t.Errorf("error %q does not mention %q", err.Error(), fragment)
		}
	}
}

func TestScanReportsMissingDefaultConfig(t *testing.T) {
	application, err := app.New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	result := application.Scan(t.Context(), app.ScanOptions{Path: t.TempDir(), Parent: t.TempDir()}, engine.Publisher{})
	if result.State != domain.StateFailed {
		t.Fatalf("state = %v, want FAILED", result.State)
	}
	var diagnostic *config.Diagnostic
	if !errors.As(result.Err, &diagnostic) || diagnostic.Reason != "file" {
		t.Errorf("error = %v, want a configuration file diagnostic", result.Err)
	}
}

func TestScanSourceCapturesSourcesWithoutSensitiveStores(t *testing.T) {
	dir := t.TempDir()
	for name, content := range map[string]string{
		".gateproof.yaml": "version: 1\n",
		"lib.go":          "package x\n",
		".env":            "TOKEN=short\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	snapshot, err := app.ScanSource(dir).Capture(t.Context())
	if err != nil {
		t.Fatalf("Capture failed: %v", err)
	}
	if _, ok := snapshot.Files["lib.go"]; !ok {
		t.Errorf("snapshot misses lib.go: %v", snapshot.Files)
	}
	if _, ok := snapshot.Files[".env"]; ok {
		t.Error("snapshot captured the sensitive .env store")
	}
	if _, ok := snapshot.Files[".gateproof.yaml"]; !ok {
		t.Error("snapshot misses the root configuration")
	}
}
