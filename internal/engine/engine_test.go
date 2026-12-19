package engine_test

import (
	"context"
	"errors"
	"slices"
	"strings"
	"sync"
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

// recorder keeps an ordered event log across fakes. It is safe for
// concurrent use because parallel scenario runs record from several
// workers.
type recorder struct {
	mu     sync.Mutex
	events []string
}

func (r *recorder) add(event string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.events = append(r.events, event)
}

func (r *recorder) firstIndex(prefix string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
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

func (s fakeSource) Capture(context.Context) (domain.Snapshot, error) {
	return domain.Snapshot{Revision: "fixture", Files: s.files}, nil
}

// fakeWorkspaceManager creates real isolated workspaces in temp dirs. It
// is safe for concurrent use.
type fakeWorkspaceManager struct {
	t        *testing.T
	recorder *recorder
	mu       sync.Mutex
	created  []*language.Workspace
	released []string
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
	m.mu.Lock()
	m.created = append(m.created, workspace)
	m.mu.Unlock()
	return workspace, nil
}

func (m *fakeWorkspaceManager) Release(_ context.Context, workspace *language.Workspace) error {
	m.mu.Lock()
	m.released = append(m.released, workspace.Root())
	m.mu.Unlock()
	return nil
}

// fakeGateRunner records calls and returns configured results per gate,
// separately for baseline and scenario runs. The baseline phase is
// recognized from the event log: gates running before the first mutation
// are baseline runs.
type fakeGateRunner struct {
	recorder        *recorder
	baselineResults map[string]gates.Result
	results         map[string]gates.Result
}

func (r *fakeGateRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	workspace *language.Workspace,
) (gates.Result, error) {
	gate.Observe(true)
	defer gate.Observe(false)
	r.recorder.add("gate:" + gate.Name + "@" + workspace.Root())

	results := r.results
	if r.recorder != nil && r.recorder.firstIndex("mutate:") == -1 {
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

// fakePlanner freezes the test implementation files and
// records its calls. It is safe for concurrent use.
type fakePlanner struct {
	recorder *recorder
	mu       sync.Mutex
	calls    []string
	validate mutation.Validator
}

func (m *fakePlanner) Generate(_ context.Context, scenario catalog.Scenario, b mutation.Binding) (*mutation.Plan, error) {
	m.recorder.add("mutate:" + scenario.ID)
	m.mu.Lock()
	m.calls = append(m.calls, scenario.ID)
	m.mu.Unlock()

	implementation, _ := scenario.ImplementationFor(b.Target.Language)
	var ops []mutation.AddFile
	for _, file := range implementation.Files {
		ops = append(ops, mutation.AddFile{Path: file.Path, Content: file.Content})
	}
	validate := m.validate
	if validate == nil {
		validate = func(_ context.Context, _ *language.Workspace, _ language.Target, _ language.Mutation) (language.ValidationResult, error) {
			m.recorder.add("validate:" + scenario.ID)
			return language.ValidationResult{DefectPresent: true}, nil
		}
	}
	return mutation.NewPlan(b, ops, validate)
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

func testPorts(t *testing.T) (engine.Ports, *recorder, *fakeGateRunner, *fakePlanner, *fakeWorkspaceManager) {
	t.Helper()

	rec := &recorder{}
	manager := &fakeWorkspaceManager{t: t, recorder: rec}
	runner := &fakeGateRunner{
		recorder:        rec,
		baselineResults: map[string]gates.Result{},
		results:         map[string]gates.Result{},
	}
	ports := engine.Ports{
		Source:        fakeSource{files: map[string][]byte{"project/testlang.project": []byte("demo\n")}},
		Workspaces:    manager,
		Gates:         runner,
		Detector:      fakeDetector{targets: []language.Target{{ID: "demo", Language: domain.LanguageID("testlang"), Path: "project"}}},
		Applicability: fakeApplicability{applicable: true},
		Planner:       &fakePlanner{recorder: rec},
	}
	mutator := ports.Planner.(*fakePlanner)
	return ports, rec, runner, mutator, manager
}

// moduleRecordingRunner records the module path of every gate copy it
// executes.
type moduleRecordingRunner struct {
	modules []string
}

func (r *moduleRecordingRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	_ *language.Workspace,
) (gates.Result, error) {
	r.modules = append(r.modules, gate.Module)
	return gates.NewResult(gate.Name, 0, "", "", time.Second, nil), nil
}

// goScenario returns a scenario with a Go implementation so the engine
// runs its scenario gate phase for a Go target.
func goScenario(id string) catalog.Scenario {
	scenario := testScenario(id)
	scenario.Implementations[0].Language = domain.LanguageID("go")
	return scenario
}

// TestRunEnrichesGateCopiesWithTargetModulePath asserts the engine
// provides the selected target's module path as runtime metadata on the
// gate definitions it executes: every baseline and scenario gate copy
// carries it.
func TestRunEnrichesGateCopiesWithTargetModulePath(t *testing.T) {
	ports, _, _, _, _ := testPorts(t)
	runner := &moduleRecordingRunner{}
	ports.Gates = runner
	ports.Detector = fakeDetector{targets: []language.Target{{
		ID:       "go:.",
		Language: domain.LanguageID("go"),
		Path:     ".",
		Metadata: map[string]string{"module": "example.com/mod"},
	}}}
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("unit"), testGate("vet")},
		Scenarios: []catalog.Scenario{goScenario("CRYPTO-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}
	// Two gates, one baseline run and one scenario run each.
	if len(runner.modules) != 4 {
		t.Fatalf("gate copies executed = %d, want 4 (modules: %v)", len(runner.modules), runner.modules)
	}
	for i, module := range runner.modules {
		if module != "example.com/mod" {
			t.Errorf("gate copy %d module = %q, want example.com/mod", i, module)
		}
	}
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

func TestRunGatesDoNotSeeEachOthersFileChanges(t *testing.T) {
	ports, _, _, _, manager := testPorts(t)
	runner := &isolationRunner{t: t}
	ports.Gates = runner
	assessment := engine.Assessment{
		Gates:     []gates.Gate{testGate("writer"), testGate("reader")},
		Scenarios: []catalog.Scenario{testScenario("SECRET-001")},
	}

	result := engine.Run(context.Background(), assessment, ports)

	if result.State != domain.StateCompleted {
		t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
	}

	if len(runner.observations) != 2 {
		t.Fatalf("reader observed %d runs, want 2 (baseline and scenario)", len(runner.observations))
	}
	baseline, scenario := runner.observations[0], runner.observations[1]
	if baseline.markerSeen {
		t.Error("reader saw the writer's marker file on the baseline run")
	}
	if baseline.mutationSeen {
		t.Error("reader saw the mutation on the baseline run")
	}
	if scenario.markerSeen {
		t.Error("reader saw the writer's marker file on the scenario run")
	}
	if !scenario.mutationSeen {
		t.Error("reader did not see the mutation on the scenario run")
	}

	// The writer's changes stayed inside its own workspace snapshot:
	// neither the baseline workspace nor the scenario workspace carries
	// the marker.
	for _, base := range []*language.Workspace{manager.created[0], manager.created[3]} {
		exists, err := base.Exists("writer-marker.txt")
		if err != nil {
			t.Fatalf("inspect %s: %v", base.Root(), err)
		}
		if exists {
			t.Errorf("marker leaked into workspace %s", base.Root())
		}
	}
}

type gateObservation struct {
	markerSeen   bool
	mutationSeen bool
}

// isolationRunner writes a marker file from the writer gate and records
// what the reader gate observes.
type isolationRunner struct {
	t            *testing.T
	observations []gateObservation
}

func (r *isolationRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	workspace *language.Workspace,
) (gates.Result, error) {
	switch gate.Name {
	case "writer":
		if err := workspace.WriteFile("writer-marker.txt", []byte("marker\n"), 0o600); err != nil {
			r.t.Fatalf("writer gate failed: %v", err)
		}
	case "reader":
		markerSeen, err := workspace.Exists("writer-marker.txt")
		if err != nil {
			r.t.Fatalf("reader gate failed: %v", err)
		}
		mutationSeen, err := workspace.Exists("project/mutations/secret-001.tl")
		if err != nil {
			r.t.Fatalf("reader gate failed: %v", err)
		}
		r.observations = append(r.observations, gateObservation{
			markerSeen:   markerSeen,
			mutationSeen: mutationSeen,
		})
	}
	return gates.NewResult(gate.Name, 0, "", "", time.Second, nil), nil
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

	// Workspace layout: preparation, baseline gates, then validation
	// and independent replay for each scenario gate.
	expectedCreations := 1 + len(assessment.Gates) + len(assessment.Scenarios)*(1+len(assessment.Gates))
	if len(manager.created) != expectedCreations {
		t.Fatalf(
			"workspace manager created %d workspaces, want %d (baseline + per-scenario bases and gate snapshots)",
			len(manager.created),
			expectedCreations,
		)
	}

	baselineBase := manager.created[0]
	firstScenarioBase := manager.created[2]
	firstScenarioSnapshot := manager.created[3]
	secondScenarioBase := manager.created[4]
	secondScenarioSnapshot := manager.created[5]

	roots := []string{
		baselineBase.Root(),
		firstScenarioBase.Root(),
		firstScenarioSnapshot.Root(),
		secondScenarioBase.Root(),
		secondScenarioSnapshot.Root(),
	}
	for i, root := range roots {
		for j, other := range roots {
			if i != j && root == other {
				t.Fatalf("workspaces %d and %d share root %s", i, j, root)
			}
		}
	}

	// Each scenario's gates ran on that scenario's snapshot.
	for _, snapshot := range []*language.Workspace{firstScenarioSnapshot, secondScenarioSnapshot} {
		found := false
		for _, event := range rec.events {
			if event == "gate:lint@"+snapshot.Root() {
				found = true
			}
		}
		if !found {
			t.Errorf("no gate run on scenario snapshot %s", snapshot.Root())
		}
	}

	// The first scenario's mutation files are absent from the second
	// scenario's base and snapshot; its own files are present.
	for _, workspace := range []*language.Workspace{secondScenarioBase, secondScenarioSnapshot} {
		exists, err := workspace.Exists("project/mutations/secret-001.tl")
		if err != nil {
			t.Fatalf("inspect %s: %v", workspace.Root(), err)
		}
		if exists {
			t.Errorf("first scenario's mutation file leaked into %s", workspace.Root())
		}
		if exists, err := workspace.Exists("project/mutations/secret-002.tl"); err != nil {
			t.Fatalf("inspect %s: %v", workspace.Root(), err)
		} else if !exists {
			t.Errorf("second scenario's mutation file missing from %s", workspace.Root())
		}
	}
	if exists, _ := firstScenarioBase.Exists("project/mutations/secret-001.tl"); !exists {
		t.Error("first scenario's mutation file missing from its own workspace")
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
			[]gates.Finding{{File: "project/crypto/weak_hash.go", Line: 12, Rule: "G401", Message: "weak hash"}},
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
			[]gates.Finding{{File: "project/crypto/weak_hash.go", Line: 12, Rule: "G401", Message: "weak hash"}},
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
	mutator.validate = func(context.Context, *language.Workspace, language.Target, language.Mutation) (language.ValidationResult, error) {
		return language.ValidationResult{}, nil
	}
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
	calls        int
	cancelOnCall int
	cancel       context.CancelCauseFunc
	cause        error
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

type countingSource struct{ calls int }

func (s *countingSource) Capture(context.Context) (domain.Snapshot, error) {
	s.calls++
	return domain.Snapshot{Revision: "fixture", Files: map[string][]byte{"file": []byte("original")}}, nil
}
func TestSingleCapture(t *testing.T) {
	ports, _, _, _, _ := testPorts(t)
	src := &countingSource{}
	ports.Source = src
	got := engine.Run(t.Context(), engine.Assessment{Gates: []gates.Gate{testGate("lint")}, Scenarios: []catalog.Scenario{testScenario("SECRET-001")}}, ports)
	if src.calls != 1 || got.Revision != "fixture" || got.Err != nil {
		t.Fatal(src.calls, got)
	}
}

func TestNestedGateDiagnostic(t *testing.T) {
	ports, _, _, _, _ := testPorts(t)
	r := &nestedGateRunner{t}
	ports.Gates = r
	ports.Detector = fakeDetector{targets: []language.Target{{ID: "go:.", Language: "go", Path: ".", Metadata: map[string]string{"module": "example.com/mod"}}}}
	gate := testGate("unit")
	gate.Scope = "internal"
	result := engine.Run(t.Context(), engine.Assessment{Gates: []gates.Gate{gate}, Scenarios: []catalog.Scenario{goScenario("QLT-001")}}, ports)
	if result.State != domain.StateCompleted {
		t.Fatal(result.State, result.Err)
	}
}

type nestedGateRunner struct{ t *testing.T }

func (r *nestedGateRunner) RunGate(_ context.Context, g gates.Gate, _ *language.Workspace) (gates.Result, error) {
	for _, name := range []string{"defect.go", "example.com/mod/internal/pkg/defect.go"} {
		data := `{"Action":"output","Package":"example.com/mod/internal/pkg","Output":"` + name + `:9: error\n"}` + "\n" + `{"Action":"fail","Package":"example.com/mod/internal/pkg"}` + "\n"
		f, err := (gates.GoTestAdapter{}).Parse(g, data, "")
		if err != nil || len(f) != 1 || f[0].File != "internal/pkg/defect.go" {
			r.t.Error("incorrect package provenance", f, err)
		}
	}
	return gates.NewResult(g.Name, 0, "", "", time.Second, nil), nil
}

func (s fakeSource) Open(ctx context.Context) (domain.Session, error) {
	snap, err := s.Capture(ctx)
	return domain.Prepared{Snapshot: snap}, err
}

func (s *countingSource) Open(ctx context.Context) (domain.Session, error) {
	snap, err := s.Capture(ctx)
	return domain.Prepared{Snapshot: snap}, err
}
