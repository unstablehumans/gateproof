package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/report"
)

// TestScanHelperGate is the controlled gate binary for the exit-code
// end-to-end test: it fails the baseline deliberately.
func TestScanHelperGate(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	os.Exit(1)
}

// TestScanExits3OnBaselineFailure drives exit code 3 through the command:
// a gate that fails the baseline stops the assessment before mutations.
func TestScanExits3OnBaselineFailure(t *testing.T) {
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	config := "version: 1\ngates:\n" +
		"  - {name: gate, executable: " + bin + ", args: ['-test.run=^TestScanHelperGate$', '--', 'fail'], " +
		"adapter: text, timeout: 30s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"
	for name, content := range map[string]string{
		"go.mod":          "module scanfixture\n\ngo 1.24\n",
		"lib.go":          "package scanfixture\n",
		".gateproof.yaml": config,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	var stdout strings.Builder
	err = executeScan(t, context.Background(), &stdout, io.Discard, "scan", dir)
	if code := exitCodeOf(t, err); code != 3 {
		t.Fatalf("exit code = %d, want 3 (stdout: %s)", code, stdout.String())
	}
	if !strings.Contains(stdout.String(), "State: BASELINE_FAILED") {
		t.Errorf("report does not record the baseline failure:\n%s", stdout.String())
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

	snapshot, err := scanSource(dir).Capture(context.Background())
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

	tests := []struct {
		name       string
		args       []string
		wantStderr string
	}{
		{name: "missing path", args: []string{"scan", filepath.Join(dir, "absent"), "--locale", "ru"},
			wantStderr: "Ожидается существующий каталог проекта"},
		{name: "invalid format", args: []string{"scan", "--format", "yaml", dir}},
		{name: "invalid locale", args: []string{"scan", "--locale", "fr", dir}},
		{name: "invalid threshold", args: []string{"scan", "--min-prevention-rate", "150", dir}},
		{name: "missing default configuration", args: []string{"scan", dir}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var stderr strings.Builder
			err := executeScan(t, context.Background(), io.Discard, &stderr, tt.args...)
			if code := exitCodeOf(t, err); code != 2 {
				t.Errorf("exit code = %d, want 2 (stderr: %s)", code, stderr.String())
			}
			if tt.wantStderr != "" && !strings.Contains(stderr.String(), tt.wantStderr) {
				t.Errorf("stderr %q does not contain %q", stderr.String(), tt.wantStderr)
			}
		})
	}
}

func TestScanExplainsCaptureFailure(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module secretfixture\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"),
		[]byte("version: 1\ngates:\n  - {name: vet, executable: go, args: ['vet', './...'], adapter: text, timeout: 60s, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	// A secret-like value in a selected file trips the fail-closed content
	// check; the diagnostic must name the file without echoing the value.
	if err := os.WriteFile(filepath.Join(dir, "config.go"),
		[]byte("package main\n\nconst apiKey = \"sk-abcdef0123456789abcdef\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr strings.Builder
	err := executeScan(t, context.Background(), &stdout, &stderr, "scan", "--config", filepath.Join(dir, ".gateproof.yaml"), dir)
	if code := exitCodeOf(t, err); code != 4 {
		t.Fatalf("exit code = %d, want 4 (stderr: %s)", code, stderr.String())
	}
	if !strings.Contains(stderr.String(), "suspected secret") {
		t.Errorf("diagnostic does not explain the suspected secret:\n%s", stderr.String())
	}
	if strings.Contains(stderr.String(), "sk-abcdef0123456789abcdef") {
		t.Error("diagnostic echoes the suspected secret value")
	}
	if !strings.Contains(stdout.String(), "Error: error") {
		t.Errorf("report does not carry the error category:\n%s", stdout.String())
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

	t.Run("target selection", func(t *testing.T) {
		dir := t.TempDir()
		goPath, err := exec.LookPath("go")
		if err != nil {
			t.Skipf("the Go toolchain is unavailable: %v", err)
		}
		gate := "version: 1\ntargets:\n" +
			"  - id: api\n    language: go\n    path: services/api\n    gates:\n" +
			"      - {name: vet, executable: " + goPath + ", args: ['vet', './...'], " +
			"adapter: text, timeout: 120s, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n" +
			"  - id: other\n    language: go\n    path: services/other\n"
		for name, content := range map[string]string{
			"services/api/go.mod":     "module example.org/api\n\ngo 1.24\n",
			"services/api/api.go":     "package api\n",
			"services/other/go.mod":   "module example.org/other\n\ngo 1.24\n",
			"services/other/other.go": "package other\n",
			".gateproof.yaml":         gate,
		} {
			full := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(full, []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}

		var stdout strings.Builder
		err = executeScan(t, context.Background(), &stdout, io.Discard,
			"scan", "--format", "json", "--target", "api", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		var r report.Report
		if err := json.Unmarshal([]byte(stdout.String()), &r); err != nil {
			t.Fatalf("stdout is not a JSON report: %v", err)
		}
		if r.Target.ID != "api" || r.Target.Path != "services/api" {
			t.Errorf("target = %s/%s, want the explicitly selected api target", r.Target.ID, r.Target.Path)
		}
		blocked := false
		for _, scenario := range r.Scenarios {
			if scenario.ID == "QLT-001" && scenario.Verdict == evaluator.VerdictBlocked {
				blocked = true
			}
		}
		if !blocked {
			t.Errorf("QLT-001 was not blocked in the nested target: %+v", r.Scenarios)
		}
	})

	t.Run("configured format is honored", func(t *testing.T) {
		// report.format json in the configuration applies unless the flag
		// overrides it.
		dir := scanFixtureDir(t)
		configPath := filepath.Join(dir, ".gateproof.yaml")
		data, err := os.ReadFile(configPath) //nolint:gosec // G304: fixture path from t.TempDir
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(configPath, append([]byte("report:\n  format: json\n"), data...), 0o600); err != nil { //nolint:gosec // G703: fixture path from t.TempDir

			t.Fatal(err)
		}

		var stdout, stderr strings.Builder
		err = executeScan(t, context.Background(), &stdout, &stderr, "scan", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		var r report.Report
		if err := json.Unmarshal([]byte(stdout.String()), &r); err != nil {
			t.Fatalf("configured json format was ignored: %v:\n%s", err, stdout.String()[:200])
		}
		if r.Selection.Format != "json" {
			t.Errorf("report selection format = %q, want the effective json", r.Selection.Format)
		}

		// An explicit flag wins over the configured format.
		stdout.Reset()
		err = executeScan(t, context.Background(), &stdout, &stderr, "scan", "--format", "terminal", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0", code)
		}
		if !strings.Contains(stdout.String(), "GateProof assessment report") {
			t.Error("the explicit terminal flag did not override the configured json")
		}
		if strings.Contains(stdout.String(), "{") {
			t.Error("terminal rendering produced JSON")
		}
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
		// the explicit locale must override the configured English. Restore
		// the fixture even when this subtest fails midway: later subtests
		// scan the same directory.
		if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"), []byte("version: 9\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		restore := func() {
			if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"), []byte(before[".gateproof.yaml"]), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		t.Cleanup(restore)
		var stdout, stderr strings.Builder
		err = executeScan(t, context.Background(), &stdout, &stderr,
			"scan", "--config", explicit, "--locale", "ru", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "Отчет оценки GateProof") {
			t.Errorf("the explicit locale did not win:\n%s", stdout.String())
		}
		restore()
		assertFixtureUntouched(t, dir, before)
	})
}
