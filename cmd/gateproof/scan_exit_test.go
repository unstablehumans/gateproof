package main

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/report"
)

func scanFixture(state domain.AssessmentState, err error, blocked, missed, notApplicable, incomplete int) (engine.Result, report.Report) {
	result := engine.Result{State: state, Err: err, Revision: "rev"}
	scenarios := []engine.ScenarioRun{}
	add := func(verdict evaluator.Verdict) {
		scenarios = append(scenarios, engine.ScenarioRun{
			Scenario: catalog.Scenario{ID: fmt.Sprintf("SCENARIO-%03d", len(scenarios)+1)},
			Verdict:  verdict,
		})
	}
	for range blocked {
		add(evaluator.VerdictBlocked)
	}
	for range missed {
		add(evaluator.VerdictMissed)
	}
	for range notApplicable {
		add(evaluator.VerdictNotApplicable)
	}
	for range incomplete {
		add(evaluator.VerdictError)
	}
	result.Scenarios = scenarios
	return result, report.Build(result, "id", time.Second)
}

func TestScanExitCodes(t *testing.T) {
	diagnostic := &config.Diagnostic{Field: ".gateproof.yaml", Reason: "file"}

	tests := []struct {
		name          string
		state         domain.AssessmentState
		err           error
		blocked       int
		missed        int
		notApplicable int
		incomplete    int
		threshold     *float64
		want          int
	}{
		{name: "completed without misses", state: domain.StateCompleted, want: 0},
		{name: "completed with misses and no threshold", state: domain.StateCompleted,
			blocked: 1, missed: 2, want: 0},
		{name: "invalid configuration", state: domain.StateFailed, err: diagnostic, want: 2},
		{name: "baseline failed", state: domain.StateBaselineFailed, want: 3},
		{name: "execution failure", state: domain.StateFailed, want: 4},
		{name: "timeout", state: domain.StateTimeout, want: 4},
		{name: "cancelled", state: domain.StateCancelled, want: 130},
		{name: "no credible results", state: domain.StateCompleted, notApplicable: 2, incomplete: 2, want: 4},
		{name: "no credible results beats the threshold", state: domain.StateCompleted, notApplicable: 2,
			incomplete: 2, threshold: pointerTo(0.8), want: 4},
		{name: "threshold not reached", state: domain.StateCompleted, blocked: 1, missed: 1,
			threshold: pointerTo(0.8), want: 1},
		{name: "threshold reached", state: domain.StateCompleted, blocked: 2, missed: 0,
			threshold: pointerTo(0.8), want: 0},
		{name: "cancellation beats the threshold", state: domain.StateCancelled,
			blocked: 5, threshold: pointerTo(0.5), want: 130},
		{name: "baseline failure beats the threshold", state: domain.StateBaselineFailed,
			blocked: 5, threshold: pointerTo(0.5), want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, built := scanFixture(tt.state, tt.err, tt.blocked, tt.missed, tt.notApplicable, tt.incomplete)
			if tt.threshold != nil {
				built.SetThreshold(strconv.FormatFloat(*tt.threshold*100, 'f', -1, 64))
			}
			if got := scanExitCode(result, built); got != tt.want {
				t.Errorf("scanExitCode = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestThresholdConfirmation(t *testing.T) {
	tests := []struct {
		name       string
		blocked    int
		missed     int
		incomplete int
		flip       evaluator.Verdict // the last scenario's verdict, after building it as ERROR
		min        float64
		want       bool
	}{
		{name: "rate above the minimum", blocked: 4, missed: 1, min: 0.8, want: true},
		{name: "rate at the minimum", blocked: 4, missed: 1, min: 0.7999, want: true},
		{name: "rate below the minimum", blocked: 3, missed: 2, min: 0.8},
		{name: "error blocks confirmation", blocked: 5, incomplete: 1, min: 0.5},
		{name: "timeout blocks confirmation", blocked: 5, incomplete: 1, flip: evaluator.VerdictTimeout, min: 0.5},
		{name: "invalid blocks confirmation", blocked: 5, incomplete: 1, flip: evaluator.VerdictInvalid, min: 0.5},
		{name: "inconclusive blocks confirmation", blocked: 5, incomplete: 1, flip: evaluator.VerdictInconclusive, min: 0.5},
		{name: "nothing evaluated", incomplete: 1, min: 0.0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result, built := scanFixture(domain.StateCompleted, nil, tt.blocked, tt.missed, 0, tt.incomplete)
			if tt.flip != evaluator.VerdictUnknown {
				result.Scenarios[len(result.Scenarios)-1].Verdict = tt.flip
				built = report.Build(result, "id", time.Second)
			}
			built.SetThreshold(strconv.FormatFloat(tt.min*100, 'f', -1, 64))
			if got := built.Threshold.Confirmed; got != tt.want {
				t.Errorf("thresholdConfirmed = %v, want %v", got, tt.want)
			}
		})
	}
}

func pointerTo(value float64) *float64 { return &value }

func TestNoEvaluationsExitPrecedence(t *testing.T) {
	for _, tc := range []struct {
		decision      *language.Applicability
		verdict       evaluator.Verdict
		without, with int
	}{
		{nil, evaluator.VerdictError, 4, 4},
		{&language.Applicability{Applicable: false}, evaluator.VerdictNotApplicable, 0, 1},
	} {
		result := engine.Result{State: domain.StateCompleted, Inventory: []engine.Selected{{Decision: tc.decision}}, Scenarios: []engine.ScenarioRun{{Verdict: tc.verdict}}}
		built := report.Build(result, "id", time.Second)
		if got := scanExitCode(result, built); got != tc.without {
			t.Errorf("%v without threshold: %d", tc.verdict, got)
		}
		built.SetThreshold("0")
		if got := scanExitCode(result, built); got != tc.with || built.Threshold.Reason != "no_results" {
			t.Errorf("%v with threshold: %d %v", tc.verdict, got, built.Threshold)
		}
	}
}

func TestScannerThreshold(t *testing.T) {
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	s, err := c.ByID("CRYPTO-002")
	if err != nil {
		t.Fatal(err)
	}
	gate := gates.Gate{Name: "lint", Success: gates.Criteria{ExitCodes: []int{0}}, Blocking: gates.Criteria{ExitCodes: []int{1}}}
	for _, tc := range []struct {
		adapter gates.Adapter
		output  string
		exit    int
		want    evaluator.Verdict
	}{
		{gates.TextAdapter{}, s.Evidence.Files[0] + ":4:1: cannot load rule G502: configuration error (config)", 1, evaluator.VerdictMissed},
		{gates.TextAdapter{}, s.Evidence.Files[0] + ":4:1: G502: Blocklisted import crypto/des (gosec)", 0, evaluator.VerdictDetected},
		{gates.GolangCILintAdapter{}, fmt.Sprintf(`{"Issues":[{"FromLinter":"gosec","Text":"G502: Blocklisted import crypto/des: weak cryptographic primitive","Pos":{"Filename":%q,"Line":4,"Column":1}}]}`, s.Evidence.Files[0]), 1, evaluator.VerdictBlocked},
	} {
		findings, err := tc.adapter.Parse(gate, tc.output, "")
		if err != nil || len(findings) != 1 {
			t.Fatal(findings, err)
		}
		run := evaluator.GateRun{Gate: gate, Result: gates.Result{Gate: gate.Name, ExitCode: tc.exit, Findings: findings}}
		run.Evaluate(s.Evidence)
		if run.Verdict != tc.want {
			t.Errorf("%s: got %v, want %v", tc.output, run.Verdict, tc.want)
		}
		result := engine.Result{State: domain.StateCompleted, Scenarios: []engine.ScenarioRun{{Scenario: s, Verdict: run.Verdict}}}
		built := report.Build(result, "id", time.Second)
		built.SetThreshold("100")
		blocked := tc.want == evaluator.VerdictBlocked
		wantRate, wantExit := 0.0, 1
		if blocked {
			wantRate, wantExit = 1, 0
		}
		if built.Metrics.Prevention != (evaluator.Rate{IsAvailable: true, Value: wantRate}) ||
			built.Threshold.Confirmed != blocked || scanExitCode(result, built) != wantExit {
			t.Errorf("%v: %v %+v", tc.want, built.Metrics.Prevention, built.Threshold)
		}
	}
}
