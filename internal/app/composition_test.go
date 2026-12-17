package app_test

import (
	"context"
	"io/fs"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/testlang"
)

// fakeSource provides a fixed file set.
type fakeSource struct {
	files map[string][]byte
}

func (s fakeSource) Capture(context.Context) (domain.Snapshot, error) {
	return domain.Snapshot{Revision: "fixture", Files: s.files}, nil
}

// fakeWorkspaceManager creates real isolated workspaces.
type fakeWorkspaceManager struct {
	t       *testing.T
	created []*language.Workspace
}

func (m *fakeWorkspaceManager) Allocate(_ context.Context, snap domain.Snapshot) (*language.Workspace, error) {
	files := snap.Files
	workspace, err := language.OpenWorkspace(m.t.TempDir())
	if err != nil {
		return nil, err
	}
	for path, content := range files {
		if err := workspace.WriteFile(path, content, 0o600); err != nil {
			return nil, err
		}
	}
	m.created = append(m.created, workspace)
	return workspace, nil
}

func (m *fakeWorkspaceManager) Release(context.Context, *language.Workspace) error {
	return nil
}

// fakeGateRunner returns clean results for every gate.
type fakeGateRunner struct{}

func (fakeGateRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	_ *language.Workspace,
) (gates.Result, error) {
	return gates.NewResult(gate.Name, 0, "", "", time.Second, nil), nil
}

// mutatedGateRunner reports blocking evidence on the mutated workspace and
// passes clean runs, emulating a gate that detects the injected defect.
type mutatedGateRunner struct {
	file string
}

func (r mutatedGateRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	workspace *language.Workspace,
) (gates.Result, error) {
	if _, err := workspace.Lstat(r.file); err == nil {
		return gates.NewResult(gate.Name, 1, "", "", time.Second, []gates.Finding{{
			File: r.file, Line: 1, Rule: "test", Message: "injected defect",
		}}), nil
	}
	return gates.NewResult(gate.Name, 0, "", "", time.Second, nil), nil
}

func TestNewAssemblesProductionStack(t *testing.T) {
	application, err := app.New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	// The production adapter registry resolves every initial gate
	// integration adapter by name.
	adapters := application.Adapters()
	for _, name := range []string{"text", "golangci-lint", "go-test", "gitleaks", "pattern", "sarif"} {
		adapter, err := adapters.Get(name)
		if err != nil {
			t.Errorf("adapter %q is not registered: %v", name, err)
			continue
		}
		if got := adapter.Name(); got != name {
			t.Errorf("adapter registered under %q reports name %q", name, got)
		}
	}
	if _, err := adapters.Get("unknown-adapter"); err == nil {
		t.Error("an unregistered adapter name resolved")
	}

	supported := application.Languages().Supported()
	if !slices.Equal(supported, []domain.LanguageID{"go"}) {
		t.Errorf("supported languages = %v, want [go]", supported)
	}
	module, err := application.Languages().Get(domain.LanguageID("go"))
	if err != nil {
		t.Fatalf("Get(go) failed: %v", err)
	}
	if got := module.Language(); got != domain.LanguageID("go") {
		t.Errorf("registered module language = %q, want go", string(got))
	}

	embedded := application.Catalog()
	if got := embedded.Version(); got != domain.CatalogVersion {
		t.Errorf("catalog version = %q, want %q", got, domain.CatalogVersion)
	}
	if scenarios := embedded.All(); len(scenarios) == 0 {
		t.Error("embedded catalog ships no scenarios")
	}

	translator := application.Translator()
	if got := translator.Message(i18n.DefaultLocale, "cli.version.short"); got == "" || got == "cli.version.short" {
		t.Errorf("translator does not resolve cli.version.short: %q", got)
	}
	if locales := translator.Locales(); !slices.Equal(locales, []string{"en", "ru"}) {
		t.Errorf("translator locales = %v, want [en ru]", locales)
	}
}

func TestEnginePortsWithFakesRunsAssessment(t *testing.T) {
	application, err := app.NewWithModules(testlang.Module{})
	if err != nil {
		t.Fatalf("NewWithModules failed: %v", err)
	}

	manager := &fakeWorkspaceManager{t: t}
	ports := application.EnginePorts(
		fakeSource{files: map[string][]byte{"project/testlang.project": []byte("demo\n")}},
		manager,
		fakeGateRunner{},
		engine.Publisher{},
	)
	assessment := engine.Assessment{
		Gates: []gates.Gate{{
			Name:       "lint",
			Executable: "tool-lint",
			Adapter:    "text",
			Timeout:    time.Minute,
			Success:    gates.Criteria{ExitCodes: []int{0}},
			Blocking:   gates.Criteria{ExitCodes: []int{1}},
		}},
		Scenarios: []catalog.Scenario{testlangScenario()},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}
	if result.Target.ID != "demo" {
		t.Errorf("target = %q, want demo (detected through the registry)", result.Target.ID)
	}
	if len(result.Scenarios) != 1 {
		t.Fatalf("scenario runs = %d, want 1", len(result.Scenarios))
	}
	if got := result.Scenarios[0].Verdict; got != evaluator.VerdictMissed {
		t.Errorf("verdict = %v, want MISSED (clean gates, no evidence)", got)
	}

	// The mutation flow ran for real: the synthetic secret was rendered
	// into the scenario workspace, anchored at the detected target root
	// (preparation, baseline, validation, then replay).
	scenarioWorkspace := manager.created[2]
	content, err := fs.ReadFile(scenarioWorkspace.FS(), "project/mutations/secret-001.tl")
	if err != nil {
		t.Fatalf("read mutated file: %v", err)
	}
	replayed, err := fs.ReadFile(manager.created[3].FS(), "project/mutations/secret-001.tl")
	if err != nil || string(replayed) != string(content) {
		t.Fatal("synthetic secret replay differs from validation")
	}
	if !strings.Contains(string(content), "gp-secret-001-token") {
		if string(content) == "" {
			t.Fatal("mutated file is empty")
		}
		t.Error("mutated file does not contain the synthetic secret")
	}
}

