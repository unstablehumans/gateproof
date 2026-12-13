package engine

import (
	"context"
	"errors"
	"fmt"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
)

// SourceProvider provides the assessed project's file content.
type SourceProvider interface {
	// Files returns the project files as relative paths with contents.
	Files(ctx context.Context) (map[string][]byte, error)
}

// WorkspaceManager creates and releases isolated workspaces.
type WorkspaceManager interface {
	// Create returns a new isolated workspace populated with the files.
	Create(ctx context.Context, files map[string][]byte) (*language.Workspace, error)
	// Release releases the workspace and its resources.
	Release(ctx context.Context, workspace *language.Workspace) error
}

// GateRunner runs one quality gate against a workspace. The engine calls
// it once per gate; one gate's result never stops the remaining gates.
type GateRunner interface {
	// RunGate runs the gate and returns its captured result.
	RunGate(ctx context.Context, gate gates.Gate, workspace *language.Workspace) (gates.Result, error)
}

// Detector detects candidate project targets in a workspace.
type Detector interface {
	// Detect returns the candidate targets.
	Detect(ctx context.Context, workspace *language.Workspace) ([]language.Target, error)
}

// ApplicabilityEvaluator reports whether a scenario applies to a target.
type ApplicabilityEvaluator interface {
	// Applicable evaluates the scenario's applicability conditions.
	Applicable(
		ctx context.Context,
		scenario catalog.Scenario,
		target language.Target,
		workspace *language.Workspace,
	) (language.Applicability, error)
}

// Mutator applies a scenario's implementation to a workspace and
// validates the injected defect.
type Mutator interface {
	// Mutate mutates the workspace for the scenario's implementation and
	// returns the mutation validation result.
	Mutate(
		ctx context.Context,
		scenario catalog.Scenario,
		target language.Target,
		workspace *language.Workspace,
	) (language.ValidationResult, error)
}

// Ports bundles the engine's collaborators. Real implementations land
// with roadmap changes 02 (sources, configuration) and 03 (execution);
// this change runs the engine over in-memory fakes.
type Ports struct {
	Source        SourceProvider
	Workspaces    WorkspaceManager
	Gates         GateRunner
	Detector      Detector
	Applicability ApplicabilityEvaluator
	Mutator       Mutator
	// Progress receives typed progress events. The zero value discards
	// events.
	Progress Publisher
}

// Assessment is the input for one assessment run.
type Assessment struct {
	// TargetID optionally selects the assessed target; empty selects the
	// only detected target and fails when several are detected.
	TargetID string
	// Gates are the configured quality gates.
	Gates []gates.Gate
	// Scenarios are the selected scenarios, in selection order.
	Scenarios []catalog.Scenario
}

// ScenarioRun is the outcome of one scenario in an assessment.
type ScenarioRun struct {
	// Scenario is the assessed scenario.
	Scenario catalog.Scenario
	// Verdict is the scenario's verdict.
	Verdict evaluator.Verdict
	// Reason is a machine-readable reason, set for NOT_APPLICABLE.
	Reason string
	// Validation is the mutation validation result, nil when the
	// scenario was not mutated.
	Validation *language.ValidationResult
	// GateRuns are the per-gate evaluation inputs of the mutated run.
	GateRuns []evaluator.GateRun
	// Err is the scenario's execution error, if any.
	Err error
}

// Result is the outcome of an assessment.
type Result struct {
	// State is the final lifecycle state.
	State domain.AssessmentState
	// Target is the assessed target.
	Target language.Target
	// Baseline holds the baseline gate runs.
	Baseline []evaluator.GateRun
	// Scenarios holds the per-scenario runs, in selection order.
	Scenarios []ScenarioRun
	// Err is the assessment-level error for failure states.
	Err error
}

