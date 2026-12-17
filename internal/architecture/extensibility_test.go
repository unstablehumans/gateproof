package architecture

import (
	"context"
	"io/fs"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/testlang"
)

// TestSyntheticLanguageExtendsTheSystem proves the product requirement
// §23 architecture property: a synthetic language module runs detection,
// applicability, mutation and validation flows through the engine with
// no core package change. The module is registered alongside another
// language through the composition root's extension seam only.
func TestSyntheticLanguageExtendsTheSystem(t *testing.T) {
	application, err := app.NewWithModules(testlang.Module{}, noopModule{id: domain.LanguageID("fakelang")})
	if err != nil {
		t.Fatalf("NewWithModules failed: %v", err)
	}

	manager := &workspaceFactory{t: t}
	runner := &singleResultRunner{
		results: map[string]gates.Result{
			"lint": gates.NewResult(
				"lint",
				0,
				"",
				"",
				time.Second,
				[]gates.Finding{{
					File:    "project/mutations/secret-001.tl",
					Line:    1,
					Rule:    "G101",
					Message: "hardcoded credential",
				}},
			),
		},
	}
	ports := application.EnginePorts(
		staticSource{
			files: map[string][]byte{
				"project/testlang.project": []byte("demo\n"),
				"project/manifest.tl":      []byte("capabilities: crypto\n"),
				"project/main.tl":          []byte("fn main {}\n"),
			},
		},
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
		Scenarios: []catalog.Scenario{cryptoScenario(), networkScenario()},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}

	// Detection found the testlang target through the registry.
	if result.Target.ID != "demo" || result.Target.Language != domain.LanguageID("testlang") {
		t.Errorf("target = %+v, want the testlang demo target", result.Target)
	}

	if len(result.Scenarios) != 2 {
		t.Fatalf("scenario runs = %d, want 2", len(result.Scenarios))
	}

	// Applicability flow: the crypto scenario applies (capability
	// declared), the network scenario does not.
	cryptoRun := result.Scenarios[0]
	if cryptoRun.Verdict != evaluator.VerdictDetected {
		t.Errorf("crypto scenario verdict = %v, want DETECTED", cryptoRun.Verdict)
	}
	networkRun := result.Scenarios[1]
	if networkRun.Verdict != evaluator.VerdictNotApplicable {
		t.Errorf("network scenario verdict = %v, want NOT_APPLICABLE", networkRun.Verdict)
	}
	if networkRun.Reason != "missing-network-capability" {
		t.Errorf("network scenario reason = %q, want missing-network-capability", networkRun.Reason)
	}

	// Mutation and validation flows: the mutated file carries the
	// synthetic secret and validation confirmed the defect. (Workspace
	// layout: baseline base, baseline gate snapshot, scenario base.)
	if cryptoRun.Validation == nil || !cryptoRun.Validation.DefectPresent {
		t.Fatalf("crypto scenario validation = %+v, want a present defect", cryptoRun.Validation)
	}
	scenarioWorkspace := manager.created[2]
	content, readErr := fs.ReadFile(scenarioWorkspace.FS(), "project/mutations/secret-001.tl")
	if readErr != nil {
		t.Fatalf("read mutated file: %v", readErr)
	}
	if !strings.Contains(string(content), "gp-secret-001-token") {
		t.Errorf("mutated file %q does not contain the synthetic secret", content)
	}

	// Metrics over the outcomes.
	verdicts := []evaluator.Verdict{cryptoRun.Verdict, networkRun.Verdict}
	metrics := evaluator.ComputeMetrics(verdicts, 1)
	if metrics.Evaluated != 1 || metrics.Detected != 1 || metrics.NotApplicable != 1 {
		t.Errorf("metrics = %+v, want evaluated/detected/not-applicable 1/1/1", metrics)
	}
	if rate := metrics.DetectionRate(); !rate.IsAvailable || rate.Value != 1 {
		t.Errorf("detection rate = %+v, want 1", rate)
	}
}

// cryptoScenario applies when the project declares the crypto capability.
func cryptoScenario() catalog.Scenario {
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
			Applicability: requiresCapability("crypto"),
		}},
		Evidence:        catalog.EvidenceSpec{Files: []string{"mutations/secret-001.tl"}},
		Recommendations: catalog.LocalizedText{"en": "load the token from configuration"},
		Tests:           []string{"TestSECRET001"},
	}
}

