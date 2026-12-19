package engine_test

import (
	"context"
	"errors"
	"io/fs"
	"path"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

// progressLog is a thread-safe progress subscriber recording events for
// parallel runs. When completions is set, it receives the scenario ID of
// every completion event on a buffered channel so tests can sequence
// releases without blocking the engine.
type progressLog struct {
	mu          sync.Mutex
	events      []engine.ProgressEvent
	completions chan string
}

func (l *progressLog) OnProgress(event engine.ProgressEvent) {
	l.mu.Lock()
	l.events = append(l.events, event)
	l.mu.Unlock()
	if l.completions != nil && event.Kind == engine.ProgressScenarioCompleted {
		l.completions <- event.ScenarioID
	}
}

// waitCompletion blocks until the given scenario's completion event.
func (l *progressLog) waitCompletion(t *testing.T, want string) {
	t.Helper()
	deadline := time.After(time.Minute)
	for {
		select {
		case id := <-l.completions:
			if id == want {
				return
			}
		case <-deadline:
			t.Fatalf("timed out waiting for %s to complete", want)
		}
	}
}

func (l *progressLog) snapshot() []engine.ProgressEvent {
	l.mu.Lock()
	defer l.mu.Unlock()
	return append([]engine.ProgressEvent(nil), l.events...)
}

// scenarioInFlight returns the maximum number of scenarios that were
// between a start and a completion event at the same time.
func (l *progressLog) scenarioInFlight() int {
	active, max := 0, 0
	for _, event := range l.snapshot() {
		switch event.Kind {
		case engine.ProgressScenarioStarted:
			active++
			if active > max {
				max = active
			}
		case engine.ProgressScenarioCompleted:
			active--
		}
	}
	return max
}

// completedOrder returns scenario IDs in completion order.
func (l *progressLog) completedOrder() []string {
	var order []string
	for _, event := range l.snapshot() {
		if event.Kind == engine.ProgressScenarioCompleted {
			order = append(order, event.ScenarioID)
		}
	}
	return order
}

// blockedArrival identifies one scenario gate call waiting for release.
type blockedArrival struct {
	scenario string
	release  chan struct{}
}

// blockingRunner runs the configured number of baseline gates immediately
// and blocks every scenario gate call until the test releases it, tracking
// how many scenario gates run at once.
type blockingRunner struct {
	t        *testing.T
	baseline int
	arrivals chan blockedArrival
	mu       sync.Mutex
	calls    int
	active   int
	max      int
}

func (r *blockingRunner) RunGate(
	_ context.Context,
	gate gates.Gate,
	w *language.Workspace,
) (gates.Result, error) {
	gate.Observe(true)
	defer gate.Observe(false)
	r.mu.Lock()
	r.calls++
	call := r.calls
	r.mu.Unlock()
	if call <= r.baseline {
		return gates.NewResult(gate.Name, 0, "", "", time.Second, nil), nil
	}
	id := r.mutatedScenario(w)
	release := make(chan struct{})
	r.mu.Lock()
	r.active++
	if r.active > r.max {
		r.max = r.active
	}
	r.mu.Unlock()
	r.arrivals <- blockedArrival{scenario: id, release: release}
	<-release
	r.mu.Lock()
	r.active--
	r.mu.Unlock()
	return gates.NewResult(gate.Name, 0, "", "", time.Second, nil), nil
}

func (r *blockingRunner) maxInFlight() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.max
}

// mutatedScenario identifies the scenario from its own mutation file and
// asserts the gate workspace saw exactly that one mutation.
func (r *blockingRunner) mutatedScenario(w *language.Workspace) string {
	files, err := workspace.Files(context.Background(), w)
	if err != nil {
		r.t.Errorf("read gate workspace: %v", err)
		return ""
	}
	id := ""
	count := 0
	for name := range files {
		dir, base := path.Split(name)
		if dir == "project/mutations/" {
			count++
			id = strings.TrimSuffix(base, ".tl")
		}
	}
	if count != 1 {
		r.t.Errorf("gate workspace holds %d mutation files, want 1", count)
	}
	return id
}

// parallelScenarios returns an assessment with one gate and five
// applicable scenarios.
func parallelScenarios() engine.Assessment {
	return scenariosOf("S-1", "S-2", "S-3", "S-4", "S-5")
}

// scenariosOf returns an assessment with one gate and the given scenarios.
func scenariosOf(ids ...string) engine.Assessment {
	scenarios := make([]catalog.Scenario, len(ids))
	for i, id := range ids {
		scenarios[i] = testScenario(id)
	}
	return engine.Assessment{Gates: []gates.Gate{testGate("one")}, Scenarios: scenarios}
}

