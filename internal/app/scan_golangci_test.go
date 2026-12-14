//go:build integration && (darwin || linux)

package app

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/source"
)

// resolveGolangCILint locates the pinned golangci-lint: on PATH first,
// then in GOPATH/bin where the pinned tools are installed.
func resolveGolangCILint(t *testing.T) string {
	t.Helper()
	// Prefer the pinned GOPATH/bin binary: a system golangci-lint may be a
	// different version, and the assertions are version-sensitive.
	output, err := exec.Command("go", "env", "GOPATH").Output()
	if err == nil {
		candidate := filepath.Join(strings.TrimSpace(string(output)), "bin", "golangci-lint")
		if _, err := os.Stat(candidate); err == nil {
			return candidate
		}
	}
	path, err := native.Resolve("golangci-lint")
	if err != nil {
		t.Skipf("golangci-lint is unavailable: %v", err)
	}
	return path
}

// TestScanRunsGolangCILint assesses a real Go fixture with the pinned
// golangci-lint through the diagnostic text adapter. It skips when the
// pinned tool is not installed. With gosec enabled the crypto, TLS and
// injection scenarios are blocked; with the default linter set they are
// honest misses, while errcheck and govet detect their own defects.
func TestScanRunsGolangCILint(t *testing.T) {
	application, err := New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	lintPath := resolveGolangCILint(t)

	scan := func(t *testing.T, dir string) engine.Result {
		t.Helper()
		goPath, err := native.Resolve("go")
		if err != nil {
			t.Skipf("the Go toolchain is unavailable: %v", err)
		}
		cfg := config.Config{Gates: []gates.Gate{{
			Name:       "lint",
			Executable: lintPath,
			Arguments:  []string{"run"},
			Adapter:    "text",
			Timeout:    300 * time.Second,
			Findings:   gates.FindingsSource{Stream: "stdout"},
			Success:    gates.Criteria{ExitCodes: []int{0}},
			Blocking:   gates.Criteria{ExitCodes: []int{1}},
		}}}
		commands, err := application.AuthorizeGates(&cfg)
		if err != nil {
			t.Fatalf("AuthorizeGates failed: %v", err)
		}
		provider := source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}
		return application.RunNative(t.Context(), engine.Assessment{}, provider, NativeOptions{
			Parent:       t.TempDir(),
			GoPath:       goPath,
			GoProxy:      "off", // fixture manifests are satisfied locally; keep runs offline
			GoModCache:   t.TempDir(),
			GoBuildCache: t.TempDir(),
			Adapters:     application.adapters,
			Policy:       native.Policy{Trusted: true, Commands: commands, Warn: func(string) error { return nil }},
		}, engine.Publisher{})
	}

	verdicts := map[string]evaluator.Verdict{}
	assertVerdicts := func(t *testing.T, result engine.Result, want map[string]evaluator.Verdict) {
		t.Helper()
		if result.State != domain.StateCompleted {
			t.Fatalf("state = %v (err: %v), want COMPLETED", result.State, result.Err)
		}
		for _, run := range result.Scenarios {
			verdicts[run.Scenario.ID] = run.Verdict
			if run.Validation == nil || !run.Validation.DefectPresent {
				t.Errorf("scenario %s did not validate its defect: %+v", run.Scenario.ID, run.Validation)
			}
		}
		for id, wantVerdict := range want {
			if verdicts[id] != wantVerdict {
				t.Errorf("scenario %s verdict = %v, want %v", id, verdicts[id], wantVerdict)
			}
		}
	}

	t.Run("gosec blocks security scenarios", func(t *testing.T) {
		dir := t.TempDir()
		gate := "version: 1\n" + originalSelection + "gates:\n" +
			"  - {name: lint, executable: " + lintPath + ", args: ['run'], " +
			"adapter: text, timeout: 300s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"
		for name, content := range map[string]string{
			"go.mod":          "module scanfixture\n\ngo 1.24\n",
			"lib.go":          "package scanfixture\n",
			".golangci.yml":   "version: \"2\"\nlinters:\n  default: none\n  enable:\n    - gosec\n",
			".gateproof.yaml": gate,
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		assertVerdicts(t, scan(t, dir), map[string]evaluator.Verdict{
			"CRYPTO-001": evaluator.VerdictBlocked,
			"TLS-001":    evaluator.VerdictBlocked,
			"INJ-002":    evaluator.VerdictBlocked,
			"REL-001":    evaluator.VerdictMissed,
			"QLT-001":    evaluator.VerdictMissed,
		})
	})

	t.Run("default linters miss the security scenarios", func(t *testing.T) {
		dir := t.TempDir()
		gate := "version: 1\n" + originalSelection + "gates:\n" +
			"  - {name: lint, executable: " + lintPath + ", args: ['run'], " +
			"adapter: text, timeout: 300s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"
		for name, content := range map[string]string{
			"go.mod":          "module scanfixture\n\ngo 1.24\n",
			"lib.go":          "package scanfixture\n",
			".gateproof.yaml": gate,
		} {
			if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
				t.Fatal(err)
			}
		}
		assertVerdicts(t, scan(t, dir), map[string]evaluator.Verdict{
			"CRYPTO-001": evaluator.VerdictMissed,
			"TLS-001":    evaluator.VerdictMissed,
			"INJ-002":    evaluator.VerdictMissed,
		})
	})
}
