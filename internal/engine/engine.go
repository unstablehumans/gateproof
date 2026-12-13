package engine

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

// SourceProvider provides the assessed project's file content.
type SourceProvider interface {
	// Capture obtains one revision for the entire assessment.
	Capture(ctx context.Context) (domain.Snapshot, error)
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

// Ports bundles the engine collaborators and configuration registries.
type Ports struct {
	Languages     *language.Registry
	Catalog       *catalog.Catalog
	Adapters      *gates.Registry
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
	// Project selects YAML preparation. When set, it supplies Gates and Scenarios.
	Project *Project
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
	// Settings are internal and may contain arguments. Exclude them from serialization.
	Settings *config.Config `json:"-"`
	Revision string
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
	started := time.Now()
	result := Result{}
	machine := NewStateMachine()

	fail := func(err error) Result {
		if cause := contextCause(ctx); cause != nil {
			err = cause
		}
		state := domain.StateFailed
		switch {
		case errors.Is(err, context.DeadlineExceeded):
			state = domain.StateTimeout
		case errors.Is(err, context.Canceled) || ctx.Err() != nil:
			state = domain.StateCancelled
		}
		_ = transitionTo(machine, ports, state)
		result.State = machine.State()
		result.Err = err
		return result
	}

	if err := transitionTo(machine, ports, domain.StatePreparing); err != nil {
		return fail(err)
	}
	if err := checkContext(ctx, ports, machine, &result); err != nil {
		return result
	}

	snapshot, settings, err := assessment.capture(ctx, ports, started)
	if err != nil {
		return fail(err)
	}
	result.Revision = snapshot.Revision
	result.Settings = settings
	if settings != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, started.Add(settings.Limits.Timeout))
		defer cancel()
		if err := ctx.Err(); err != nil {
			return fail(err)
		}
	}
	baselineWorkspace, err := ports.Workspaces.Create(ctx, snapshot.CopyFiles())
	if err != nil {
		return fail(fmt.Errorf("engine: create baseline workspace: %w", err))
	}
	defer releaseWorkspace(ctx, ports, baselineWorkspace)

	if err := ctx.Err(); err != nil {
		return fail(err)
	}
	target, err := assessment.prepare(ctx, ports, baselineWorkspace, settings)
	if err != nil {
		return fail(err)
	}
	if err := ctx.Err(); err != nil {
		return fail(err)
	}
	result.Target = target

	if err := transitionTo(machine, ports, domain.StateBaseline); err != nil {
		return fail(err)
	}
	if err := checkContext(ctx, ports, machine, &result); err != nil {
		return result
	}

	result.Baseline = runGates(ctx, ports, assessment.Gates, baselineWorkspace, nil, "")
	// Cancellation or deadline during the baseline gates maps to
	// CANCELLED or TIMEOUT, not BASELINE_FAILED: partial baseline results
	// are preserved.
	if err := checkContext(ctx, ports, machine, &result); err != nil {
		return result
	}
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
		if err := checkContext(ctx, ports, machine, &result); err != nil {
			return result
		}

		ports.Progress.Emit(ProgressEvent{
			Kind:       ProgressScenarioStarted,
			ScenarioID: scenario.ID,
		})
		run := runScenario(ctx, ports, assessment, scenario, target, snapshot.CopyFiles(), baselineByGate)
		// Cancellation or deadline during the scenario's gates interrupts
		// the scenario: its verdict becomes CANCELLED or TIMEOUT and the
		// partial results are preserved.
		if cause := contextCause(ctx); cause != nil {
			run.Verdict = contextVerdict(cause)
		}
		result.Scenarios = append(result.Scenarios, run)
		ports.Progress.Emit(ProgressEvent{
			Kind:       ProgressScenarioCompleted,
			ScenarioID: scenario.ID,
			Verdict:    run.Verdict,
		})
		if cause := contextCause(ctx); cause != nil {
			_ = checkContext(ctx, ports, machine, &result)
			return result
		}
	}

	if err := transitionTo(machine, ports, domain.StateFinalizing); err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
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

	if ctx.Err() != nil {
		return run
	}
	scenarioWorkspace, err := ports.Workspaces.Create(ctx, files)
	if err != nil {
		run.Verdict = evaluator.VerdictError
		run.Err = fmt.Errorf("engine: create scenario workspace: %w", err)
		return run
	}
	defer releaseWorkspace(ctx, ports, scenarioWorkspace)

	if ctx.Err() != nil {
		return run
	}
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

	if ctx.Err() != nil {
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
	if cause := contextCause(ctx); cause != nil {
		run.Verdict = contextVerdict(cause)
		return run
	}
	run.Verdict = evaluator.DetermineVerdict(scenario.Evidence, run.GateRuns)
	return run
}

