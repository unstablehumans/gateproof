package engine_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/mutation"
)

// recorder keeps an ordered event log across fakes.
type recorder struct {
	events []string
}

func (r *recorder) add(event string) {
	r.events = append(r.events, event)
}

func (r *recorder) firstIndex(prefix string) int {
	for i, event := range r.events {
		if strings.HasPrefix(event, prefix) {
			return i
		}
	}
	return -1
}

// fakeSource provides a fixed file set.
type fakeSource struct {
	files map[string][]byte
}

func (s fakeSource) Files(context.Context) (map[string][]byte, error) {
	return s.files, nil
}

// fakeWorkspaceManager creates real isolated workspaces in temp dirs.
type fakeWorkspaceManager struct {
	t        *testing.T
	recorder *recorder
	created  []*language.Workspace
	released []string
}

func (m *fakeWorkspaceManager) Create(
	_ context.Context,
	files map[string][]byte,
) (*language.Workspace, error) {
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

func (m *fakeWorkspaceManager) Release(_ context.Context, workspace *language.Workspace) error {
	m.released = append(m.released, workspace.Root())
	return nil
}

// fakeGateRunner records calls and returns configured results per gate,
// separately for baseline and scenario runs.
type fakeGateRunner struct {
	recorder        *recorder
	manager         *fakeWorkspaceManager
	baselineResults map[string]gates.Result
	results         map[string]gates.Result
}

func (r *fakeGateRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	workspace *language.Workspace,
) (gates.Result, error) {
	r.recorder.add("gate:" + gate.Name + "@" + workspace.Root())

	results := r.results
	if r.manager != nil && len(r.manager.created) > 0 &&
		workspace.Root() == r.manager.created[0].Root() {
		results = r.baselineResults
	}
	result, ok := results[gate.Name]
	if !ok {
		result = gates.NewResult(gate.Name, 0, "", "", time.Second, nil)
	}
	result.Gate = gate.Name
	return result, nil
}

// fakeDetector returns a fixed target.
type fakeDetector struct {
	targets []language.Target
}

func (d fakeDetector) Detect(context.Context, *language.Workspace) ([]language.Target, error) {
	return d.targets, nil
}

// fakeApplicability always applies.
type fakeApplicability struct {
	applicable bool
	reason     string
}

func (a fakeApplicability) Applicable(
	context.Context,
	catalog.Scenario,
	language.Target,
	*language.Workspace,
) (language.Applicability, error) {
	return language.Applicability{Applicable: a.applicable, Reason: a.reason}, nil
}

// fakeMutator applies the scenario's implementation files for real and
// records its calls.
type fakeMutator struct {
	recorder *recorder
	calls    []string
}

func (m *fakeMutator) Mutate(
	_ context.Context,
	scenario catalog.Scenario,
	target language.Target,
	workspace *language.Workspace,
) (language.ValidationResult, error) {
	m.recorder.add("mutate:" + scenario.ID)
	m.calls = append(m.calls, scenario.ID)

	implementation, ok := scenario.ImplementationFor(target.Language)
	if !ok {
		return language.ValidationResult{}, nil
	}
	operations := make([]mutation.AddFile, 0, len(implementation.Files))
	for _, file := range implementation.Files {
		operations = append(operations, mutation.AddFile{Path: file.Path, Content: file.Content})
	}
	if err := mutation.Apply(workspace, operations); err != nil {
		return language.ValidationResult{}, err
	}
	return language.ValidationResult{DefectPresent: true, Issues: []language.ValidationIssue{}}, nil
}

func testScenario(id string) catalog.Scenario {
	return catalog.Scenario{
		ID:          id,
		Version:     "1.0.0",
		Description: catalog.LocalizedText{"en": "injected defect"},
		Category:    domain.CategoryCrypto,
		Severity:    domain.SeverityHigh,
		Implementations: []catalog.Implementation{{
			Language: domain.LanguageID("testlang"),
			Files: []catalog.FileSpec{{
				Path:    "mutations/" + strings.ToLower(id) + ".tl",
				Content: "// " + id + ": injected defect\n",
			}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		}},
		Evidence:        catalog.EvidenceSpec{Files: []string{"crypto/weak_hash.go"}},
		Recommendations: catalog.LocalizedText{"en": "fix it"},
		Tests:           []string{"Test" + id},
	}
}

func testGate(name string) gates.Gate {
	return gates.Gate{
		Name:       name,
		Executable: "tool-" + name,
		Adapter:    "text",
		Timeout:    time.Minute,
		Success:    gates.Criteria{ExitCodes: []int{0}},
		Blocking:   gates.Criteria{ExitCodes: []int{1}},
	}
}

func testPorts(t *testing.T) (engine.Ports, *recorder, *fakeGateRunner, *fakeMutator, *fakeWorkspaceManager) {
	t.Helper()

	rec := &recorder{}
	manager := &fakeWorkspaceManager{t: t, recorder: rec}
	runner := &fakeGateRunner{
		recorder:        rec,
		manager:         manager,
		baselineResults: map[string]gates.Result{},
		results:         map[string]gates.Result{},
	}
	ports := engine.Ports{
		Source:        fakeSource{files: map[string][]byte{"project/testlang.project": []byte("demo\n")}},
		Workspaces:    manager,
		Gates:         runner,
		Detector:      fakeDetector{targets: []language.Target{{ID: "demo", Language: domain.LanguageID("testlang"), Path: "project"}}},
		Applicability: fakeApplicability{applicable: true},
		Mutator:       &fakeMutator{recorder: rec},
	}
	mutator := ports.Mutator.(*fakeMutator)
	return ports, rec, runner, mutator, manager
}

func TestRunExecutesBaselineGatesBeforeAnyMutation(t *testing.T) {
	ports, rec, _, mutator, _ := testPorts(t)
	ports.Gates.(*fakeGateRunner).results = map[string]gates.Result{}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint"), testGate("gitleaks")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}
	if len(mutator.calls) != 1 {
		t.Fatalf("mutator called %d times, want 1", len(mutator.calls))
	}

	firstMutation := rec.firstIndex("mutate:")
	if firstMutation == -1 {
		t.Fatal("no mutation recorded")
	}
	baselineGateCalls := 0
	for i, event := range rec.events {
		if i < firstMutation && strings.HasPrefix(event, "gate:") {
			baselineGateCalls++
		}
	}
	if baselineGateCalls != 2 {
		t.Errorf("%d gate calls before the first mutation, want 2 (all gates on baseline)", baselineGateCalls)
	}
}

func TestRunFailedBaselineAppliesNoMutations(t *testing.T) {
	ports, _, runner, mutator, manager := testPorts(t)
	runner.baselineResults = map[string]gates.Result{
		"lint": gates.NewResult("lint", 1, "issues\n", "", time.Second, nil),
	}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint"), testGate("gitleaks")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateBaselineFailed {
		t.Fatalf("state = %v, want BASELINE_FAILED", result.State)
	}
	if len(mutator.calls) != 0 {
		t.Errorf("mutator called %d times after a failed baseline, want 0", len(mutator.calls))
	}
	if len(result.Scenarios) != 0 {
		t.Errorf("result holds %d scenario runs after a failed baseline, want 0", len(result.Scenarios))
	}
	if !slices.Contains(manager.released, manager.created[0].Root()) {
		t.Error("baseline workspace was not released")
	}
}

func TestRunIsolatesScenarioWorkspaces(t *testing.T) {
	ports, rec, runner, _, manager := testPorts(t)
	runner.results = map[string]gates.Result{}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001"), testScenario("SECRET-002")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}

	if len(manager.created) != 3 {
		t.Fatalf("workspace manager created %d workspaces, want 3 (baseline + one per scenario)", len(manager.created))
	}

	baselineRoot := manager.created[0].Root()
	firstScenarioRoot := manager.created[1].Root()
	secondScenarioRoot := manager.created[2].Root()
	if baselineRoot == firstScenarioRoot || firstScenarioRoot == secondScenarioRoot {
		t.Fatal("scenario workspaces are not distinct")
	}

	// Each scenario's gates run on its own workspace.
	for _, root := range []string{firstScenarioRoot, secondScenarioRoot} {
		found := false
		for _, event := range rec.events {
			if event == "gate:lint@"+root {
				found = true
			}
		}
		if !found {
			t.Errorf("no gate run on scenario workspace %s", root)
		}
	}

	// The first scenario's mutation files are absent from the second
	// scenario's workspace.
	secondWorkspace := manager.created[2]
	if exists, _ := secondWorkspace.Exists("mutations/secret-001.tl"); exists {
		t.Error("first scenario's mutation file leaked into second scenario's workspace")
	}
	if exists, _ := secondWorkspace.Exists("mutations/secret-002.tl"); !exists {
		t.Error("second scenario's mutation file missing from its own workspace")
	}
}

func TestRunAllGatesRunDespiteFirstGateFindingDefect(t *testing.T) {
	ports, _, runner, _, _ := testPorts(t)
	runner.results = map[string]gates.Result{
		"lint": gates.NewResult(
			"lint",
			1,
			"",
			"",
			time.Second,
			[]gates.Finding{{File: "crypto/weak_hash.go", Line: 12, Rule: "G401", Message: "weak hash"}},
		),
		"gitleaks": gates.NewResult("gitleaks", 0, "", "", time.Second, nil),
	}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint"), testGate("gitleaks")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}

	scenarioRun := result.Scenarios[0]
	gateNames := make([]string, 0, len(scenarioRun.GateRuns))
	for _, run := range scenarioRun.GateRuns {
		gateNames = append(gateNames, run.Gate.Name)
	}
	if !slices.Equal(gateNames, []string{"lint", "gitleaks"}) {
		t.Errorf("scenario ran gates %v, want both [lint gitleaks]", gateNames)
	}
	if scenarioRun.Verdict != evaluator.VerdictBlocked {
		t.Errorf("verdict = %v, want BLOCKED", scenarioRun.Verdict)
	}
}

func TestRunComputesScenarioVerdicts(t *testing.T) {
	ports, _, runner, _, _ := testPorts(t)
	runner.results = map[string]gates.Result{
		"lint": gates.NewResult(
			"lint",
			0,
			"",
			"",
			time.Second,
			[]gates.Finding{{File: "crypto/weak_hash.go", Line: 12, Rule: "G401", Message: "weak hash"}},
		),
	}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if got := result.Scenarios[0].Verdict; got != evaluator.VerdictDetected {
		t.Errorf("verdict = %v, want DETECTED", got)
	}
	if result.Target.ID != "demo" {
		t.Errorf("target = %q, want demo", result.Target.ID)
	}
}

func TestRunReportsNotApplicableScenarios(t *testing.T) {
	ports, _, runner, mutator, _ := testPorts(t)
	runner.results = map[string]gates.Result{}
	ports.Applicability = fakeApplicability{applicable: false, reason: "missing-dependency"}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	scenarioRun := result.Scenarios[0]
	if scenarioRun.Verdict != evaluator.VerdictNotApplicable {
		t.Errorf("verdict = %v, want NOT_APPLICABLE", scenarioRun.Verdict)
	}
	if scenarioRun.Reason != "missing-dependency" {
		t.Errorf("reason = %q, want missing-dependency", scenarioRun.Reason)
	}
	if len(mutator.calls) != 0 {
		t.Errorf("mutator called for a non-applicable scenario %d times, want 0", len(mutator.calls))
	}
	if len(scenarioRun.GateRuns) != 0 {
		t.Errorf("gates ran for a non-applicable scenario, want none")
	}
}

func TestRunReportsInvalidMutations(t *testing.T) {
	ports, _, runner, mutator, _ := testPorts(t)
	runner.results = map[string]gates.Result{}
	ports.Mutator = &invalidatingMutator{recorder: mutator.recorder}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	scenarioRun := result.Scenarios[0]
	if scenarioRun.Verdict != evaluator.VerdictInvalid {
		t.Errorf("verdict = %v, want INVALID", scenarioRun.Verdict)
	}
	if len(scenarioRun.GateRuns) != 0 {
		t.Errorf("gates ran for an invalid mutation, want none")
	}
}

// invalidatingMutator fails validation.
type invalidatingMutator struct {
	recorder *recorder
}

func (m *invalidatingMutator) Mutate(
	_ context.Context,
	scenario catalog.Scenario,
	_ language.Target,
	_ *language.Workspace,
) (language.ValidationResult, error) {
	m.recorder.add("mutate:" + scenario.ID)
	return language.ValidationResult{
		DefectPresent: false,
		Issues:        []language.ValidationIssue{},
	}, nil
}

func TestRunCancelledDuringLastScenarioGates(t *testing.T) {
	ports, _, _, mutator, _ := testPorts(t)
	ctx, cancel := context.WithCancelCause(context.Background())
	ports.Gates = &cancellingRunner{cancelOnCall: 2, cancel: cancel, cause: context.Canceled}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(ctx, assessment, ports)

	if result.State != domain.StateCancelled {
		t.Fatalf("state = %v, want CANCELLED (cancellation during the last scenario's gates)", result.State)
	}
	if !errors.Is(result.Err, context.Canceled) {
		t.Errorf("result error = %v, want context.Canceled", result.Err)
	}
	if len(result.Baseline) != 1 {
		t.Errorf("baseline partial results not preserved: %d runs", len(result.Baseline))
	}
	if len(result.Scenarios) != 1 {
		t.Fatalf("interrupted scenario not preserved: %d runs", len(result.Scenarios))
	}
	if got := result.Scenarios[0].Verdict; got != evaluator.VerdictCancelled {
		t.Errorf("interrupted scenario verdict = %v, want CANCELLED", got)
	}
	if len(mutator.calls) != 1 {
		t.Errorf("mutator called %d times, want 1 (the scenario did start)", len(mutator.calls))
	}
}

func TestRunDeadlineDuringBaseline(t *testing.T) {
	ports, _, _, mutator, _ := testPorts(t)
	ctx, cancel := context.WithCancelCause(context.Background())
	ports.Gates = &cancellingRunner{cancelOnCall: 1, cancel: cancel, cause: context.DeadlineExceeded}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(ctx, assessment, ports)

	if result.State != domain.StateTimeout {
		t.Fatalf("state = %v, want TIMEOUT (deadline during the baseline gates)", result.State)
	}
	if result.State == domain.StateBaselineFailed {
		t.Fatal("deadline during baseline mapped to BASELINE_FAILED, want TIMEOUT")
	}
	if !errors.Is(result.Err, context.DeadlineExceeded) {
		t.Errorf("result error = %v, want context.DeadlineExceeded", result.Err)
	}
	if len(result.Baseline) != 1 {
		t.Errorf("baseline partial results not preserved: %d runs", len(result.Baseline))
	}
	if len(result.Scenarios) != 0 {
		t.Errorf("scenarios ran after a baseline-phase deadline: %d", len(result.Scenarios))
	}
	if len(mutator.calls) != 0 {
		t.Errorf("mutator called %d times after a baseline deadline, want 0", len(mutator.calls))
	}
}

func TestRunGateLocalTimeoutDoesNotStopAssessment(t *testing.T) {
	ports, _, runner, _, _ := testPorts(t)
	runner.results = map[string]gates.Result{}
	ports.Gates = &timingOutRunner{}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (gate-local timeout is not an assessment timeout)", result.State)
	}
	if got := result.Scenarios[0].Verdict; got != evaluator.VerdictTimeout {
		t.Errorf("scenario verdict = %v, want TIMEOUT (gate-local)", got)
	}
}

