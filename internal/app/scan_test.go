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
	"github.com/unstablehumans/gateproof/internal/source"
)

func toolOnPath(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin := filepath.Join(dir, "tool")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // G306: the fixture tool needs the execute bit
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
		Gates:       []gates.Gate{{Name: "repo", Executable: tool, Arguments: []string{"repo"}}},
		TargetGates: []gates.Gate{{Name: "common", Executable: tool, Arguments: []string{"common"}}},
		Targets: []config.Target{{
			ID: "api", Language: domain.LanguageID("go"), Path: "services/api",
			Gates: []gates.Gate{{Name: "api-lint", Executable: tool, Arguments: []string{"api"}}},
		}},
	}

	commands, err := application.AuthorizeGates(&cfg)
	if err != nil {
		t.Fatalf("AuthorizeGates failed: %v", err)
	}
	if len(commands) != 3 {
		t.Fatalf("commands = %+v, want repository, common and named gates", commands)
	}
}

func TestAuthorizeGatesRejectsRelativeExecutables(t *testing.T) {
	dir := t.TempDir()
	tool := filepath.Join(dir, "tool")
	if err := os.WriteFile(tool, []byte("#!/bin/sh\n"), 0o700); err != nil { //nolint:gosec // G306: executable fixture
		t.Fatal(err)
	}
	t.Chdir(dir)
	application, err := app.New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	// exec.LookPath resolves a slash-containing name relative to the working
	// directory and returns a relative path; the composition must reject it
	// so the gate fails before the baseline instead of being denied there.
	cfg := config.Config{Gates: []gates.Gate{
		{Name: "lint", Executable: "./tool", Arguments: []string{"run"}},
	}}

	_, err = application.AuthorizeGates(&cfg)
	if err == nil {
		t.Fatal("AuthorizeGates approved a relative executable")
	}
	if !strings.Contains(err.Error(), "lint") {
		t.Errorf("error %q does not name the gate", err.Error())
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
	t.Setenv("PATH", "")
	application, err := app.New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	result := application.Scan(t.Context(), app.ScanOptions{Source: source.Local{Dir: t.TempDir(), Policy: source.Policy{Include: func(string) bool { return true }}}, Parent: t.TempDir()}, engine.Publisher{})
	if result.State != domain.StateFailed {
		t.Fatalf("state = %v, want FAILED", result.State)
	}
	var diagnostic *config.Diagnostic
	if !errors.As(result.Err, &diagnostic) || diagnostic.Reason != "file" {
		t.Errorf("error = %v, want a configuration file diagnostic", result.Err)
	}
}

func TestApprovalPreservesEmptyArguments(t *testing.T) {
	tool := toolOnPath(t)
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	commands, err := a.AuthorizeGates(&config.Config{Gates: []gates.Gate{
		{Name: "no-args", Executable: tool},
		{Name: "empty-arg", Executable: tool, Arguments: []string{""}},
	}})
	if err != nil || len(commands) != 2 {
		t.Fatalf("expected two distinct approvals, got %d: %v", len(commands), err)
	}
}