// startedIDs returns the scenario IDs that received a start event, in no
// particular order.
func (l *progressLog) startedIDs() []string {
	var ids []string
	for _, event := range l.snapshot() {
		if event.Kind == engine.ProgressScenarioStarted {
			ids = append(ids, event.ScenarioID)
		}
	}
	return ids
}

// waitForResultReleasing returns the assessment result, releasing and
// reporting any scenario scheduled while scheduling should have halted, so
// a scheduling violation surfaces as an assertion instead of a hang.
func waitForResultReleasing(t *testing.T, done <-chan engine.Result, runner *blockingRunner) engine.Result {
	t.Helper()
	for {
		select {
		case result := <-done:
			return result
		case arrival := <-runner.arrivals:
			t.Errorf("scenario %q was scheduled after scheduling should have halted", arrival.scenario)
			close(arrival.release)
		}
	}
}

// TestRunInterruptionWithSeveralScenariosInFlight asserts that an
// interruption while several scenarios run in flight gives every in-flight
// scenario its own CANCELLED or TIMEOUT verdict with partial results, and
// leaves no run or completion event for unstarted scenarios.
func TestRunInterruptionWithSeveralScenariosInFlight(t *testing.T) {
	for _, tc := range []struct {
		name        string
		cause       error
		wantState   domain.AssessmentState
		wantVerdict evaluator.Verdict
	}{
		{"cancellation", context.Canceled, domain.StateCancelled, evaluator.VerdictCancelled},
		{"deadline", context.DeadlineExceeded, domain.StateTimeout, evaluator.VerdictTimeout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				ports, _, _, _, _ := testPorts(t)
				runner := &blockingRunner{t: t, baseline: 1, arrivals: make(chan blockedArrival)}
				ports.Gates = runner
				ports.ScenarioConcurrency = 3
				events := &progressLog{}
				ports.Progress = engine.NewPublisher(events)
				ctx, cancel := context.WithCancelCause(context.Background())
				defer cancel(nil)

				done := make(chan engine.Result, 1)
				go func() { done <- engine.Run(ctx, parallelScenarios(), ports) }()

				inFlight := map[string]chan struct{}{}
				for range 3 {
					arrival := <-runner.arrivals
					inFlight[arrival.scenario] = arrival.release
				}
				for _, id := range []string{"s-1", "s-2", "s-3"} {
					if inFlight[id] == nil {
						t.Fatalf("in-flight scenarios = %v, want s-1, s-2 and s-3", inFlight)
					}
				}

				cancel(tc.cause)
				for _, id := range []string{"s-1", "s-2", "s-3"} {
					close(inFlight[id])
				}

				result := waitForResultReleasing(t, done, runner)
				if result.State != tc.wantState {
					t.Fatalf("state = %v, want %v (err: %v)", result.State, tc.wantState, result.Err)
				}
				if !errors.Is(result.Err, tc.cause) {
					t.Errorf("assessment error = %v, want %v", result.Err, tc.cause)
				}
				ids := []string{"S-1", "S-2", "S-3"}
				if len(result.Scenarios) != len(ids) {
					t.Fatalf("recorded runs = %d, want %d", len(result.Scenarios), len(ids))
				}
				for i, run := range result.Scenarios {
					var order []engine.ProgressKind
					for _, e := range events.snapshot() {
						if e.ScenarioID == ids[i] {
							order = append(order, e.Kind)
						}
					}
					if !slices.Equal(order, []engine.ProgressKind{engine.ProgressScenarioStarted, engine.ProgressMutationApplied, engine.ProgressGateStarted, engine.ProgressGateEnded, engine.ProgressGateCompleted, engine.ProgressScenarioCompleted}) {
						t.Errorf("%s: %v", ids[i], order)
					}
					if run.Scenario.ID != ids[i] {
						t.Errorf("run %d = %s, want %s (runs must follow selection order)", i, run.Scenario.ID, ids[i])
					}
					if run.Verdict != tc.wantVerdict {
						t.Errorf("run %s verdict = %v, want %v", run.Scenario.ID, run.Verdict, tc.wantVerdict)
					}
					if len(run.GateRuns) != 1 {
						t.Errorf("run %s gate runs = %d, want 1 (partial results preserved)", run.Scenario.ID, len(run.GateRuns))
					}
				}
				started := events.startedIDs()
				if len(started) != 3 || !containsAll(started, "S-1", "S-2", "S-3") {
					t.Errorf("started scenarios = %v, want exactly S-1, S-2, S-3 (no new scheduling after interruption)", started)
				}
				if order := events.completedOrder(); len(order) != 3 {
					t.Errorf("completion events = %v, want 3", order)
				}
			})
		})
	}
}