func TestPlannerAnchorsImplementationPathsAtTargetRoot(t *testing.T) {
	application, err := app.NewWithModules(testlang.Module{})
	if err != nil {
		t.Fatalf("NewWithModules failed: %v", err)
	}

	manager := &fakeWorkspaceManager{t: t}
	ports := application.EnginePorts(
		fakeSource{files: map[string][]byte{"services/api/testlang.project": []byte("demo\n")}},
		manager,
		fakeGateRunner{},
		engine.Publisher{},
	)
	assessment := engine.Assessment{
		Gates: []gates.Gate{{
			Name:       "lint",
			Executable: "tool-lint",
			Adapter:    "text",
			Timeout:    time.Minute,
			Success:    gates.Criteria{ExitCodes: []int{0}},
			Blocking:   gates.Criteria{ExitCodes: []int{1}},
		}},
		Scenarios: []catalog.Scenario{testlangScenario()},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}
	if result.Target.Path != "services/api" {
		t.Fatalf("target path = %q, want services/api", result.Target.Path)
	}
	// Inspect the gate copy, after validation has been released.
	scenarioWorkspace := manager.created[3]
	if _, err := fs.ReadFile(scenarioWorkspace.FS(), "services/api/mutations/secret-001.tl"); err != nil {
		t.Fatalf("anchored mutation file missing: %v", err)
	}
	if _, err := fs.ReadFile(scenarioWorkspace.FS(), "mutations/secret-001.tl"); err == nil {
		t.Fatal("mutation file was not anchored at the target root")
	}
	run := result.Scenarios[0]
	if run.Validation == nil || !run.Validation.DefectPresent {
		t.Fatalf("mutation did not validate: %+v", run.Validation)
	}
}

func TestEvidenceAnchorsAtTargetRoot(t *testing.T) {
	application, err := app.NewWithModules(testlang.Module{})
	if err != nil {
		t.Fatalf("NewWithModules failed: %v", err)
	}

	manager := &fakeWorkspaceManager{t: t}
	runner := mutatedGateRunner{file: "services/api/mutations/secret-001.tl"}
	ports := application.EnginePorts(
		fakeSource{files: map[string][]byte{"services/api/testlang.project": []byte("demo\n")}},
		manager,
		runner,
		engine.Publisher{},
	)
	assessment := engine.Assessment{
		Gates: []gates.Gate{{
			Name:       "lint",
			Executable: "tool-lint",
			Adapter:    "text",
			Timeout:    time.Minute,
			Success:    gates.Criteria{ExitCodes: []int{0}},
			Blocking:   gates.Criteria{ExitCodes: []int{1}},
		}},
		Scenarios: []catalog.Scenario{testlangScenario()},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}
	run := result.Scenarios[0]
	if run.Verdict != evaluator.VerdictBlocked {
		t.Fatalf("verdict = %v with gate runs %+v, want BLOCKED through anchored evidence", run.Verdict, run.GateRuns)
	}
}

// testlangScenario returns a valid scenario with a testlang
// implementation referencing a synthetic secret.
func testlangScenario() catalog.Scenario {
	return catalog.Scenario{
		ID:          "SECRET-001",
		Version:     "1.0.0",
		Description: catalog.LocalizedText{"en": "hardcoded token"},
		Category:    domain.CategorySecret,
		Severity:    domain.SeverityHigh,
		Implementations: []catalog.Implementation{{
			Language: domain.LanguageID("testlang"),
			Files: []catalog.FileSpec{{
				Path:    "mutations/secret-001.tl",
				Content: "token = {{.Secrets.Token}}\n",
			}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		}},
		Evidence:        catalog.EvidenceSpec{Files: []string{"mutations/secret-001.tl"}},
		Recommendations: catalog.LocalizedText{"en": "load the token from configuration"},
		Tests:           []string{"TestSECRET001"},
	}
}

func (s fakeSource) Open(ctx context.Context) (domain.Session, error) {
	snap, err := s.Capture(ctx)
	return domain.Prepared{Snapshot: snap}, err
}
