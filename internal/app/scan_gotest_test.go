//go:build integration && (darwin || linux)

package app

import (
	"fmt"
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

// TestScanRunsGoTestAndVetGates assesses a subpackage-containing module
// through the whole stack with a go test gate (go-test adapter) and a go
// vet gate (text adapter). The QLT-001 mutation lives in a subpackage:
// go test -vet=all fails its build and go vet reports the unreachable
// statement, so the end-to-end path produces workspace-relative evidence
// findings through both adapters.
func TestScanRunsGoTestAndVetGates(t *testing.T) {
	application, err := New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	goPath, err := native.Resolve("go")
	if err != nil {
		t.Skipf("the Go toolchain is unavailable: %v", err)
	}

	unit := gates.Gate{
		Name:       "unit",
		Executable: goPath,
		Arguments:  []string{"test", "-json", "-vet=all", "./..."},
		Adapter:    "go-test",
		Findings:   gates.FindingsSource{Stream: "stdout"},
		Timeout:    300 * time.Second,
		Success:    gates.Criteria{ExitCodes: []int{0}},
		Blocking:   gates.Criteria{ExitCodes: []int{1}},
	}
	vet := gates.Gate{
		Name:       "vet",
		Executable: goPath,
		Arguments:  []string{"vet", "./..."},
		Adapter:    "text",
		Findings:   gates.FindingsSource{Stream: "stderr"},
		Timeout:    300 * time.Second,
		Success:    gates.Criteria{ExitCodes: []int{0}},
		Blocking:   gates.Criteria{ExitCodes: []int{1}},
	}

	dir := t.TempDir()
	document := "version: 1\n" + originalSelection + "gates:\n" +
		fmt.Sprintf("  - {name: unit, executable: %q, args: [test, -json, -vet=all, ./...], "+
			"adapter: go-test, findings: stdout, timeout: 300s, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n", goPath) +
		fmt.Sprintf("  - {name: vet, executable: %q, args: [vet, ./...], "+
			"adapter: text, findings: stderr, timeout: 300s, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n", goPath)
	files := map[string]string{
		"go.mod":                "module scanfixture\n\ngo 1.24\n",
		"lib.go":                "package scanfixture\n",
		"internal/demo/demo.go": "package demo\n\n// Twice doubles a number.\nfunc Twice(n int) int { return 2 * n }\n",
		"internal/demo/demo_test.go": "package demo\n\nimport \"testing\"\n\nfunc TestTwice(t *testing.T) {\n" +
			"\tif Twice(2) != 4 {\n\t\tt.Fatal(\"bad math\")\n\t}\n}\n",
		".gateproof.yaml": document,
	}
	for name, content := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	cfg := config.Config{Gates: []gates.Gate{unit, vet}}
	commands, err := application.AuthorizeGates(&cfg)
	if err != nil {
		t.Fatalf("AuthorizeGates failed: %v", err)
	}
	provider := source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}
	result := application.RunNative(t.Context(), engine.Assessment{}, provider, NativeOptions{
		Parent:       t.TempDir(),
		GoPath:       goPath,
		GoProxy:      "off", // the manifest is satisfied locally; keep the run offline
		GoModCache:   t.TempDir(),
		GoBuildCache: t.TempDir(),
		Adapters:     application.adapters,
		Policy:       native.Policy{Trusted: true, Commands: commands, Warn: func(string) error { return nil }},
	}, engine.Publisher{})

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v (err: %v, baseline %+v), want COMPLETED", result.State, result.Err, result.Baseline)
	}
	if len(result.Baseline) != 2 {
		t.Fatalf("baseline runs = %d, want 2", len(result.Baseline))
	}
	for _, run := range result.Baseline {
		if !run.Gate.IsSuccessful(run.Result) || run.Result.Err != nil {
			t.Fatalf("baseline gate %q unsuccessful: %+v", run.Gate.Name, run.Result)
		}
		if len(run.Result.Findings) != 0 {
			t.Errorf("baseline gate %q findings = %+v, want a clean fixture", run.Gate.Name, run.Result.Findings)
		}
	}

	const evidenceFile = "internal/gateproof/qlt001/unreachable.go"
	for _, run := range result.Scenarios {
		if run.Validation == nil || !run.Validation.DefectPresent {
			t.Errorf("scenario %s did not validate its defect: %+v", run.Scenario.ID, run.Validation)
			continue
		}
		switch run.Scenario.ID {
		case "QLT-001":
			if run.Verdict != evaluator.VerdictBlocked {
				t.Errorf("QLT-001 verdict = %v with gate runs %+v, want BLOCKED", run.Verdict, run.GateRuns)
			}
			for _, gateRun := range run.GateRuns {
				if len(gateRun.Result.Findings) == 0 {
					t.Errorf("gate %q produced no findings for the subpackage defect", gateRun.Gate.Name)
					continue
				}
				for _, finding := range gateRun.Result.Findings {
					if finding.File != evidenceFile {
						t.Errorf("gate %q finding file = %q, want the workspace-relative path %q",
							gateRun.Gate.Name, finding.File, evidenceFile)
					}
					if finding.Message != "unreachable code" {
						t.Errorf("gate %q finding message = %q, want %q", gateRun.Gate.Name, finding.Message, "unreachable code")
					}
				}
			}
			if len(run.GateRuns) != 2 {
				t.Errorf("QLT-001 gate runs = %d, want 2", len(run.GateRuns))
			}
		case "CRYPTO-001", "TLS-001", "INJ-002", "REL-001":
			if run.Verdict != evaluator.VerdictMissed {
				t.Errorf("%s verdict = %v, want an honest MISSED", run.Scenario.ID, run.Verdict)
			}
		default:
			t.Errorf("unexpected scenario %s in the assessment", run.Scenario.ID)
		}
		// The go-test gate parsed every real test2json stream, including
		// the mutated subpackage events, without adapter errors.
		for _, gateRun := range run.GateRuns {
			if gateRun.Gate.Adapter == "go-test" && !gateRun.Result.Completed() {
				t.Errorf("go-test gate incomplete on %s: %+v", run.Scenario.ID, gateRun.Result)
			}
		}
	}
}
