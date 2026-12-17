package engine_test

import (
	"context"
	"errors"
	"io/fs"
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
	"github.com/unstablehumans/gateproof/internal/report"
)

type observe func(engine.ProgressEvent)

func (f observe) OnProgress(event engine.ProgressEvent) { f(event) }

func interruptibleAssessment() engine.Assessment {
	return engine.Assessment{Gates: []gates.Gate{testGate("one"), testGate("two"), testGate("three")}, Scenarios: []catalog.Scenario{testScenario("A"), testScenario("B")}}
}

func TestStopSchedulingOnInterruption(t *testing.T) {
	for _, tc := range []struct {
		name  string
		call  int
		cause error
		want  domain.AssessmentState
	}{
		{"baseline", 2, context.Canceled, domain.StateCancelled},
		{"scenario", 4, context.DeadlineExceeded, domain.StateTimeout},
		{"finalizing", 0, context.Canceled, domain.StateCancelled},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _, _, _, m := testPorts(t)
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			r := &cancellingRunner{cancelOnCall: tc.call, cancel: cancel, cause: tc.cause}
			p.Gates = r
			var events int
			p.Progress = engine.NewPublisher(observe(func(e engine.ProgressEvent) {
				if e.Kind == engine.ProgressGateCompleted {
					events++
				}
				if e.State == domain.StateFinalizing {
					cancel(tc.cause)
				}
			}))
			got := engine.Run(ctx, interruptibleAssessment(), p)
			if got.State != tc.want || events != r.calls || tc.call > 0 && events != tc.call || len(m.created) != len(m.released) {
				t.Fatalf("state=%s calls=%d events=%d released=%d/%d", got.State, r.calls, events, len(m.released), len(m.created))
			}
			if tc.name == "baseline" && (len(got.Baseline) != 2 || len(got.Scenarios) != 0) {
				t.Fatal("incorrect baseline results")
			}
			if tc.name == "scenario" && (len(got.Scenarios) != 1 || len(got.Scenarios[0].GateRuns) != 1 || got.Scenarios[0].Verdict != evaluator.VerdictTimeout) {
				t.Fatal("incorrect partial scenario")
			}
		})
	}
}

type failingRelease struct {
	*fakeWorkspaceManager
	failAt     int
	releaseErr error
	closed     bool
	closeErr   error
}

func (m *failingRelease) Release(ctx context.Context, w *language.Workspace) error {
	if err := m.fakeWorkspaceManager.Release(ctx, w); err != nil {
		return err
	}
	if len(m.released) == m.failAt {
		if m.releaseErr != nil {
			return m.releaseErr
		}
		return fs.ErrPermission
	}
	return nil
}
func (m *failingRelease) Close() error { m.closed = true; return m.closeErr }

func TestCleanupPrecedesOnlyTerminalEvent(t *testing.T) {
	for _, tc := range []struct {
		name                string
		failAt              int
		cancel, supervision bool
		state               domain.AssessmentState
		gates               int
	}{
		{"final release", 12, false, false, domain.StateFailed, 3},
		{"preparation release", 1, false, false, domain.StateFailed, 0},
		{"validation release", 5, false, false, domain.StateFailed, 3},
		{"gate release", 2, false, false, domain.StateFailed, 1},
		{"interrupted release", 2, true, false, domain.StateCancelled, 1},
		{"supervision", 0, false, true, domain.StateFailed, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _, runner, _, m := testPorts(t)
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			manager := &failingRelease{fakeWorkspaceManager: m, failAt: tc.failAt}
			p.Workspaces = manager
			if tc.cancel {
				p.Gates = &cancellingRunner{cancelOnCall: 1, cancel: cancel, cause: context.Canceled}
			}
			if tc.supervision {
				runner.baselineResults["one"] = gates.Result{Err: execution.ErrCleanup}
			}
			var terminal []domain.AssessmentState
			p.Progress = engine.NewPublisher(observe(func(e engine.ProgressEvent) {
				switch e.State {
				case domain.StateCompleted, domain.StateCancelled, domain.StateTimeout, domain.StateFailed, domain.StateBaselineFailed:
					if !manager.closed || len(m.released) != len(m.created) {
						t.Error("terminal event before cleanup")
					}
					terminal = append(terminal, e.State)
				}
			}))
			got := engine.Run(ctx, interruptibleAssessment(), p)
			if len(terminal) != 1 || terminal[0] != tc.state || got.State != tc.state || !errors.Is(got.Err, execution.ErrCleanup) || len(got.Baseline) != tc.gates {
				t.Fatalf("events=%v state=%v error=%v gates=%d", terminal, got.State, got.Err, len(got.Baseline))
			}
			if tc.failAt != 0 && !errors.Is(got.Err, fs.ErrPermission) {
				t.Errorf("lost removal cause: %v", got.Err)
			}
			if tc.cancel && !errors.Is(got.Err, context.Canceled) {
				t.Error("lost cancellation")
			}
		})
	}
}

