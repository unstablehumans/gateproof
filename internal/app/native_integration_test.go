//go:build integration && (darwin || linux)

package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
)

func TestNativeGateIndependence(t *testing.T) {
	a, o, adapter := fixtureApp(t)
	f := fixtureConfig(t, &o, "write", "slow", "detect")
	f.doc = strings.ReplaceAll(f.doc, "timeout: 10s", "timeout: 3s")
	result := a.RunNative(t.Context(), engine.Assessment{}, f, o, engine.Publisher{})
	assertEmpty(t, o.Parent)
	if result.State != domain.StateCompleted || len(result.Scenarios) != 1 || len(result.Baseline) != 3 {
		t.Fatalf("state=%s err=%v baseline=%v", result.State, result.Err, result.Baseline)
	}
	s := result.Scenarios[0]
	if s.Verdict != evaluator.VerdictBlocked || len(s.GateRuns) != 3 || adapter.calls != 5 {
		t.Fatalf("scenario=%+v parses=%d", s, adapter.calls)
	}
	if s.GateRuns[0].Result.ExitCode != 0 || !s.GateRuns[1].Result.TimedOut || !errors.Is(s.GateRuns[1].Result.Err, execution.ErrTimeout) || len(s.GateRuns[2].Result.Findings) != 1 {
		t.Fatalf("unexpected gate outcomes %v", s.GateRuns)
	}
}

func TestNativeBaselineFailure(t *testing.T) {
	a, o, adapter := fixtureApp(t)
	f := fixtureConfig(t, &o, "fail", "detect")
	result := a.RunNative(t.Context(), engine.Assessment{}, f, o, engine.Publisher{})
	if result.State != domain.StateBaselineFailed || len(result.Scenarios) != 0 || len(result.Baseline) != 2 || adapter.calls != 2 {
		t.Fatalf("state=%s err=%v baseline=%v", result.State, result.Err, result.Baseline)
	}
	assertEmpty(t, o.Parent)
}

func TestNativeInterruptionCleanup(t *testing.T) {
	for _, tc := range []struct {
		name  string
		cause error
		want  domain.AssessmentState
	}{
		{"cancel", context.Canceled, domain.StateCancelled}, {"expire", context.DeadlineExceeded, domain.StateTimeout},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, o, adapter := fixtureApp(t)
			f := fixtureConfig(t, &o, "hold", "detect")
			ctx, cancel := context.WithCancelCause(t.Context())
			defer cancel(nil)
			stopped := make(chan struct{})
			go func() {
				defer close(stopped)
				ticker := time.NewTicker(10 * time.Millisecond)
				defer ticker.Stop()
				for {
					select {
					case <-ctx.Done():
						return
					case <-ticker.C:
						ready, _ := filepath.Glob(filepath.Join(o.Parent, "assessment-*", "workspace-*", "ready"))
						if len(ready) > 0 {
							cancel(tc.cause)
							return
						}
					}
				}
			}()
			result := a.RunNative(ctx, engine.Assessment{}, f, o, engine.Publisher{})
			cancel(nil)
			<-stopped
			if result.State != tc.want || !errors.Is(result.Err, tc.cause) || len(result.Baseline) != 1 || result.Baseline[0].Result.Completed() || adapter.calls != 0 {
				t.Fatalf("state=%s err=%v baseline=%v", result.State, result.Err, result.Baseline)
			}
			assertEmpty(t, o.Parent)
		})
	}
}

func TestNativePreparationFailure(t *testing.T) {
	a, o, adapter := fixtureApp(t)
	f := fixtureConfig(t, &o, "detect")
	o.Policy.Trusted = false
	result := a.RunNative(t.Context(), engine.Assessment{}, f, o, engine.Publisher{})
	if result.State != domain.StateFailed || !errors.Is(result.Err, execution.ErrDenied) || len(result.Baseline) > 0 || adapter.calls != 0 {
		t.Fatalf("state=%s err=%v", result.State, result.Err)
	}
	assertEmpty(t, o.Parent)
}
