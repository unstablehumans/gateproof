//go:build integration

package main

import (
	"context"
	"encoding/json"
	"go/version"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/report"
)

func scanFixtureDir(t *testing.T) string {
	t.Helper()
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Skipf("the Go toolchain is unavailable: %v", err)
	}
	dir := t.TempDir()
	config := "version: 1\n" + originalSelection + "gates:\n" +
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
		if r.SchemaVersion != 2 || r.AssessmentID == "" || len(r.Scenarios) != 5 {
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

	t.Run("parallel scenarios", func(t *testing.T) {
		var stdout, stderr strings.Builder
		err := executeScan(t, context.Background(), &stdout, &stderr,
			"scan", "--parallel", "3", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		if !strings.Contains(stdout.String(), "Prevention Rate: 20% (1/5)") {
			t.Errorf("parallel run misses the rate line:\n%s", stdout.String())
		}
		// Concurrency is observable in the progress stream: with a limit
		// of three, three scenarios start before the first one completes.
		inFlight := 0
		for _, line := range strings.Split(stderr.String(), "\n") {
			if strings.Contains(line, "completed:") {
				break
			}
			if strings.Contains(line, "started") {
				inFlight++
			}
		}
		if inFlight < 3 {
			t.Errorf("scenarios started before the first completion = %d, want at least 3 (progress:\n%s)", inFlight, stderr.String())
		}
		assertFixtureUntouched(t, dir, before)
	})

	t.Run("target selection", func(t *testing.T) {
		dir := t.TempDir()
		goPath, err := exec.LookPath("go")
		if err != nil {
			t.Skipf("the Go toolchain is unavailable: %v", err)
		}
		gate := "version: 1\n" + originalSelection + "targets:\n" +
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
		config := "version: 1\n" + originalSelection + "locale: en\ngates:\n" +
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

// TestScanCapturesSecretShapedContent pins the documented selection
// boundary end to end: a file with credential-shaped contents is captured
// as project material, the assessment completes, and the value stays out of
// the report output (gate output does not echo file contents).
func TestScanCapturesSecretShapedContent(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module secretfixture\n\ngo 1.24\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, ".gateproof.yaml"),
		[]byte("version: 1\n"+originalSelection+"gates:\n  - {name: vet, executable: go, args: ['vet', './...'], adapter: text, timeout: 60s, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "config.go"),
		[]byte("package main\n\nconst apiKey = \"sk-abcdef0123456789abcdef\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	var stdout, stderr strings.Builder
	err := executeScan(t, context.Background(), &stdout, &stderr, "scan", "--config", filepath.Join(dir, ".gateproof.yaml"), dir)
	if code := exitCodeOf(t, err); code != 0 {
		t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
	}
	if strings.Contains(stdout.String(), "sk-abcdef0123456789abcdef") ||
		strings.Contains(stderr.String(), "sk-abcdef0123456789abcdef") {
		t.Error("report or diagnostics echo the synthetic secret-shaped value")
	}
	if !strings.Contains(stdout.String(), "State: COMPLETED") {
		t.Errorf("report does not record completion:\n%s", stdout.String())
	}
}

// TestScanFetchesToolchainAndModulesOnce pins the remote-fetch behavior end
// to end: a repository requiring a toolchain newer than the local one and a
// non-vendored public dependency completes with real verdicts, and a second
// scan of the same fixture performs no new downloads because the persistent
// caller-resolved caches are reused.
func TestScanFetchesToolchainAndModulesOnce(t *testing.T) {
	if os.Getenv("GATEPROOF_E2E_NETWORK") != "1" {
		t.Skip("set GATEPROOF_E2E_NETWORK=1 for the network-dependent end-to-end scan")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("the Go toolchain is unavailable: %v", err)
	}
	dir := t.TempDir()
	// The module cache holds read-only extracted module trees; testing's own
	// TempDir removal cannot unlink them, so the tree is removed (with
	// permission repair) before the TempDir cleanup runs.
	moduleCache := t.TempDir()
	t.Cleanup(func() { _ = execution.RemoveTree(moduleCache) })
	buildCache := t.TempDir()
	t.Setenv("GOMODCACHE", moduleCache)
	t.Setenv("GOCACHE", buildCache)
	files := map[string]string{
		"go.mod": "module fetchfixture\n\ngo 1.26.0\n\nrequire golang.org/x/mod v0.43.0\n",
		"go.sum": "golang.org/x/mod v0.43.0 h1:MFuq5J6s35W9D3IjkwyWc9vHh0nENOrt5K8Iof4ofmg=\n" +
			"golang.org/x/mod v0.43.0/go.mod h1:4ec1JnuyBz5+FIVhg86UsA39YG8BpnrZdJYSNHmGzHY=\n",
		"lib.go": "package fetchfixture\n\nimport \"golang.org/x/mod/modfile\"\n\nvar _ = modfile.Parse\n",
		".gateproof.yaml": "version: 1\n" + originalSelection + "gates:\n" +
			"  - {name: noop, executable: 'true', args: [], adapter: text, timeout: 60s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	runScan := func() report.Report {
		t.Helper()
		var stdout, stderr strings.Builder
		err := executeScan(t, context.Background(), &stdout, &stderr, "scan", "--format", "json", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("exit code = %d, want 0 (stderr: %s)", code, stderr.String())
		}
		var r report.Report
		if err := json.Unmarshal([]byte(stdout.String()), &r); err != nil {
			t.Fatalf("json report does not parse: %v:\n%s", err, stdout.String()[:200])
		}
		return r
	}

	first := runScan()
	if first.State != domain.StateCompleted {
		t.Fatalf("first scan state = %v (err: %v), want COMPLETED", first.State, first.Err)
	}
	if len(first.Scenarios) == 0 {
		t.Fatal("the first scan produced no scenarios")
	}
	for _, s := range first.Scenarios {
		if s.Verdict == evaluator.VerdictError {
			t.Errorf("scenario %s verdict = %v (err: %v), want a real verdict", s.ID, s.Verdict, s.Err)
		}
	}
	if version.Compare(first.Target.Metadata["version"], "go1.26") < 0 {
		t.Errorf("effective toolchain = %q, want at least go1.26", first.Target.Metadata["version"])
	}

	afterFirst, err := dirSnapshot(moduleCache)
	if err != nil {
		t.Fatal(err)
	}
	if len(afterFirst) == 0 {
		t.Fatal("the module cache stayed empty: nothing was fetched")
	}
	second := runScan()
	if second.State != domain.StateCompleted {
		t.Fatalf("second scan state = %v (err: %v), want COMPLETED", second.State, second.Err)
	}
	afterSecond, err := dirSnapshot(moduleCache)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(afterFirst, afterSecond) {
		t.Errorf("the second scan fetched new content: %d entries after the first scan, %d after the second",
			len(afterFirst), len(afterSecond))
	}
}

// TestScanGatesReusePreparedDependencies pins the end-to-end gate behavior:
// a repository with a non-vendored public dependency and real test and vet
// gates (plus a lint gate when golangci-lint is installed) completes with a
// successful baseline and real verdicts, and a second scan fetches nothing
// because dependencies are resolved once before the gates. Scan durations
// are logged for the implementation record.
func TestScanGatesReusePreparedDependencies(t *testing.T) {
	if os.Getenv("GATEPROOF_E2E_NETWORK") != "1" {
		t.Skip("set GATEPROOF_E2E_NETWORK=1 for the network-dependent end-to-end scan")
	}
	if _, err := exec.LookPath("go"); err != nil {
		t.Skipf("the Go toolchain is unavailable: %v", err)
	}
	dir := t.TempDir()
	// The module cache holds read-only extracted module trees; testing's own
	// TempDir removal cannot unlink them, so the tree is removed (with
	// permission repair) before the TempDir cleanup runs.
	moduleCache := t.TempDir()
	t.Cleanup(func() { _ = execution.RemoveTree(moduleCache) })
	t.Setenv("GOMODCACHE", moduleCache)
	t.Setenv("GOCACHE", t.TempDir())
	// The vet gate always participates; the lint gate joins only when the
	// tool is installed, so the document lists the runnable gates.
	gates := []string{
		"  - {name: test, executable: go, args: ['test', '-json', './...'], adapter: go-test, timeout: 120s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}",
		"  - {name: vet, executable: go, args: ['vet', './...'], adapter: text, timeout: 120s, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}",
	}
	if _, err := exec.LookPath("golangci-lint"); err == nil {
		gates = append(gates, "  - {name: lint, executable: golangci-lint, args: ['run'], adapter: text, timeout: 120s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}")
	}
	files := map[string]string{
		"go.mod": "module gatefixture\n\ngo 1.26.0\n\nrequire golang.org/x/mod v0.43.0\n",
		"go.sum": "golang.org/x/mod v0.43.0 h1:MFuq5J6s35W9D3IjkwyWc9vHh0nENOrt5K8Iof4ofmg=\n" +
			"golang.org/x/mod v0.43.0/go.mod h1:4ec1JnuyBz5+FIVhg86UsA39YG8BpnrZdJYSNHmGzHY=\n",
		"lib.go":          "package gatefixture\n\nimport \"golang.org/x/mod/modfile\"\n\nvar _ = modfile.Parse\n",
		"lib_test.go":     "package gatefixture\n\nimport (\n\t\"testing\"\n\n\t\"golang.org/x/mod/modfile\"\n)\n\nfunc TestParse(t *testing.T) {\n\tif _, err := modfile.Parse(\"go.mod\", []byte(\"module example.org/x\\n\"), nil); err != nil {\n\t\tt.Fatal(err)\n\t}\n}\n",
		".gateproof.yaml": "version: 1\n" + originalSelection + "gates:\n" + strings.Join(gates, "\n") + "\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	runScan := func(label string) report.Report {
		t.Helper()
		started := time.Now()
		var stdout, stderr strings.Builder
		err := executeScan(t, context.Background(), &stdout, &stderr, "scan", "--format", "json", dir)
		if code := exitCodeOf(t, err); code != 0 {
			t.Fatalf("%s scan: exit code = %d, want 0 (stderr: %s)", label, code, stderr.String())
		}
		var r report.Report
		if err := json.Unmarshal([]byte(stdout.String()), &r); err != nil {
			t.Fatalf("%s scan: json report does not parse: %v", label, err)
		}
		t.Logf("%s scan: %s (state %s)", label, time.Since(started).Round(time.Millisecond), r.State)
		return r
	}

	first := runScan("first")
	if first.State != domain.StateCompleted {
		t.Fatalf("first scan state = %v (err: %v), want COMPLETED", first.State, first.Err)
	}
	if len(first.Baseline) != len(gates) {
		t.Fatalf("baseline runs = %d, want one per declared gate (%d): %+v", len(first.Baseline), len(gates), first.Baseline)
	}
	for _, run := range first.Baseline {
		if !run.Successful {
			t.Fatalf("baseline gate %s did not succeed: %+v", run.Name, run)
		}
	}
	if len(first.Scenarios) == 0 {
		t.Fatal("the first scan produced no scenarios")
	}
	for _, s := range first.Scenarios {
		if s.Verdict == evaluator.VerdictError || s.Incomplete {
			t.Errorf("scenario %s verdict = %v (incomplete: %t), want a real verdict", s.ID, s.Verdict, s.Incomplete)
		}
	}
	afterFirst, err := dirSnapshot(moduleCache)
	if err != nil {
		t.Fatal(err)
	}
	if len(afterFirst) == 0 {
		t.Fatal("the module cache stayed empty: nothing was fetched")
	}
	second := runScan("second")
	if second.State != domain.StateCompleted {
		t.Fatalf("second scan state = %v (err: %v), want COMPLETED", second.State, second.Err)
	}
	afterSecond, err := dirSnapshot(moduleCache)
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(afterFirst, afterSecond) {
		t.Errorf("the second scan fetched new content: %d entries after the first scan, %d after the second",
			len(afterFirst), len(afterSecond))
	}
}

// dirSnapshot lists every file below root as slash-separated relative paths
// in sorted order.
func dirSnapshot(root string) ([]string, error) {
	var files []string
	err := filepath.WalkDir(root, func(name string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(root, name)
		if relErr != nil {
			return relErr
		}
		files = append(files, filepath.ToSlash(rel))
		return nil
	})
	slices.Sort(files)
	return files, err
}

// Pin the five change-04 cases for the original verdict and rate regressions.
const originalSelection = "selection: {profile: custom, include: {ids: [CRYPTO-001, INJ-002, QLT-001, REL-001, TLS-001]}}\n"

func TestLocalScanStorage(t *testing.T) {
	for _, key := range []string{"TMPDIR", "GOCACHE", "GOMODCACHE", "GOPATH"} {
		t.Run(key, func(t *testing.T) {
			dir := scanFixtureDir(t)
			t.Setenv("GOCACHE", t.TempDir())
			t.Setenv("GOMODCACHE", t.TempDir())
			link := filepath.Join(t.TempDir(), "project")
			if err := os.Symlink(dir, link); err != nil {
				t.Fatal(err)
			}
			dest := link
			if key != "TMPDIR" {
				dest = filepath.Join(link, "future", "cache")
			}
			if key == "GOPATH" {
				t.Setenv("GOMODCACHE", "")
			}
			t.Setenv(key, dest)
			assertUnsafeStorage(t, dir)
		})
	}
}

func TestScanSymlinkParent(t *testing.T) {
	project := scanFixtureDir(t)
	child := filepath.Join(project, "sub")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(child, link); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GOCACHE", t.TempDir())
	t.Setenv("GOMODCACHE", t.TempDir())
	t.Setenv("TMPDIR", project)
	assertUnsafeStorage(t, link+"/..")
}

func assertUnsafeStorage(t *testing.T, path string) {
	t.Helper()
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	var diag strings.Builder
	code := execute([]string{"scan", "--locale", "en", path}, strings.NewReader(""), io.Discard, &diag)
	after, statErr := os.Stat(path)
	if code != 4 || !strings.Contains(diag.String(), "Go caches outside the assessed project") || statErr != nil || !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("unsafe storage: exit %d, stat %v, stderr %q", code, statErr, diag.String())
	}
}

func TestServiceReportRoundTrip(t *testing.T) {
	dir := t.TempDir()
	const doc = `version: 1
selection: {profile: custom, include: {ids: [QLT-001]}}
targets:
  - id: api
    language: go
    path: service1
    gates:
      - {name: vet, executable: go, args: [vet, ./...], adapter: text, timeout: 1m, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}
  - id: cli
    language: go
    path: tools/tool2/cmd
    gates:
      - {name: vet, executable: go, args: [vet, ./...], adapter: text, timeout: 1m, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}
`
	files := map[string]string{".gateproof.yaml": doc, "go.mod": "module example.org/platform\n\ngo 1.24\n", "service1/api.go": "package api\n", "service2/broken.go": "package broken\nvar _ = missing\n", "tools/tool2/go.mod": "module example.org/tool\n\ngo 1.24\n", "tools/tool2/cmd/lib.go": "package cmd\n"}
	for name, body := range files {
		file := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct{ id, dir, owner string }{{"api", "service1", "platform"}, {"cli", "tools/tool2/cmd", "tool"}} {
		var stdout, stderr strings.Builder
		err := executeScan(t, t.Context(), &stdout, &stderr, "scan", "--format", "json", "--target", tc.id, dir)
		if exitCodeOf(t, err) != 0 || strings.Contains(stdout.String(), "project_root") {
			t.Fatal(err, stderr.String())
		}
		file := filepath.Join(t.TempDir(), "saved.json")
		if err := os.WriteFile(file, []byte(stdout.String()), 0600); err != nil {
			t.Fatal(err)
		}
		saved, err := report.ReadFile(file)
		if err != nil || saved.Target.Path != tc.dir || saved.Target.ID != tc.id || saved.Target.Metadata["module"] != "example.org/"+tc.owner || len(saved.Scenarios) != 1 || saved.Scenarios[0].Verdict != evaluator.VerdictBlocked {
			t.Fatal(err, saved.Target, saved.Scenarios)
		}
	}
	count := 0
	if err := filepath.WalkDir(dir, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		count++
		rel, err := filepath.Rel(dir, name)
		if err != nil {
			return err
		}
		b, err := fs.ReadFile(os.DirFS(dir), filepath.ToSlash(rel))
		if string(b) != files[filepath.ToSlash(rel)] {
			t.Error(rel)
		}
		return err
	}); err != nil || count != len(files) {
		t.Fatal(err, count)
	}
}

func TestScanPathPreview(t *testing.T) {
	dir := t.TempDir()
	const doc = `version: 1
selection: {profile: custom, include: {ids: [QLT-001]}}
target_gates:
  - {name: vet, executable: go, args: [vet, ./...], adapter: text, timeout: 1m, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}
`
	writeConfig(t, filepath.Join(dir, ".gateproof.yaml"), doc)
	writeConfig(t, filepath.Join(dir, "go.mod"), "module example.test/platform\n\ngo 1.24\n")
	for _, child := range []string{"service1", "service2", "tool/cmd"} {
		if err := os.MkdirAll(filepath.Join(dir, child), 0700); err != nil {
			t.Fatal(err)
		}
		writeConfig(t, filepath.Join(dir, child, "lib.go"), "package service\n")
	}
	writeConfig(t, filepath.Join(dir, "tool/go.mod"), "module example.test/tool\n\ngo 1.24\n")
	before, err := dirSnapshot(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ child, manifest, locale, label string }{{"service1", "go.mod", "en", "Gate vet"}, {"service2", "go.mod", "ru", "Проверка vet"}, {"tool/cmd", "tool/go.mod", "en", "Gate vet"}} {
		var out, diagnostic strings.Builder
		err := executeScan(t, t.Context(), &out, &diagnostic, "scan", dir, "--target-path", tc.child, "--format=json", "--locale", tc.locale)
		if exitCodeOf(t, err) != 0 {
			t.Fatal(err, diagnostic.String())
		}
		var r report.Report
		if err := json.Unmarshal([]byte(out.String()), &r); err != nil {
			t.Fatal(err)
		}
		id := "custom:go:" + tc.child
		requireText(t, diagnostic.String(), id, tc.manifest, tc.label+" → "+tc.child)
		if strings.Contains(diagnostic.String(), dir) || r.Target.ID != id || r.Target.Path != tc.child || r.CleanupFailed || len(r.Selection.Gates) != 1 || r.Selection.Gates[0].Scope != tc.child || len(r.Scenarios) != 1 || r.Scenarios[0].Verdict != evaluator.VerdictBlocked {
			t.Fatal(diagnostic.String(), r.Target, r.Selection.Gates, r.Scenarios)
		}
		t.Log(diagnostic.String())
	}
	after, err := dirSnapshot(dir)
	if err != nil || !slices.Equal(before, after) {
		t.Fatal(err, before, after)
	}
	requireText(t, runCLI(t, 2, "scan", filepath.Join(dir, "service1")), "configuration")
}