// Run orchestrates the assessment: prepare the source and workspace,
// detect and select the target, run every configured gate on the
// unmodified baseline, then run each scenario on its own isolated
// workspace with a mutation and all gates again. Baseline failure ends
// the assessment before any mutation; cancellation and timeouts stop the
// run and release resources.
func Run(ctx context.Context, assessment Assessment, ports Ports) Result {
	result := Result{}
	machine := NewStateMachine()

	fail := func(err error) Result {
		_ = machine.TransitionTo(domain.StateFailed)
		result.State = machine.State()
		result.Err = err
		return result
	}

	if err := transitionTo(machine, ports, domain.StatePreparing); err != nil {
		return fail(err)
	}
	if err := checkContext(ctx, machine, &result); err != nil {
		return result
	}

	files, err := ports.Source.Files(ctx)
	if err != nil {
		return fail(fmt.Errorf("engine: provide source: %w", err))
	}
	baselineWorkspace, err := ports.Workspaces.Create(ctx, files)
	if err != nil {
		return fail(fmt.Errorf("engine: create baseline workspace: %w", err))
	}
	defer releaseWorkspace(ctx, ports, baselineWorkspace)

	targets, err := ports.Detector.Detect(ctx, baselineWorkspace)
	if err != nil {
		return fail(fmt.Errorf("engine: detect targets: %w", err))
	}
	target, err := selectTarget(assessment.TargetID, targets)
	if err != nil {
		return fail(err)
	}
	result.Target = target

	if err := transitionTo(machine, ports, domain.StateBaseline); err != nil {
		return fail(err)
	}
	if err := checkContext(ctx, machine, &result); err != nil {
		return result
	}

	result.Baseline = runGates(ctx, ports, assessment.Gates, baselineWorkspace, nil, "")
	if !baselineSucceeded(assessment.Gates, result.Baseline) {
		if err := transitionTo(machine, ports, domain.StateBaselineFailed); err != nil {
			return fail(err)
		}
		result.State = machine.State()
		return result
	}

	if err := transitionTo(machine, ports, domain.StateRunning); err != nil {
		return fail(err)
	}
	baselineByGate := gateRunIndex(result.Baseline)
	for _, scenario := range assessment.Scenarios {
		if err := checkContext(ctx, machine, &result); err != nil {
			return result
		}

		ports.Progress.Emit(ProgressEvent{
			Kind:       ProgressScenarioStarted,
			ScenarioID: scenario.ID,
		})
		run := runScenario(ctx, ports, assessment, scenario, target, files, baselineByGate)
		result.Scenarios = append(result.Scenarios, run)
		ports.Progress.Emit(ProgressEvent{
			Kind:       ProgressScenarioCompleted,
			ScenarioID: scenario.ID,
			Verdict:    run.Verdict,
		})
	}

	if err := transitionTo(machine, ports, domain.StateFinalizing); err != nil {
		return fail(err)
	}
	if err := transitionTo(machine, ports, domain.StateCompleted); err != nil {
		return fail(err)
	}
	result.State = machine.State()
	return result
}

// transitionTo moves the state machine and emits a state-change event.
func transitionTo(machine *StateMachine, ports Ports, next domain.AssessmentState) error {
	if err := machine.TransitionTo(next); err != nil {
		return err
	}
	ports.Progress.Emit(ProgressEvent{Kind: ProgressStateChanged, State: next})
	return nil
}

// runScenario runs one scenario on its own isolated workspace.
func runScenario(
	ctx context.Context,
	ports Ports,
	assessment Assessment,
	scenario catalog.Scenario,
	target language.Target,
	files map[string][]byte,
	baselineByGate map[string]evaluator.GateRun,
) ScenarioRun {
	run := ScenarioRun{Scenario: scenario}

	if _, ok := scenario.ImplementationFor(target.Language); !ok {
		run.Verdict = evaluator.VerdictNotApplicable
		run.Reason = "no implementation for language " + string(target.Language)
		return run
	}

	scenarioWorkspace, err := ports.Workspaces.Create(ctx, files)
	if err != nil {
		run.Verdict = evaluator.VerdictError
		run.Err = fmt.Errorf("engine: create scenario workspace: %w", err)
		return run
	}
	defer releaseWorkspace(ctx, ports, scenarioWorkspace)

	applicability, err := ports.Applicability.Applicable(ctx, scenario, target, scenarioWorkspace)
	if err != nil {
		run.Verdict = evaluator.VerdictError
		run.Err = fmt.Errorf("engine: evaluate applicability: %w", err)
		return run
	}
	if !applicability.Applicable {
		run.Verdict = evaluator.VerdictNotApplicable
		run.Reason = applicability.Reason
		return run
	}

	validation, err := ports.Mutator.Mutate(ctx, scenario, target, scenarioWorkspace)
	if err != nil {
		run.Verdict = evaluator.VerdictError
		run.Err = fmt.Errorf("engine: mutate scenario %q: %w", scenario.ID, err)
		return run
	}
	run.Validation = &validation
	if verdict := evaluator.ValidationVerdict(validation); verdict != evaluator.VerdictUnknown {
		run.Verdict = verdict
		return run
	}

	run.GateRuns = runGates(ctx, ports, assessment.Gates, scenarioWorkspace, baselineByGate, scenario.ID)
	run.Verdict = evaluator.DetermineVerdict(scenario.Evidence, run.GateRuns)
	return run
}