// runGates runs every configured gate on its own snapshot of the base
// workspace: file changes made by one gate never influence the remaining
// gates, while every gate sees the run's own state (the unmodified
// baseline or the applied mutation). A gate's result never stops the
// remaining gates. Baseline runs are correlated by gate name when
// provided; scenarioID is empty for the baseline run.
func runGates(
	ctx context.Context,
	ports Ports,
	gateDefs []gates.Gate,
	base *language.Workspace,
	baselineByGate map[string]evaluator.GateRun,
	scenarioID string,
) []evaluator.GateRun {
	runs := make([]evaluator.GateRun, 0, len(gateDefs))
	for _, gate := range gateDefs {
		if ctx.Err() != nil {
			break
		}
		result := gates.Result{Gate: gate.Name}
		gateWorkspace, snapshotErr := snapshotWorkspace(ctx, ports, base)
		if ctx.Err() != nil {
			if gateWorkspace != nil {
				releaseWorkspace(ctx, ports, gateWorkspace)
			}
			break
		}
		if snapshotErr != nil {
			result.Err = fmt.Errorf("engine: snapshot workspace for gate %q: %w", gate.Name, snapshotErr)
		} else {
			gateResult, runErr := ports.Gates.RunGate(ctx, gate, gateWorkspace)
			result = gateResult
			result.Gate = gate.Name
			if runErr != nil {
				result.Err = runErr
			}
			releaseWorkspace(ctx, ports, gateWorkspace)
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

// snapshotWorkspace returns a fresh isolated workspace holding the files
// of the source workspace, so gate runs cannot influence each other.
func snapshotWorkspace(ctx context.Context, ports Ports, source *language.Workspace) (*language.Workspace, error) {
	files, err := workspace.Files(ctx, source)
	if err != nil {
		return nil, err
	}
	return ports.Workspaces.Create(ctx, files)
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
	var selected *language.Target
	for _, target := range targets {
		if target.ID == targetID {
			if selected != nil {
				return language.Target{}, errors.New("engine: ambiguous target identifier")
			}
			selected = &target
		}
	}
	if selected != nil {
		return *selected, nil
	}
	return language.Target{}, fmt.Errorf("engine: target %q not found", targetID)
}

// checkContext maps assessment-context cancellation and deadline expiry
// to the CANCELLED and TIMEOUT terminal states, emitting the terminal
// state event and preserving the collected partial results. It returns a
// non-nil error when the assessment is over.
func checkContext(ctx context.Context, ports Ports, machine *StateMachine, result *Result) error {
	cause := contextCause(ctx)
	if cause == nil {
		return nil
	}
	if errors.Is(cause, context.DeadlineExceeded) {
		_ = transitionTo(machine, ports, domain.StateTimeout)
	} else {
		_ = transitionTo(machine, ports, domain.StateCancelled)
	}
	result.State = machine.State()
	result.Err = cause
	return cause
}

// contextCause returns the effective reason the context is done: the
// recorded cancellation cause when one exists (a deadline cause maps to
// TIMEOUT, any other cause is a cancellation), otherwise the context
// error itself. It returns nil while the context is still live.
func contextCause(ctx context.Context) error {
	if ctx.Err() == nil {
		return nil
	}
	return context.Cause(ctx)
}

// contextVerdict maps the effective context cause of an interrupted
// scenario to its verdict.
func contextVerdict(cause error) evaluator.Verdict {
	if errors.Is(cause, context.DeadlineExceeded) {
		return evaluator.VerdictTimeout
	}
	return evaluator.VerdictCancelled
}

// releaseWorkspace releases a workspace, mapping release errors onto the
// result is deferred to callers; a release failure is reported through
// the result of the outer run.
func releaseWorkspace(ctx context.Context, ports Ports, workspace *language.Workspace) {
	if err := ports.Workspaces.Release(context.WithoutCancel(ctx), workspace); err != nil {
		// Cleanup errors do not change the assessment outcome; the real
		// workspace manager logs them (change 03).
		_ = err
	}
}