// cancellingRunner aborts the assessment context on a configured call.
type cancellingRunner struct {
	calls       int
	cancelOnCall int
	cancel      context.CancelCauseFunc
	cause       error
}

func (r *cancellingRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	_ *language.Workspace,
) (gates.Result, error) {
	r.calls++
	if r.calls == r.cancelOnCall {
		r.cancel(r.cause)
		return gates.Result{Gate: gate.Name, Err: r.cause}, nil
	}
	return gates.NewResult(gate.Name, 0, "", "", time.Second, nil), nil
}

// timingOutRunner returns a timed-out result for scenario runs and a
// clean result for the baseline run.
type timingOutRunner struct {
	calls int
}

func (r *timingOutRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	_ *language.Workspace,
) (gates.Result, error) {
	r.calls++
	result := gates.NewResult(gate.Name, 0, "", "", time.Second, nil)
	if r.calls > 1 {
		result.MarkTimedOut()
	}
	return result, nil
}

func TestRunCancelledBeforeScenarios(t *testing.T) {
	ports, _, runner, mutator, _ := testPorts(t)
	runner.results = map[string]gates.Result{}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("lint")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(ctx, assessment, ports)

	if result.State != domain.StateCancelled {
		t.Fatalf("state = %v, want CANCELLED", result.State)
	}
	if len(mutator.calls) != 0 {
		t.Errorf("mutator called %d times on a cancelled assessment, want 0", len(mutator.calls))
	}
}
