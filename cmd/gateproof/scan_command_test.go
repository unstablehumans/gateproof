package main

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func executeScan(t *testing.T, ctx context.Context, stdout, stderr io.Writer, args ...string) error {
	t.Helper()
	root := newRootCommand()
	root.SetOut(stdout)
	root.SetErr(stderr)
	root.SetArgs(args)
	return root.ExecuteContext(ctx)
}

func exitCodeOf(t *testing.T, err error) int {
	t.Helper()
	var exit exitError
	if !errors.As(err, &exit) {
		t.Fatalf("error %v is not an exit error", err)
	}
	return exit.code
}

func TestScanRejectsInvalidInvocations(t *testing.T) {
	dir := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name string
		args []string
	}{
		{name: "missing path", args: []string{"scan", filepath.Join(dir, "absent")}},
		{name: "invalid format", args: []string{"scan", "--format", "yaml", dir}},
		{name: "invalid locale", args: []string{"scan", "--locale", "fr", dir}},
		{name: "invalid threshold", args: []string{"scan", "--min-prevention-rate", "150", dir}},
		{name: "missing default configuration", args: []string{"scan", dir}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_ = bin
			var stderr strings.Builder
			err := executeScan(t, context.Background(), io.Discard, &stderr, tt.args...)
			if code := exitCodeOf(t, err); code != 2 {
				t.Errorf("exit code = %d, want 2 (stderr: %s)", code, stderr.String())
			}
			if tt.name == "missing default configuration" && stderr.String() == "" {
				t.Error("a configuration failure prints a localized diagnostic")
			}
		})
	}
}

func TestScanPrintsLocalizedConfigDiagnostic(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"), []byte("version: 9\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stderr strings.Builder
	err := executeScan(t, context.Background(), io.Discard, &stderr,
		"scan", "--locale", "ru", dir)
	if code := exitCodeOf(t, err); code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "Ожидается версия конфигурации 1") {
		t.Errorf("diagnostic is not localized in Russian: %s", stderr.String())
	}
}

func TestScanCancelledContextExits130(t *testing.T) {
	dir := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	config := "version: 1\ngates:\n" +
		"  - {name: gate, executable: " + bin + ", args: ['unused'], " +
		"adapter: text, timeout: 30s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"
	if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"), []byte(config), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module scanfixture\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	var stderr strings.Builder
	err = executeScan(t, ctx, io.Discard, &stderr, "scan", dir)
	if code := exitCodeOf(t, err); code != 130 {
		t.Fatalf("exit code = %d, want 130 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "CANCELLED") {
		t.Errorf("progress does not report the cancelled state:\n%s", stderr.String())
	}
}
