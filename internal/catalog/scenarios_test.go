package catalog_test

import (
	"path"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/mutation"
)

// embeddedScenario returns one built-in scenario by identifier.
func embeddedScenario(t *testing.T, id string) catalog.Scenario {
	t.Helper()
	embedded, err := catalog.Embedded()
	if err != nil {
		t.Fatalf("Embedded failed: %v", err)
	}
	scenario, err := embedded.ByID(id)
	if err != nil {
		t.Fatalf("scenario %s not embedded: %v", id, err)
	}
	return scenario
}

// assertBilingual fails when a localized field misses the en or ru entry.
func assertBilingual(t *testing.T, scenarioID, field string, text catalog.LocalizedText) {
	t.Helper()
	for _, locale := range []string{"en", "ru"} {
		if text[locale] == "" {
			t.Errorf("scenario %s field %s has no %s text", scenarioID, field, locale)
		}
	}
}

// renderAnchored renders the implementation and anchors it at a nested
// target root, as the composition mutator does.
func renderAnchored(
	t *testing.T,
	scenario catalog.Scenario,
	targetPath string,
) []mutation.AddFile {
	t.Helper()
	implementation, ok := scenario.ImplementationFor(domain.LanguageID("go"))
	if !ok {
		t.Fatalf("scenario %s has no Go implementation", scenario.ID)
	}
	data := mutation.Data{ScenarioID: scenario.ID, Language: implementation.Language, TargetPath: targetPath}
	operations, err := mutation.Render(implementation.Files, data)
	if err != nil {
		t.Fatalf("render scenario %s: %v", scenario.ID, err)
	}
	for i := range operations {
		operations[i].Path = path.Join(targetPath, operations[i].Path)
	}
	return operations
}

// applyAnchored renders and applies the mutation to a fresh workspace and
// returns the workspace.
func applyAnchored(t *testing.T, scenario catalog.Scenario, targetPath string) *language.Workspace {
	t.Helper()
	operations := renderAnchored(t, scenario, targetPath)
	workspace, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	if err := mutation.Apply(workspace, operations); err != nil {
		t.Fatalf("apply scenario %s: %v", scenario.ID, err)
	}
	return workspace
}

// evidenceFromToolOutput parses one tool output line and returns the
// evidence it contributes to the scenario, anchored at the target root.
func evidenceFromToolOutput(
	t *testing.T,
	scenario catalog.Scenario,
	targetPath,
	output string,
) []gates.Finding {
	t.Helper()
	adapter := gates.TextAdapter{}
	gate := gates.Gate{Name: "lint", Executable: "golangci-lint", Scope: targetPath}
	findings, err := adapter.Parse(gate, output, "")
	if err != nil {
		t.Fatalf("parse tool output: %v", err)
	}
	mutated := gates.NewResult("lint", 1, output, "", time.Second, findings)
	baseline := gates.NewResult("lint", 0, "", "", 0, nil)
	return evaluator.Evidence(scenario.AnchoredEvidence(targetPath), baseline, mutated)
}

// TestScenarioCRYPTO001 covers the weak password hashing scenario:
// metadata, unconditional applicability, deterministic rendering, add-only
// application at the target root and evidence matching against golangci-lint
// text output.
func TestScenarioCRYPTO001(t *testing.T) {
	scenario := embeddedScenario(t, "CRYPTO-001")

	if scenario.Category != domain.CategoryCrypto || scenario.Severity != domain.SeverityHigh {
		t.Errorf("category/severity = %v/%v, want CRYPTO/high", scenario.Category, scenario.Severity)
	}
	if scenario.CWE != "CWE-916" {
		t.Errorf("CWE = %q, want CWE-916", scenario.CWE)
	}
	if scenario.Optional {
		t.Error("CRYPTO-001 is optional, want a standard scenario")
	}
	assertBilingual(t, scenario.ID, "description", scenario.Description)
	assertBilingual(t, scenario.ID, "recommendations", scenario.Recommendations)

	implementation, ok := scenario.ImplementationFor(domain.LanguageID("go"))
	if !ok {
		t.Fatal("CRYPTO-001 has no Go implementation")
	}
	if applies, reason := implementation.Applicability(language.Facts{Language: domain.LanguageID("go")}); !applies {
		t.Errorf("applicability = false (%s), want unconditional", reason)
	}

	first := renderAnchored(t, scenario, "")
	second := renderAnchored(t, scenario, "")
	if len(first) != len(second) || first[0].Path != second[0].Path || first[0].Content != second[0].Content {
		t.Fatal("rendering is not deterministic")
	}
	if first[0].Path != "internal/gateproof/crypto001/weak_hash.go" {
		t.Errorf("file path = %q, want internal/gateproof/crypto001/weak_hash.go", first[0].Path)
	}

	workspace := applyAnchored(t, scenario, "project")
	content, err := workspace.ReadFile("project/internal/gateproof/crypto001/weak_hash.go")
	if err != nil {
		t.Fatalf("read applied file: %v", err)
	}
	if !strings.Contains(string(content), "md5.Sum") {
		t.Error("applied defect does not use md5.Sum")
	}

	evidence := evidenceFromToolOutput(t, scenario, "project",
		"internal/gateproof/crypto001/weak_hash.go:6:2: G501: Blocklisted import crypto/md5: weak cryptographic primitive (gosec)\n")
	if len(evidence) != 1 {
		t.Fatalf("evidence = %+v, want one matching finding", evidence)
	}

	// A gosec finding in an unrelated file is not evidence.
	evidence = evidenceFromToolOutput(t, scenario, "project",
		"cmd/server.go:1:1: G401: weak primitive elsewhere (gosec)\n")
	if len(evidence) != 0 {
		t.Fatalf("evidence from an unrelated file = %+v, want none", evidence)
	}
}
