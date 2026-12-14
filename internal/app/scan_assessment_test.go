//go:build integration && (darwin || linux)

package app

import (
	"os"
	"path/filepath"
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

// TestScanRunsRealGoScenarios assesses a real Go fixture through the whole
// stack: native toolchain probing, compile validation of every injected
// defect, and a real go vet gate with the diagnostic text adapter. The go
// vet configuration detects only QLT-001, so the first four scenarios are
// honest misses.
func TestScanRunsRealGoScenarios(t *testing.T) {
	application, err := New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	dir := t.TempDir()
	goPath, err := native.Resolve("go")
	if err != nil {
		t.Skipf("the Go toolchain is unavailable: %v", err)
	}
	gate := "version: 1\n" + originalSelection + "gates:\n" +
		"  - {name: vet, executable: " + goPath + ", args: ['vet', './...'], " +
		"adapter: text, timeout: 120s, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"
	files := map[string]string{
		"go.mod":          "module scanfixture\n\ngo 1.24\n",
		"lib.go":          "package scanfixture\n",
		".gateproof.yaml": gate,
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	warnings := 0
	cfg := config.Config{Gates: []gates.Gate{{
		Name:       "vet",
		Executable: goPath,
		Arguments:  []string{"vet", "./..."},
		Adapter:    "text",
		Timeout:    120 * time.Second,
		Findings:   gates.FindingsSource{Stream: "stderr"},
		Success:    gates.Criteria{ExitCodes: []int{0}},
		Blocking:   gates.Criteria{ExitCodes: []int{1}},
	}}}
	commands, err := application.AuthorizeGates(&cfg)
	if err != nil {
		t.Fatalf("AuthorizeGates failed: %v", err)
	}
	source := source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}
	result := application.RunNative(t.Context(), engine.Assessment{}, source, NativeOptions{
		Parent:       t.TempDir(),
		GoPath:       goPath,
		GoProxy:      "off", // the manifest is satisfied locally; keep the run offline
		GoModCache:   t.TempDir(),
		GoBuildCache: t.TempDir(),
		Adapters:     application.adapters,
		Policy: native.Policy{Trusted: true,
			Commands: commands,
			Warn: func(string) error {
				warnings++
				return nil
			},
		},
	}, engine.Publisher{})

	if result.State != domain.StateCompleted {
		baselineDump := "none"
		if len(result.Baseline) == 1 && result.Baseline[0].Result.Err != nil {
			baselineDump = result.Baseline[0].Result.Err.Error()
		}
		t.Fatalf("state = %v (err: %v, baseline err: %s), want COMPLETED", result.State, result.Err, baselineDump)
	}
	if warnings != 1 {
		t.Errorf("warnings = %d, want exactly one before the first command", warnings)
	}
	if len(result.Baseline) != 1 || !result.Baseline[0].Gate.IsSuccessful(result.Baseline[0].Result) {
		t.Fatalf("baseline = %+v (target %+v, state %v err %v), want one successful go vet run",
			result.Baseline, result.Target, result.State, result.Err)
	}
	if len(result.Scenarios) != 5 {
		t.Fatalf("scenarios = %d, want the five built-in scenarios", len(result.Scenarios))
	}

	for _, run := range result.Scenarios {
		if run.Validation == nil || !run.Validation.DefectPresent {
			t.Errorf("scenario %s did not validate its defect: %+v", run.Scenario.ID, run.Validation)
			continue
		}
		if unrelated := run.Validation.UnrelatedIssues(); len(unrelated) != 0 {
			t.Errorf("scenario %s reported unrelated diagnostics: %+v", run.Scenario.ID, unrelated)
		}
		switch run.Scenario.ID {
		case "QLT-001":
			if run.Verdict != evaluator.VerdictBlocked {
				t.Errorf("QLT-001 verdict = %v with gate runs %+v, want BLOCKED", run.Verdict, run.GateRuns)
			}
			if len(run.GateRuns[0].Result.Findings) == 0 {
				t.Error("QLT-001 gate run carries no findings")
			}
		case "CRYPTO-001", "TLS-001", "INJ-002", "REL-001":
			if run.Verdict != evaluator.VerdictMissed {
				t.Errorf("%s verdict = %v, want an honest MISSED under go vet", run.Scenario.ID, run.Verdict)
			}
		default:
			t.Errorf("unexpected scenario %s in the assessment", run.Scenario.ID)
		}
	}

	if len(result.Baseline[0].Result.Findings) != 0 {
		t.Errorf("baseline findings = %+v, want a clean fixture", result.Baseline[0].Result.Findings)
	}
}

// Pin the five change-04 cases for the original verdict and rate regressions.
const originalSelection = "selection: {profile: custom, include: {ids: [CRYPTO-001, INJ-002, QLT-001, REL-001, TLS-001]}}\n"
