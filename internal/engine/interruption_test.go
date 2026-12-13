package engine_test

import (
	"context"
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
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