func containsAll(haystack []string, needles ...string) bool {
	for _, needle := range needles {
		found := false
		for _, value := range haystack {
			if value == needle {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// scenarioReleaseFailer fails the second release of a workspace holding the
// given scenario's mutation, deterministically targeting that scenario
// regardless of worker completion order.
type scenarioReleaseFailer struct {
	*fakeWorkspaceManager
	scenario string
	releases int
}

func (m *scenarioReleaseFailer) Release(ctx context.Context, w *language.Workspace) error {
	if err := m.fakeWorkspaceManager.Release(ctx, w); err != nil {
		return err
	}
	if !workspaceHasMutation(w, m.scenario) {
		return nil
	}
	m.releases++
	if m.releases != 2 {
		return nil
	}
	return fs.ErrPermission
}

func workspaceHasMutation(w *language.Workspace, scenario string) bool {
	files, err := workspace.Files(context.Background(), w)
	if err != nil {
		return false
	}
	_, ok := files["project/mutations/"+scenario+".tl"]
	return ok
}

// serialDetector parks the S-1 gate event delivery inside the subscriber
// until released, and counts concurrent invocations of itself.
type serialDetector struct {
	inside     atomic.Bool
	violations atomic.Int32
	entered    chan struct{}
	reentered  chan struct{}
	hold       chan struct{}
}

func (d *serialDetector) OnProgress(event engine.ProgressEvent) {
	if !d.inside.CompareAndSwap(false, true) {
		d.violations.Add(1)
		select {
		case d.reentered <- struct{}{}:
		default:
		}
		return
	}
	if event.Kind == engine.ProgressGateCompleted && event.ScenarioID == "S-1" {
		select {
		case d.entered <- struct{}{}:
		default:
		}
		<-d.hold
	}
	d.inside.Store(false)
}

// TestProgressDeliveryIsSerialized asserts that a subscriber is never
// invoked concurrently with itself while several scenarios emit events:
// while one delivery is parked inside the subscriber, another scenario's
// event must wait instead of re-entering it.
func TestProgressDeliveryIsSerialized(t *testing.T) {
	ports, _, _, _, _ := testPorts(t)
	runner := &blockingRunner{t: t, baseline: 1, arrivals: make(chan blockedArrival)}
	ports.Gates = runner
	ports.ScenarioConcurrency = 2
	detector := &serialDetector{
		entered:   make(chan struct{}, 1),
		reentered: make(chan struct{}, 1),
		hold:      make(chan struct{}),
	}
	ports.Progress = engine.NewPublisher(detector)

	done := make(chan engine.Result, 1)
	go func() { done <- engine.Run(context.Background(), scenariosOf("S-1", "S-2"), ports) }()

	inFlight := map[string]chan struct{}{}
	for range 2 {
		arrival := <-runner.arrivals
		inFlight[arrival.scenario] = arrival.release
	}
	for _, id := range []string{"s-1", "s-2"} {
		if inFlight[id] == nil {
			t.Fatalf("in-flight scenarios = %v, want s-1 and s-2", inFlight)
		}
	}

	// The s-1 gate event parks inside the subscriber.
	close(inFlight["s-1"])
	select {
	case <-detector.entered:
	case <-time.After(time.Minute):
		t.Fatal("timed out waiting for the s-1 gate event")
	}
	// The s-2 gate event must wait for that delivery instead of
	// re-entering the subscriber.
	close(inFlight["s-2"])
	select {
	case <-detector.reentered:
		t.Error("s-2's gate event was delivered while s-1's delivery was still in progress")
	case <-time.After(100 * time.Millisecond):
	}
	close(detector.hold)

	select {
	case result := <-done:
		if result.State != domain.StateCompleted {
			t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
		}
		if got := detector.violations.Load(); got != 0 {
			t.Errorf("concurrent subscriber invocations = %d, want 0 (events must be delivered one at a time)", got)
		}
	case <-time.After(time.Minute):
		t.Fatal("timed out waiting for the assessment to finish")
	}
}

// TestRunCleanupFailureHaltsNewScheduling asserts that a scenario cleanup
// failure stops scheduling new scenarios while in-flight scenarios finish
// and retain their results.
func TestRunCleanupFailureHaltsNewScheduling(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ports, _, _, _, m := testPorts(t)
		ports.Workspaces = &scenarioReleaseFailer{fakeWorkspaceManager: m, scenario: "s-1"}
		runner := &blockingRunner{t: t, baseline: 1, arrivals: make(chan blockedArrival)}
		ports.Gates = runner
		ports.ScenarioConcurrency = 2
		events := &progressLog{completions: make(chan string, 16)}
		ports.Progress = engine.NewPublisher(events)

		done := make(chan engine.Result, 1)
		go func() { done <- engine.Run(context.Background(), scenariosOf("S-1", "S-2", "S-3", "S-4"), ports) }()

		inFlight := map[string]chan struct{}{}
		for range 2 {
			arrival := <-runner.arrivals
			inFlight[arrival.scenario] = arrival.release
		}
		for _, id := range []string{"s-1", "s-2"} {
			if inFlight[id] == nil {
				t.Fatalf("in-flight scenarios = %v, want s-1 and s-2", inFlight)
			}
		}

		// s-1's gate workspace release fails: its run ends in ERROR and
		// scheduling halts. Only after that failure is observed does s-2
		// finish, and it must not pick up a new scenario afterwards.
		close(inFlight["s-1"])
		events.waitCompletion(t, "S-1")
		close(inFlight["s-2"])

		result := waitForResultReleasing(t, done, runner)
		if result.State != domain.StateFailed {
			t.Fatalf("state = %v, want FAILED (err: %v)", result.State, result.Err)
		}
		if !errors.Is(result.Err, execution.ErrCleanup) {
			t.Errorf("assessment error = %v, want a cleanup failure", result.Err)
		}
		ids := []string{"S-1", "S-2"}
		if len(result.Scenarios) != len(ids) {
			t.Fatalf("recorded runs = %d, want %d", len(result.Scenarios), len(ids))
		}
		for i, run := range result.Scenarios {
			if run.Scenario.ID != ids[i] {
				t.Errorf("run %d = %s, want %s", i, run.Scenario.ID, ids[i])
			}
		}
		if verdict := result.Scenarios[0].Verdict; verdict != evaluator.VerdictError {
			t.Errorf("s-1 verdict = %v, want ERROR (its cleanup failed)", verdict)
		}
		if verdict := result.Scenarios[1].Verdict; verdict != evaluator.VerdictMissed {
			t.Errorf("s-2 verdict = %v, want MISSED (in-flight scenario retains its result)", verdict)
		}
		started := events.startedIDs()
		if len(started) != 2 || !containsAll(started, "S-1", "S-2") {
			t.Errorf("started scenarios = %v, want exactly S-1 and S-2 (scheduling halted after the cleanup failure)", started)
		}
	})
}

// TestRunBoundedParallelScenarios asserts that with a concurrency limit of
// two at most two scenarios run at once, every scenario still runs in its
// own isolated workspace, and the recorded runs follow selection order
// even though the second scenario completes before the first.
func TestRunBoundedParallelScenarios(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ports, _, _, _, _ := testPorts(t)
		runner := &blockingRunner{t: t, baseline: 1, arrivals: make(chan blockedArrival)}
		ports.Gates = runner
		ports.ScenarioConcurrency = 2
		events := &progressLog{}
		ports.Progress = engine.NewPublisher(events)

		done := make(chan engine.Result, 1)
		go func() { done <- engine.Run(context.Background(), parallelScenarios(), ports) }()

		// Two scenarios are in flight; no third arrival is possible
		// until one of them is released.
		inFlight := map[string]chan struct{}{}
		for range 2 {
			arrival := <-runner.arrivals
			inFlight[arrival.scenario] = arrival.release
		}
		if len(inFlight) != 2 || inFlight["s-1"] == nil || inFlight["s-2"] == nil {
			t.Fatalf("in-flight scenarios = %v, want s-1 and s-2", inFlight)
		}

		// Complete the second scenario before the first so completion
		// order differs from selection order.
		close(inFlight["s-2"])
		arrival := <-runner.arrivals
		close(arrival.release)
		close(inFlight["s-1"])
		for range 2 {
			arrival := <-runner.arrivals
			close(arrival.release)
		}

		result := <-done
		if result.State != domain.StateCompleted {
			t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
		}
		if got := runner.maxInFlight(); got != 2 {
			t.Errorf("max concurrent scenario gate runs = %d, want 2", got)
		}
		if got := events.scenarioInFlight(); got != 2 {
			t.Errorf("max in-flight scenarios from events = %d, want 2", got)
		}
		ids := []string{"S-1", "S-2", "S-3", "S-4", "S-5"}
		if len(result.Scenarios) != len(ids) {
			t.Fatalf("recorded runs = %d, want %d", len(result.Scenarios), len(ids))
		}
		for i, run := range result.Scenarios {
			if run.Scenario.ID != ids[i] {
				t.Errorf("run %d = %s, want %s (runs must follow selection order)", i, run.Scenario.ID, ids[i])
			}
		}
		if order := events.completedOrder(); len(order) != len(ids) || order[0] != "S-2" {
			t.Errorf("completion order = %v, want S-2 first (release order must not dictate run order)", order)
		}
	})
}

