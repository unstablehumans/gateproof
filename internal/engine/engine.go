package engine

import (
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"sync"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/mutation"
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

// SourceProvider provides the assessed project's file content.
type SourceProvider interface {
	Open(ctx context.Context) (domain.Session, error)
}

// WorkspaceManager creates and releases isolated workspaces.
type WorkspaceManager interface {
	Allocate(ctx context.Context, snapshot domain.Snapshot) (*language.Workspace, error)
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

// Planner renders one bound plan for an applicable scenario.
type Planner interface {
	Generate(context.Context, catalog.Scenario, mutation.Binding) (*mutation.Plan, error)
}

// Ports bundles the engine collaborators and configuration registries.
type Ports struct {
	Authorize func([]gates.Gate) error
	// ConfigureExecution applies the resolved locale and limits before any tool probe.
	ConfigureExecution func(locale string, timeout time.Duration, outputBytes int64)
	// ScenarioConcurrency is the maximum number of scenarios the engine
	// executes at once. It is a trusted host input; the captured project
	// cannot set it. Values below one run scenarios sequentially, which
	// is also the zero value's behavior.
	ScenarioConcurrency int
	Languages           *language.Registry
	Catalog             *catalog.Catalog
	Adapters            *gates.Registry
	Source              SourceProvider
	Workspaces          WorkspaceManager
	Gates               GateRunner
	Detector            Detector
	Applicability       ApplicabilityEvaluator
	Planner             Planner
	// Progress receives typed progress events. The zero value discards
	// events.
	Progress Publisher
}

// Assessment is the input for one assessment run.
type Assessment struct {
	// Project selects YAML preparation. When set, it supplies Gates and Scenarios.
	Project *Project
	// TargetID and TargetPath are mutually exclusive project selectors.
	TargetID, TargetPath string
	// OnResolved verifies or displays the bound plan before native preparation.
	OnResolved func(Resolution, []gates.Gate, *config.Config, []catalog.Scenario) error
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

// Selected retains the population independently of started scenario runs.
// A nil decision means the check failed or did not finish.
type Selected struct {
	Scenario catalog.Scenario
	Decision *language.Applicability
	Err      error
}

// Result is the outcome of an assessment.
type Result struct {
	Inventory      []Selected
	EffectiveGates []gates.Gate `json:"-"`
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

// progressEmitter serializes delivery of progress events so subscribers
// are never invoked concurrently while scenarios run in parallel.
// Subscribers keep their single-stream, non-blocking contract.
type progressEmitter struct {
	mu       sync.Mutex
	delegate Publisher
}

func (e *progressEmitter) Emit(event ProgressEvent) {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.delegate.Emit(event)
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
	progress := &progressEmitter{delegate: ports.Progress}

	// Publish the terminal transition only after all resource owners have
	// attempted cleanup. No deferred release can change an emitted result.
	var snapshot domain.Snapshot
	finish := func(state domain.AssessmentState, err error) Result {
		cleanup, cancel := execution.CleanupContext(ctx)
		defer cancel()
		if closer, ok := ports.Workspaces.(io.Closer); ok {
			err = errors.Join(err, execution.StartCleanup(closer.Close).Wait(cleanup))
		}
		if snapshot.View != nil {
			err = errors.Join(err, execution.StartCleanup(snapshot.Close).Wait(cleanup))
		}
		cause := contextCause(ctx)
		if cause != nil {
			if stopsAdmission(err) {
				err = errors.Join(cause, err)
			} else {
				err = cause
			}
		}
		switch {
		case errors.Is(cause, context.DeadlineExceeded):
			state = domain.StateTimeout
		case cause != nil:
			state = domain.StateCancelled
		case stopsAdmission(err):
			// A cleanup deadline is independent of the assessment deadline.
			state = domain.StateFailed
		case errors.Is(err, context.DeadlineExceeded):
			state = domain.StateTimeout
		case errors.Is(err, context.Canceled):
			state = domain.StateCancelled
		case err != nil:
			state = domain.StateFailed
		}
		if transitionErr := transitionTo(machine, progress, state); transitionErr != nil {
			err = errors.Join(err, transitionErr)
		}
		result.State = machine.State()
		result.Err = err
		return result
	}
	fail := func(err error) Result { return finish(domain.StateFailed, err) }

	if err := transitionTo(machine, progress, domain.StatePreparing); err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}

	snapshot, settings, err := assessment.capture(ctx, ports, started)
	result.Revision = snapshot.Revision
	result.Settings = settings
	for _, sc := range assessment.Scenarios {
		result.Inventory = append(result.Inventory, Selected{Scenario: sc})
	}
	if err != nil {
		return fail(err)
	}
	if settings != nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithDeadline(ctx, started.Add(settings.Limits.Timeout))
		defer cancel()
		if ports.ConfigureExecution != nil {
			ports.ConfigureExecution(settings.Locale, settings.Limits.Timeout, settings.Limits.OutputBytes)
		}
		if err := ctx.Err(); err != nil {
			return fail(err)
		}
	}
	if err := prepareInputs(ctx, &assessment, ports, snapshot, settings, &result); err != nil {
		return fail(err)
	}
	target := result.Target
	// Gate copies executed for the selected target carry its module path
	// as runtime metadata so package-relative tool locations resolve.
	assessment.Gates = withModuleMetadata(assessment.Gates, target)

	if err := transitionTo(machine, progress, domain.StateBaseline); err != nil {
		return fail(err)
	}
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}

	capture := mutation.NewCapture(snapshot)
	result.Baseline, err = runGates(ctx, ports, progress, assessment.Gates, gateInput{binding: mutation.Binding{Capture: capture}}, nil, "")
	if err != nil {
		return fail(err)
	}
	// Cancellation or deadline during the baseline gates maps to
	// CANCELLED or TIMEOUT, not BASELINE_FAILED: partial baseline results
	// are preserved.
	if ctx.Err() != nil {
		return fail(ctx.Err())
	}
	if !baselineSucceeded(assessment.Gates, result.Baseline) {
		return finish(domain.StateBaselineFailed, nil)
	}

	if err := transitionTo(machine, progress, domain.StateRunning); err != nil {
		return fail(err)
	}
	baselineByGate := gateRunIndex(result.Baseline)
	runs, fatal := scheduleScenarios(ctx, ports, progress, assessment, result.Inventory, target, capture, baselineByGate)
	result.Scenarios = runs
	if fatal != nil {
		return fail(fatal)
	}

	if err := transitionTo(machine, progress, domain.StateFinalizing); err != nil {
		return fail(err)
	}
	return finish(domain.StateCompleted, nil)
}

func prepareInputs(ctx context.Context, assessment *Assessment, ports Ports, snapshot domain.Snapshot, settings *config.Config, result *Result) (err error) {
	w, err := ports.Workspaces.Allocate(ctx, snapshot)
	if err != nil {
		return fmt.Errorf("engine: create preparation workspace: %w", err)
	}

	defer func() { err = errors.Join(err, releaseWorkspace(ctx, ports, w, nil)) }()
	if err := ctx.Err(); err != nil {
		return err
	}
	target, err := assessment.prepare(ctx, ports, w, settings)
	result.Target = target
	result.EffectiveGates = assessment.Gates
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := workspace.Verify(ctx, w, snapshot, nil); err != nil {
		return fmt.Errorf("engine: dependency inputs: %w", err)
	}
	for i := range result.Inventory {
		entry := &result.Inventory[i]
		if _, ok := entry.Scenario.ImplementationFor(target.Language); !ok {
			entry.Decision = &language.Applicability{Reason: "no_implementation"}
			continue
		}
		decision, checkErr := ports.Applicability.Applicable(ctx, entry.Scenario, target, w)
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if checkErr != nil {
			entry.Err = checkErr
			continue
		}
		entry.Decision = &decision
	}
	return workspace.Verify(ctx, w, snapshot, nil)
}

// scheduleScenarios executes the selected scenarios on bounded parallel
// workers. Scenarios are offered in selection order; runs are recorded in
// selection order regardless of completion order. Scenarios that were
// never started produce no run. A scenario cleanup failure halts
// scheduling of new work while in-flight scenarios finish and keep their
// results; cancellation and the assessment deadline stop scheduling and
// interrupt active commands, so each interrupted scenario keeps its own
// CANCELLED or TIMEOUT verdict.
func scheduleScenarios(
	ctx context.Context,
	ports Ports,
	progress *progressEmitter,
	assessment Assessment,
	inventory []Selected,
	target language.Target,
	capture *mutation.Capture,
	baselineByGate map[string]evaluator.GateRun,
) ([]ScenarioRun, error) {
	limit := ports.ScenarioConcurrency
	if limit < 1 {
		limit = 1
	}
	if pool, ok := ports.Workspaces.(interface{ Capacity(domain.Snapshot) int }); ok && len(inventory) > 0 {
		limit = min(limit, pool.Capacity(capture.Snapshot()))
		if limit == 0 {
			return nil, storage.ErrLimit
		}
	}
	if limit > len(inventory) {
		limit = len(inventory)
	}
	if limit == 0 {
		return nil, nil
	}

	runs := make([]ScenarioRun, len(inventory))
	started := make([]bool, len(inventory))
	var mu sync.Mutex
	var fatal error
	// haltCtx dies on assessment interruption or a scenario cleanup
	// failure; in-flight scenarios keep running on the parent context and
	// finish with their own results.
	haltCtx, halt := context.WithCancel(ctx)
	defer halt()

	indices := make(chan int)
	go func() {
		defer close(indices)
		for i := range inventory {
			select {
			case indices <- i:
			case <-haltCtx.Done():
				return
			}
		}
	}()

	var wg sync.WaitGroup
	for range limit {
		wg.Go(func() {
			for i := range indices {
				// A scenario received while scheduling is being halted is
				// never started: no start event, no run.
				if haltCtx.Err() != nil {
					return
				}
				scenario := inventory[i].Scenario
				progress.Emit(ProgressEvent{
					Kind:       ProgressScenarioStarted,
					ScenarioID: scenario.ID,
				})
				run := runScenario(ctx, ports, progress, assessment, inventory[i], target, capture, baselineByGate, halt)
				stopDispatch := stopsAdmission(run.Err)
				if stopDispatch {
					halt()
				}
				// Cancellation or deadline during the scenario's gates
				// interrupts the scenario: its verdict becomes CANCELLED or
				// TIMEOUT and the partial results are preserved.
				if cause := contextCause(ctx); cause != nil {
					run.Verdict = contextVerdict(cause)
				}
				mu.Lock()
				if stopDispatch {
					fatal = errors.Join(fatal, run.Err)
				}
				runs[i] = run
				started[i] = true
				mu.Unlock()
				progress.Emit(ProgressEvent{
					Kind:       ProgressScenarioCompleted,
					ScenarioID: scenario.ID,
					Verdict:    run.Verdict,
				})
			}
		})
	}
	wg.Wait()

	mu.Lock()
	err := fatal
	mu.Unlock()
	if err != nil {
		return recordStarted(runs, started), err
	}
	if ctx.Err() != nil {
		return recordStarted(runs, started), ctx.Err()
	}
	return recordStarted(runs, started), nil
}

// recordStarted returns the runs of started scenarios in selection order.
func recordStarted(runs []ScenarioRun, started []bool) []ScenarioRun {
	recorded := make([]ScenarioRun, 0, len(runs))
	for i, run := range runs {
		if started[i] {
			recorded = append(recorded, run)
		}
	}
	return recorded
}

// transitionTo moves the state machine and emits a state-change event.
func transitionTo(machine *StateMachine, progress *progressEmitter, next domain.AssessmentState) error {
	if err := machine.TransitionTo(next); err != nil {
		return err
	}
	progress.Emit(ProgressEvent{Kind: ProgressStateChanged, State: next})
	return nil
}

// runScenario validates one plan and replays it in each gate workspace.
func runScenario(
	ctx context.Context,
	ports Ports,
	progress *progressEmitter,
	assessment Assessment,
	entry Selected,
	target language.Target,
	capture *mutation.Capture,
	baselineByGate map[string]evaluator.GateRun,
	halt context.CancelFunc,
) (run ScenarioRun) {
	scenario := entry.Scenario
	run.Scenario = scenario

	if entry.Err != nil {
		run.Verdict = evaluator.VerdictError
		run.Err = entry.Err
		return run
	}
	if !entry.Decision.Applicable {
		run.Verdict = evaluator.VerdictNotApplicable
		run.Reason = entry.Decision.Reason
		return run
	}

	if ctx.Err() != nil {
		return run
	}
	binding := mutation.Binding{Capture: capture, Target: target, ScenarioID: scenario.ID, Version: scenario.Version}
	plan, err := ports.Planner.Generate(ctx, scenario, binding)
	if err == nil && plan == nil {
		err = errors.New("missing mutation plan")
	}
	if err != nil {
		run.Verdict = evaluator.VerdictError
		run.Err = fmt.Errorf("engine: generate scenario %q: %w", scenario.ID, err)
		return run
	}
	input := gateInput{binding: binding, plan: plan, halt: halt}
	validation, err := input.validate(ctx, ports, progress)
	if err != nil {
		run.Verdict = evaluator.VerdictError
		run.Err = fmt.Errorf("engine: validate scenario %q: %w", scenario.ID, err)
		return run
	}
	run.Validation = &validation
	if verdict := evaluator.ValidationVerdict(validation); verdict != evaluator.VerdictUnknown {
		run.Verdict = verdict
		return run
	}

	run.GateRuns, run.Err = runGates(ctx, ports, progress, assessment.Gates, input, baselineByGate, scenario.ID)
	spec := scenario.AnchoredEvidence(target.Path)
	for i := range run.GateRuns {
		run.GateRuns[i].Evaluate(spec)
	}
	if run.Err != nil {
		run.Verdict = evaluator.VerdictError
		return run
	}
	if cause := contextCause(ctx); cause != nil {
		run.Verdict = contextVerdict(cause)
		return run
	}
	// Evidence file predicates are target-relative; anchor them at the
	// selected target's root before matching findings.
	run.Verdict = evaluator.Aggregate(run.GateRuns)
	return run
}

// withModuleMetadata returns gate copies carrying the selected target's
// module path as runtime metadata. Gate definitions without a module path
// pass through unchanged: the go-test adapter falls back to scope
// joining.
func withModuleMetadata(gateDefs []gates.Gate, target language.Target) []gates.Gate {
	module := target.Metadata["module"]
	if module == "" {
		return gateDefs
	}
	enriched := slices.Clone(gateDefs)
	for i := range enriched {
		enriched[i].Module = module
		enriched[i].ModuleRoot = target.ProjectRoot()
	}
	return enriched
}

// runGates reconstructs a fresh input for every configured gate.
// Consequently, file changes made by one gate never influence the remaining
// gates, while every gate sees the run's own state (the unmodified
// baseline or the applied mutation). Only assessment interruption or failed
// cleanup stops scheduling. Baseline runs are correlated by gate name when
// provided; scenarioID is empty for the baseline run.
func runGates(
	ctx context.Context,
	ports Ports,
	progress *progressEmitter,
	gateDefs []gates.Gate,
	input gateInput,
	baselineByGate map[string]evaluator.GateRun,
	scenarioID string,
) ([]evaluator.GateRun, error) {
	runs := make([]evaluator.GateRun, 0, len(gateDefs))
	for _, gate := range gateDefs {
		if ctx.Err() != nil {
			break
		}
		var releaseErr error
		result := gates.Result{Gate: gate.Name}
		gateWorkspace, inputErr := input.create(ctx, ports)
		if ctx.Err() != nil {
			if gateWorkspace != nil {
				return runs, releaseWorkspace(ctx, ports, gateWorkspace, input.halt)
			}
			if stopsAdmission(inputErr) {
				return runs, inputErr
			}
			break
		}
		if inputErr != nil {
			input.haltOnFailure(inputErr)
			result.Err = fmt.Errorf("engine: prepare workspace for gate %q: %w", gate.Name, inputErr)
		} else {
			invocation := gate
			invocation.Observe = func(active bool) {
				kind := ProgressGateEnded
				if active {
					kind = ProgressGateStarted
				}
				progress.Emit(ProgressEvent{Kind: kind, ScenarioID: scenarioID, Gate: gate.Name})
			}
			gateResult, runErr := ports.Gates.RunGate(ctx, invocation, gateWorkspace)
			result = gateResult
			result.Gate = gate.Name
			if runErr != nil {
				result.Err = errors.Join(result.Err, runErr)
			}
			input.haltOnFailure(result.Err)
			// Workspace cleanup has its own deadline. Keep it out of the
			// command outcome used for evaluation and gate reporting.
			releaseErr = releaseWorkspace(ctx, ports, gateWorkspace, input.halt)
		}

		gateRun := evaluator.GateRun{Gate: gate, Result: result}
		if baseline, ok := baselineByGate[gate.Name]; ok {
			gateRun.Baseline = baseline.Result
		}
		runs = append(runs, gateRun)
		progress.Emit(ProgressEvent{
			Kind: ProgressGateCompleted,
			Outcome: &GateOutcome{
				Executable:   gate.Executable,
				Version:      result.Version,
				Successful:   gate.IsSuccessful(result),
				Blocking:     gate.IsBlocking(result),
				ExitCode:     result.ExitCode,
				Findings:     len(result.Findings),
				Duration:     result.Duration,
				TimedOut:     result.TimedOut || errors.Is(result.Err, context.DeadlineExceeded),
				Termination:  result.TerminationReason,
				Failed:       result.Err != nil,
				LaunchFailed: errors.Is(result.Err, execution.ErrStart) || errors.Is(result.Err, execution.ErrDenied),
			},
			ScenarioID: scenarioID,
			Gate:       gate.Name,
		})
		if releaseErr != nil || stopsAdmission(result.Err) {
			return runs, errors.Join(result.Err, releaseErr)
		}
	}
	return runs, nil
}

// gateInput reconstructs baseline or validated scenario inputs without
// retaining a previous directory. A nil plan denotes the baseline.
type gateInput struct {
	binding mutation.Binding
	plan    *mutation.Plan
	halt    context.CancelFunc // stops admission only, nil during baseline
}

func stopsAdmission(err error) bool {
	return errors.Is(err, execution.ErrCleanup) || errors.Is(err, storage.ErrLimit)
}

func (in gateInput) haltOnFailure(err error) {
	if in.halt != nil && stopsAdmission(err) {
		in.halt()
	}
}

func (in gateInput) create(ctx context.Context, ports Ports) (*language.Workspace, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if in.plan != nil {
		ctx = in.plan.AllocationContext(ctx)
	}
	w, err := ports.Workspaces.Allocate(ctx, in.binding.Capture.Snapshot())
	if err != nil {
		return nil, err
	}
	if in.plan != nil {
		err = storage.From(ctx).Fail(in.plan.Apply(ctx, w, in.binding))
	}
	if err != nil {
		return nil, errors.Join(err, releaseWorkspace(ctx, ports, w, in.halt))
	}
	return w, nil
}

func (in gateInput) validate(ctx context.Context, ports Ports, progress *progressEmitter) (result language.ValidationResult, err error) {
	w, err := in.create(ctx, ports)
	if err != nil {
		return result, err
	}
	progress.Emit(ProgressEvent{Kind: ProgressMutationApplied, ScenarioID: in.binding.ScenarioID})
	defer func() { err = errors.Join(err, releaseWorkspace(ctx, ports, w, in.halt)) }()
	if err := ctx.Err(); err != nil {
		return result, err
	}
	result, err = in.plan.Validate(ctx, w)
	in.haltOnFailure(err)
	return result, err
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

// Cleanup receives an independent deadline even after interruption.
func releaseWorkspace(ctx context.Context, ports Ports, w *language.Workspace, halt context.CancelFunc) error {
	cleanup, cancel := execution.CleanupContext(ctx)
	defer cancel()
	err := execution.StartCleanup(func() error { return ports.Workspaces.Release(cleanup, w) }).Wait(cleanup)
	// Close admission before another worker can finish publishing progress
	// and take more work. In-flight scenarios retain the assessment context.
	if err != nil && halt != nil {
		halt()
	}
	return err
}
