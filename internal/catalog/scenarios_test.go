package catalog_test

import (
	"go/parser"
	"go/token"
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

// assertStandardGoScenario validates the shared per-scenario invariants:
// metadata, bilingual fields, unconditional Go applicability, deterministic
// rendering and add-only application at a nested target root with
// parseable Go content.
func assertStandardGoScenario(
	t *testing.T,
	scenario catalog.Scenario,
	wantCategory domain.Category,
	wantSeverity domain.Severity,
	wantCWE string,
	wantPath string,
	wantMarker string,
) {
	t.Helper()
	if scenario.Category != wantCategory || scenario.Severity != wantSeverity {
		t.Errorf("category/severity = %v/%v, want %v/%v", scenario.Category, scenario.Severity, wantCategory, wantSeverity)
	}
	if wantCWE != "" && scenario.CWE != wantCWE {
		t.Errorf("CWE = %q, want %q", scenario.CWE, wantCWE)
	}
	if scenario.Optional {
		t.Errorf("scenario %s is optional, want a standard scenario", scenario.ID)
	}
	assertBilingual(t, scenario.ID, "description", scenario.Description)
	assertBilingual(t, scenario.ID, "recommendations", scenario.Recommendations)

	implementation, ok := scenario.ImplementationFor(domain.LanguageID("go"))
	if !ok {
		t.Fatalf("scenario %s has no Go implementation", scenario.ID)
	}
	if applies, reason := implementation.Applicability(language.Facts{Language: domain.LanguageID("go")}); !applies {
		t.Errorf("applicability = false (%s), want unconditional", reason)
	}

	first := renderAnchored(t, scenario, "")
	second := renderAnchored(t, scenario, "")
	if len(first) != len(second) || first[0].Path != second[0].Path || first[0].Content != second[0].Content {
		t.Fatalf("rendering scenario %s is not deterministic", scenario.ID)
	}
	if first[0].Path != wantPath {
		t.Errorf("file path = %q, want %q", first[0].Path, wantPath)
	}
	if !strings.Contains(first[0].Content, wantMarker) {
		t.Errorf("applied defect does not contain %q", wantMarker)
	}
	fset := token.NewFileSet()
	if _, err := parser.ParseFile(fset, first[0].Path, first[0].Content, parser.AllErrors); err != nil {
		t.Errorf("rendered file %s does not parse: %v", first[0].Path, err)
	}

	workspace := applyAnchored(t, scenario, "project")
	if _, err := workspace.ReadFile(path.Join("project", wantPath)); err != nil {
		t.Errorf("applied file missing at the anchored path: %v", err)
	}
}

// TestScenarioCRYPTO001 covers the weak password hashing scenario:
// metadata, unconditional applicability, deterministic rendering, add-only
// application at the target root and evidence matching against golangci-lint
// text output.
func TestScenarioCRYPTO001(t *testing.T) {
	scenario := embeddedScenario(t, "CRYPTO-001")

	assertStandardGoScenario(t, scenario, domain.CategoryCrypto, domain.SeverityHigh,
		"CWE-916", "internal/gateproof/crypto001/weak_hash.go", "md5.Sum")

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

// TestScenarioTLS001 covers the disabled certificate verification scenario.
func TestScenarioTLS001(t *testing.T) {
	scenario := embeddedScenario(t, "TLS-001")

	assertStandardGoScenario(t, scenario, domain.CategoryTLS, domain.SeverityCritical,
		"CWE-295", "internal/gateproof/tls001/config.go", "InsecureSkipVerify: true")

	evidence := evidenceFromToolOutput(t, scenario, "project",
		"internal/gateproof/tls001/config.go:9:10: G402: TLS InsecureSkipVerify set true. (gosec)\n")
	if len(evidence) != 1 {
		t.Fatalf("evidence = %+v, want one matching finding", evidence)
	}

	evidence = evidenceFromToolOutput(t, scenario, "project",
		"cmd/client.go:3:3: G402: skip verify elsewhere (gosec)\n")
	if len(evidence) != 0 {
		t.Fatalf("evidence from an unrelated file = %+v, want none", evidence)
	}
}

// TestScenarioINJ002 covers the shell command injection scenario.
func TestScenarioINJ002(t *testing.T) {
	scenario := embeddedScenario(t, "INJ-002")

	assertStandardGoScenario(t, scenario, domain.CategoryInj, domain.SeverityCritical,
		"CWE-78", "internal/gateproof/inj002/command.go", "exec.Command(\"sh\", \"-c\", input)")

	evidence := evidenceFromToolOutput(t, scenario, "project",
		"internal/gateproof/inj002/command.go:8:9: G204: Subprocess launched with a potential tainted input or cmd arguments (gosec)\n")
	if len(evidence) != 1 {
		t.Fatalf("evidence = %+v, want one matching finding", evidence)
	}

	evidence = evidenceFromToolOutput(t, scenario, "project",
		"cmd/tool.go:4:4: G204: subprocess elsewhere (gosec)\n")
	if len(evidence) != 0 {
		t.Fatalf("evidence from an unrelated file = %+v, want none", evidence)
	}
}

// TestScenarioREL001 covers the discarded error return value scenario.
func TestScenarioREL001(t *testing.T) {
	scenario := embeddedScenario(t, "REL-001")

	assertStandardGoScenario(t, scenario, domain.CategoryRel, domain.SeverityMedium,
		"CWE-754", "internal/gateproof/rel001/cleanup.go", "os.Remove(name)")

	evidence := evidenceFromToolOutput(t, scenario, "project",
		"internal/gateproof/rel001/cleanup.go:9:2: Error return value of `os.Remove` is not checked (errcheck)\n")
	if len(evidence) != 1 {
		t.Fatalf("evidence = %+v, want one matching finding", evidence)
	}

	evidence = evidenceFromToolOutput(t, scenario, "project",
		"cmd/run.go:2:2: Error return value of `os.Chdir` is not checked (errcheck)\n")
	if len(evidence) != 0 {
		t.Fatalf("evidence from an unrelated file = %+v, want none", evidence)
	}
}

// TestScenarioQLT001 covers the unreachable code scenario. The gate
// evidence is a message predicate: go vet and govet report unreachable
// code without a rule identifier.
func TestScenarioQLT001(t *testing.T) {
	scenario := embeddedScenario(t, "QLT-001")

	assertStandardGoScenario(t, scenario, domain.CategoryQlt, domain.SeverityLow,
		"", "internal/gateproof/qlt001/unreachable.go", "return \"unreachable\"")

	evidence := evidenceFromToolOutput(t, scenario, "project",
		"internal/gateproof/qlt001/unreachable.go:10:2: unreachable code\n")
	if len(evidence) != 1 {
		t.Fatalf("evidence = %+v, want one matching finding", evidence)
	}

	evidence = evidenceFromToolOutput(t, scenario, "project",
		"cmd/dead.go:5:1: unreachable code\n")
	if len(evidence) != 0 {
		t.Fatalf("evidence from an unrelated file = %+v, want none", evidence)
	}
}