type slowCloser struct {
	*fakeWorkspaceManager
	unblock <-chan struct{}
}

func (s slowCloser) Close() error {
	<-s.unblock
	return nil
}

func TestFinalCleanupBoundsUnresponsiveCloser(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		p, _, _, _, m := testPorts(t)
		unblock := make(chan struct{})
		defer close(unblock)
		p.Workspaces = slowCloser{m, unblock}
		ctx, cancel := context.WithCancel(t.Context())
		cancel()
		started := time.Now()
		result := engine.Run(ctx, interruptibleAssessment(), p)
		if elapsed := time.Since(started); elapsed > execution.CleanupWindow || !errors.Is(result.Err, execution.ErrCleanupTimeout) || result.State != domain.StateCancelled || !errors.Is(result.Err, context.Canceled) {
			t.Fatalf("cleanup took %v, state %v, err %v", elapsed, result.State, result.Err)
		}
	})
}

func TestCloseDeadlineIsCleanupFailure(t *testing.T) {
	p, _, _, _, m := testPorts(t)
	p.Workspaces = &failingRelease{fakeWorkspaceManager: m, closeErr: context.DeadlineExceeded}
	got := engine.Run(t.Context(), interruptibleAssessment(), p)
	if got.State != domain.StateFailed || !errors.Is(got.Err, execution.ErrCleanup) || !errors.Is(got.Err, context.DeadlineExceeded) {
		t.Fatalf("state=%v err=%v", got.State, got.Err)
	}
	r := report.Build(got, "close", 0)
	if !r.CleanupFailed || r.Err != "cleanup" {
		t.Fatalf("cleanup_failed=%v error=%q", r.CleanupFailed, r.Err)
	}
}

func TestGateResultIndependentOfReleaseDeadline(t *testing.T) {
	for _, tc := range []struct {
		name        string
		cause       error
		state       domain.AssessmentState
		verdict     evaluator.Verdict
		termination string
	}{
		{"cancelled", context.Canceled, domain.StateCancelled, evaluator.VerdictCancelled, "cancelled"},
		{"gate timeout", execution.ErrTimeout, domain.StateFailed, evaluator.VerdictTimeout, "timeout"},
		{"completed", nil, domain.StateFailed, evaluator.VerdictMissed, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _, runner, _, m := testPorts(t)
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			p.Workspaces = &failingRelease{fakeWorkspaceManager: m, failAt: 6, releaseErr: context.DeadlineExceeded}
			if tc.cause == context.Canceled {
				p.Gates = &cancellingRunner{cancelOnCall: 4, cancel: cancel, cause: tc.cause}
			} else if tc.cause != nil {
				runner.results["one"] = gates.Result{Err: tc.cause}
			}
			got := engine.Run(ctx, interruptibleAssessment(), p)
			if got.State != tc.state || !errors.Is(got.Err, execution.ErrCleanup) || !errors.Is(got.Err, context.DeadlineExceeded) || tc.cause != nil && !errors.Is(got.Err, tc.cause) {
				t.Fatalf("state=%v err=%v", got.State, got.Err)
			}
			r := report.Build(got, "release", 0)
			row := r.Scenarios[0]
			gate := row.Gates[0]
			if !r.CleanupFailed || gate.Verdict != tc.verdict || gate.TimedOut != (tc.verdict == evaluator.VerdictTimeout) || gate.Termination != tc.termination || gate.Err != tc.termination {
				t.Fatalf("cleanup_failed=%v gate=%+v", r.CleanupFailed, gate)
			}
			if tc.state == domain.StateCancelled && (r.Err != "cancelled" || row.Err != "cancelled") {
				t.Fatalf("assessment error=%q scenario error=%q", r.Err, row.Err)
			}
		})
	}
}