// TestRunDefaultScenarioConcurrencyIsSequential asserts that without a
// concurrency limit scenarios execute one at a time, preserving the prior
// behavior.
func TestRunDefaultScenarioConcurrencyIsSequential(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ports, _, _, _, _ := testPorts(t)
		runner := &blockingRunner{t: t, baseline: 1, arrivals: make(chan blockedArrival)}
		ports.Gates = runner
		events := &progressLog{}
		ports.Progress = engine.NewPublisher(events)

		done := make(chan engine.Result, 1)
		go func() { done <- engine.Run(context.Background(), parallelScenarios(), ports) }()

		for range 5 {
			arrival := <-runner.arrivals
			close(arrival.release)
		}

		result := <-done
		if result.State != domain.StateCompleted {
			t.Fatalf("state = %v, want COMPLETED (err: %v)", result.State, result.Err)
		}
		if got := runner.maxInFlight(); got != 1 {
			t.Errorf("max concurrent scenario gate runs = %d, want 1 (default is sequential)", got)
		}
		if got := events.scenarioInFlight(); got != 1 {
			t.Errorf("max in-flight scenarios from events = %d, want 1", got)
		}
	})
}

// Hold S-1's failing release until S-2 owns the serialized progress stream.
// The release context closes when the engine has received the cleanup result.
type delayedRelease struct {
	*fakeWorkspaceManager
	failAt      int
	ready       chan struct{}
	fail        chan struct{}
	cleanupDone <-chan struct{}
}