// runGates runs every configured gate against the workspace; a gate's
// result never stops the remaining gates. Baseline runs are correlated by
// gate name when provided. scenarioID is empty for the baseline run.
func runGates(
	ctx context.Context,
	ports Ports,
	gateDefs []gates.Gate,
	workspace *language.Workspace,
	baselineByGate map[string]evaluator.GateRun,
	scenarioID string,
) []evaluator.GateRun {
	runs := make([]evaluator.GateRun, 0, len(gateDefs))
	for _, gate := range gateDefs {
		result, err := ports.Gates.RunGate(ctx, gate, workspace)
		if err != nil {
			result.Err = err
		}
		gateRun := evaluator.GateRun{Gate: gate, Result: result}
		if baseline, ok := baselineByGate[gate.Name]; ok {
			gateRun.Baseline = baseline.Result
		}
		runs = append(runs, gateRun)
		ports.Progress.Emit(ProgressEvent{
			Kind:       ProgressGateCompleted,
			ScenarioID: scenarioID,
			Gate:       gate.Name,
		})
	}
	return runs
}

// gateRunIndex indexes gate runs by gate name.
func gateRunIndex(runs []evaluator.GateRun) map[string]evaluator.GateRun {
	index := make(map[string]evaluator.GateRun, len(runs))
	for _, run := range runs {
		index[run.Gate.Name] = run
	}
	return index
}

// baselineSucceeded reports whether every gate succeeded on the
// baseline: a gate that did not complete or did not match its declared
// success criteria fails the baseline.
func baselineSucceeded(gateDefs []gates.Gate, runs []evaluator.GateRun) bool {
	for _, run := range runs {
		if !run.Gate.IsSuccessful(run.Result) {
			return false
		}
	}
	return true
}

// selectTarget selects the target by identifier, or the single detected
// target.
func selectTarget(targetID string, targets []language.Target) (language.Target, error) {
	if targetID == "" {
		if len(targets) != 1 {
			return language.Target{}, fmt.Errorf(
				"engine: expected exactly one detected target, found %d",
				len(targets),
			)
		}
		return targets[0], nil
	}
	for _, target := range targets {
		if target.ID == targetID {
			return target, nil
		}
	}
	return language.Target{}, fmt.Errorf("engine: target %q not found", targetID)
}

// checkContext maps context cancellation and deadline to the CANCELLED
// and TIMEOUT states. It returns a non-nil error when the assessment is
// over.
func checkContext(ctx context.Context, machine *StateMachine, result *Result) error {
	err := ctx.Err()
	if err == nil {
		return nil
	}
	if errors.Is(err, context.Canceled) {
		_ = machine.TransitionTo(domain.StateCancelled)
	} else {
		_ = machine.TransitionTo(domain.StateTimeout)
	}
	result.State = machine.State()
	result.Err = err
	return err
}

// releaseWorkspace releases a workspace, mapping release errors onto the
// result is deferred to callers; a release failure is reported through
// the result of the outer run.
func releaseWorkspace(ctx context.Context, ports Ports, workspace *language.Workspace) {
	if err := ports.Workspaces.Release(ctx, workspace); err != nil {
		// Cleanup errors do not change the assessment outcome; the real
		// workspace manager logs them (change 03).
		_ = err
	}
}