// networkScenario applies when the project declares the network
// capability, which the fixture does not.
func networkScenario() catalog.Scenario {
	scenario := cryptoScenario()
	scenario.ID = "TLS-001"
	scenario.Category = domain.CategoryTLS
	scenario.Implementations = []catalog.Implementation{{
		Language:      domain.LanguageID("testlang"),
		Files:         []catalog.FileSpec{{Path: "mutations/tls-001.tl", Content: "insecure = true\n"}},
		Applicability: requiresCapability("network"),
	}}
	return scenario
}

// requiresCapability returns an applicability condition checking the
// project manifest for a capability.
func requiresCapability(capability string) language.ApplicabilityFunc {
	return func(facts language.Facts) (bool, string) {
		data, err := fs.ReadFile(facts.Files, "project/manifest.tl")
		if err == nil && strings.Contains(string(data), capability) {
			return true, ""
		}
		return false, "missing-" + capability + "-capability"
	}
}

// noopModule is a second registered language detecting no targets,
// proving testlang runs alongside other languages.
type noopModule struct {
	id domain.LanguageID
}

func (m noopModule) Language() domain.LanguageID { return m.id }

func (m noopModule) DetectProjects(context.Context, *language.Workspace) ([]language.Target, error) {
	return []language.Target{}, nil
}

func (m noopModule) PrepareToolchain(
	context.Context,
	*language.Workspace,
	language.Target,
) (language.Toolchain, error) {
	return language.Toolchain{Metadata: map[string]string{}}, nil
}

func (m noopModule) PrepareDependencies(
	context.Context,
	*language.Workspace,
	language.Target,
) error {
	return nil
}

func (m noopModule) EvaluateApplicability(
	_ context.Context,
	_ *language.Workspace,
	_ language.Target,
	condition language.ApplicabilityFunc,
) (language.Applicability, error) {
	applies, reason := condition(language.Facts{Language: m.id})
	return language.Applicability{Applicable: applies, Reason: reason}, nil
}

func (m noopModule) ValidateMutation(
	context.Context,
	*language.Workspace,
	language.Target,
	language.Mutation,
) (language.ValidationResult, error) {
	return language.ValidationResult{DefectPresent: true}, nil
}

// staticSource provides a fixed file set.
type staticSource struct {
	files map[string][]byte
}

func (s staticSource) Capture(context.Context) (domain.Snapshot, error) {
	return domain.Snapshot{Revision: "fixture", Files: s.files}, nil
}

// workspaceFactory creates real isolated workspaces.
type workspaceFactory struct {
	t       *testing.T
	created []*language.Workspace
}

func (f *workspaceFactory) Allocate(_ context.Context, snap domain.Snapshot) (*language.Workspace, error) {
	files := snap.Files
	workspace, err := language.OpenWorkspace(f.t.TempDir())
	if err != nil {
		return nil, err
	}
	for path, content := range files {
		if err := workspace.WriteFile(path, content, 0o600); err != nil {
			return nil, err
		}
	}
	f.created = append(f.created, workspace)
	return workspace, nil
}

func (f *workspaceFactory) Release(context.Context, *language.Workspace) error {
	return nil
}

// singleResultRunner returns the configured results per gate only on
// mutated workspaces (scenario runs); baseline runs stay clean, since a
// pre-existing finding would fail the baseline.
type singleResultRunner struct {
	results map[string]gates.Result
}

func (r *singleResultRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	workspace *language.Workspace,
) (gates.Result, error) {
	results := r.results
	mutated, err := workspace.Exists("project/mutations/secret-001.tl")
	if err != nil {
		return gates.Result{Gate: gate.Name, Err: err}, nil
	}
	if !mutated {
		results = nil
	}
	result, ok := results[gate.Name]
	if !ok {
		result = gates.NewResult(gate.Name, 0, "", "", time.Second, nil)
	}
	result.Gate = gate.Name
	return result, nil
}

func (s staticSource) Open(ctx context.Context) (domain.Session, error) {
	snap, err := s.Capture(ctx)
	return domain.Prepared{Snapshot: snap}, err
}