func (m *delayedRelease) Release(ctx context.Context, w *language.Workspace) error {
	if err := m.fakeWorkspaceManager.Release(ctx, w); err != nil {
		return err
	}
	if workspaceHasMutation(w, "s-2") {
		<-m.ready
	}
	if workspaceHasMutation(w, "s-1") {
		m.failAt--
		if m.failAt == 0 {
			m.cleanupDone = ctx.Done()
			close(m.ready)
			<-m.fail
			return fs.ErrPermission
		}
	}
	return nil
}

func TestCleanupHaltsAdmissionBeforeProgress(t *testing.T) {
	for _, tc := range []struct {
		name   string
		failAt int
	}{{"validation", 1}, {"gate", 2}} {
		t.Run(tc.name, func(t *testing.T) {
			ports, _, _, _, m := testPorts(t)
			release := &delayedRelease{fakeWorkspaceManager: m, failAt: tc.failAt, ready: make(chan struct{}), fail: make(chan struct{})}
			ports.Workspaces = release
			ports.ScenarioConcurrency = 2
			events := &progressLog{}
			ports.Progress = engine.NewPublisher(events, observe(func(e engine.ProgressEvent) {
				if e.Kind == engine.ProgressScenarioCompleted && e.ScenarioID == "S-2" {
					close(release.fail)
					<-release.cleanupDone
				}
			}))
			got := engine.Run(t.Context(), scenariosOf("S-1", "S-2", "S-3"), ports)
			if got.State != domain.StateFailed || !errors.Is(got.Err, execution.ErrCleanup) {
				t.Fatalf("state=%s err=%v", got.State, got.Err)
			}
			if ids := events.startedIDs(); len(ids) != 2 || !containsAll(ids, "S-1", "S-2") {
				t.Fatalf("unexpected admissions: %v", ids)
			}
			if len(got.Scenarios) != 2 || got.Scenarios[0].Verdict != evaluator.VerdictError ||
				len(got.Scenarios[0].GateRuns) != tc.failAt-1 || got.Scenarios[1].Verdict != evaluator.VerdictMissed {
				t.Fatalf("unexpected partial results: %+v", got.Scenarios)
			}
		})
	}
}
