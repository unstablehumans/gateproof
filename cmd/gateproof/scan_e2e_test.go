//go:build darwin || linux

package main

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/report"
)

// scanFixtureDir writes a real Go fixture with a go vet gate and returns
// its path.
func scanFixtureDir(t *testing.T) string {
	t.Helper()
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Skipf("the Go toolchain is unavailable: %v", err)
	}
	dir := t.TempDir()
	config := "version: 1\ngates:\n" +
		"  - {name: vet, executable: " + goPath + ", args: ['vet', './...'], " +
		"adapter: text, timeout: 120s, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"
	for name, content := range map[string]string{
		"go.mod":          "module scanfixture\n\ngo 1.24\n",
		"lib.go":          "package scanfixture\n",
		".gateproof.yaml": config,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// assertFixtureUntouched verifies the assessed project kept exactly its
// original files with their original bytes.
func assertFixtureUntouched(t *testing.T, dir string, before map[string]string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	after := map[string]string{}
	for _, entry := range entries {
		data, readErr := os.ReadFile(filepath.Join(dir, entry.Name())) //nolint:gosec // G304: fixture entries from ReadDir
		if readErr != nil {
			t.Fatalf("read %s: %v", entry.Name(), readErr)
		}
		after[entry.Name()] = string(data)
	}
	for name, content := range before {
		if after[name] != content {
			t.Errorf("file %s changed during the assessment", name)
		}
	}
	for name := range after {
		if _, known := before[name]; !known {
			t.Errorf("file %s appeared in the assessed project", name)
		}
	}
}

func readFixture(t *testing.T, dir string) map[string]string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	before := map[string]string{}
	for _, entry := range entries {
		data, readErr := os.ReadFile(filepath.Join(dir, entry.Name())) //nolint:gosec // G304: fixture entries from ReadDir
		if readErr != nil {
			t.Fatal(readErr)
		}
		before[entry.Name()] = string(data)
	}
	return before
}

func TestScanEndToEnd(t *testing.T) {
	dir := scanFixtureDir(t)
	before := readFixture(t, dir)

	t.Run("terminal report and progress separation", func(t *testing.T) {
		var stdout, stderr strings.Builder
		err := executeScan(t, context.Background(), &stdout, &stderr, "scan", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		for _, fragment := range []string{
			"GateProof assessment report",
			"QLT-001",
			"BLOCKED",
			"CRYPTO-001",
			"MISSED",
			"Prevention Rate: 20% (1/5)",
		} {
			if !strings.Contains(stdout.String(), fragment) {
				t.Errorf("terminal report misses %q", fragment)
			}
		}
		if !strings.Contains(stderr.String(), "State: PREPARING") || !strings.Contains(stderr.String(), "Scenario QLT-001 started") {
			t.Errorf("stderr misses progress lines:\n%s", stderr.String())
		}
		if strings.Contains(stderr.String(), "GateProof assessment report") {
			t.Error("the report leaked into stderr")
		}
		if strings.Contains(stdout.String(), "State: PREPARING") {
			t.Error("progress leaked into stdout")
		}
		assertFixtureUntouched(t, dir, before)
	})

	t.Run("json report", func(t *testing.T) {
		var stdout, stderr strings.Builder
		err := executeScan(t, context.Background(), &stdout, &stderr, "scan", "--format", "json", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		var r report.Report
		if err := json.Unmarshal([]byte(stdout.String()), &r); err != nil {
			t.Fatalf("stdout is not a JSON report: %v:\n%s", err, stdout.String())
		}
		if r.SchemaVersion != 1 || r.AssessmentID == "" || len(r.Scenarios) != 5 {
			t.Errorf("json report = %+v", r)
		}
		if strings.Contains(stderr.String(), "{") {
			t.Error("json output mixed with stderr content")
		}
		assertFixtureUntouched(t, dir, before)
	})

	t.Run("threshold not reached", func(t *testing.T) {
		var stdout, stderr strings.Builder
		err := executeScan(t, context.Background(), &stdout, &stderr,
			"scan", "--min-prevention-rate", "50", dir)
		if code := exitCodeOf(t, err); code != 1 {
			t.Fatalf("exit code = %d, want 1 (stderr: %s)", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "Prevention Rate: 20% (1/5)") {
			t.Errorf("threshold run misses the rate line:\n%s", stdout.String())
		}
		assertFixtureUntouched(t, dir, before)
	})

	t.Run("default directory", func(t *testing.T) {
		t.Chdir(dir)
		var stdout, stderr strings.Builder
		err := executeScan(t, context.Background(), &stdout, &stderr, "scan")
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "GateProof assessment report") {
			t.Error("bare scan does not assess the current directory")
		}
	})

	t.Run("explicit configuration and locale precedence", func(t *testing.T) {
		explicit := filepath.Join(t.TempDir(), "explicit.yaml")
		goPath, err := exec.LookPath("go")
		if err != nil {
			t.Skipf("the Go toolchain is unavailable: %v", err)
		}
		config := "version: 1\nlocale: en\ngates:\n" +
			"  - {name: vet, executable: " + goPath + ", args: ['vet', './...'], " +
			"adapter: text, timeout: 120s, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"
		if err := os.WriteFile(explicit, []byte(config), 0o600); err != nil {
			t.Fatal(err)
		}
		// The project default is invalid; the explicit file must win, and
		// the explicit locale must override the configured English.
		if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"), []byte("version: 9\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr strings.Builder
		err = executeScan(t, context.Background(), &stdout, &stderr,
			"scan", "--config", explicit, "--locale", "ru", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "Отчет оценки GateProof") {
			t.Errorf("the explicit locale did not win:\n%s", stdout.String())
		}
		// Restore the fixture for the untouched assertion.
		if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"), []byte(before[".gateproof.yaml"]), 0o600); err != nil {
			t.Fatal(err)
		}
		assertFixtureUntouched(t, dir, before)
	})
}
