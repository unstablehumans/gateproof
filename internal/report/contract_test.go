package report_test

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/report"
)

func TestPublicProjection(t *testing.T) {
	result := testResult()
	run := &result.Scenarios[0]
	run.Scenario.Evidence.Messages = []string{"G501"}
	run.GateRuns[0].Result.Findings[0].Rule = "private-mark"
	run.GateRuns[0].Result.Findings[0].Message = "G501 private-mark"
	run.Validation.Issues = []language.ValidationIssue{{Message: "private-mark"}}
	result.Target.Metadata["dependency:private-mark"] = "private-mark"
	other := run.GateRuns[0]
	other.Gate.Name = "other"
	other.Result.Err = errors.Join(context.DeadlineExceeded, execution.ErrCleanup)
	run.GateRuns = append(run.GateRuns, other)
	data, err := json.Marshal(report.Build(result, "id", time.Second))
	if err != nil {
		t.Fatal(err)
	}
	s := string(data)
	for _, key := range []string{`"schema_version":2`, `"gate_name":"lint"`, `"verdict":"TIMEOUT"`, `"incomplete":true`, `"high_critical":`, `"categories":[{`, `"rule":"G501"`, `"verdict":"BLOCKED"`} {
		if !strings.Contains(s, key) {
			t.Errorf("missing %s", key)
		}
	}
	if strings.Contains(s, "private-mark") || strings.Contains(s, "/approved/") {
		t.Fatal("private evidence or metadata published")
	}
}

func TestCoverageIncludesUnstarted(t *testing.T) {
	result := testResult()
	result.State = domain.StateCancelled
	for _, id := range []string{"CRYPTO-001", "CRYPTO-002", "CRYPTO-003"} {
		sc := result.Scenarios[0].Scenario
		sc.ID = id
		result.Inventory = append(result.Inventory, engine.Selected{Scenario: sc, Decision: &language.Applicability{Applicable: id != "CRYPTO-003"}})
	}
	r := report.Build(result, "id", time.Second)
	if r.Selection.Scenarios != 3 || r.Metrics.Applicable != 2 || r.Metrics.Coverage.Value != 0.5 || len(r.Scenarios) != 1 {
		t.Errorf("incorrect retained population: %+v", r.Metrics)
	}
	result.Inventory[2].Decision = nil
	r = report.Build(result, "id", time.Second)
	if r.Metrics.Coverage.IsAvailable {
		t.Error("coverage with unknown applicability")
	}
}

func TestInterruptedGateDecisions(t *testing.T) {
	for _, tt := range []struct {
		cause error
		want  evaluator.Verdict
	}{
		{context.DeadlineExceeded, evaluator.VerdictTimeout}, {context.Canceled, evaluator.VerdictCancelled}, {execution.ErrOverflow, evaluator.VerdictError},
	} {
		result := testResult()
		run := &result.Scenarios[0]
		run.GateRuns[0].Result.Err = tt.cause
		run.Verdict = evaluator.VerdictInconclusive
		data, err := json.Marshal(report.Build(result, "id", 0))
		if err != nil || !strings.Contains(string(data), `"verdict":"`+tt.want.String()+`"`) || !strings.Contains(string(data), `"evidence":[]`) {
			t.Errorf("missing %s on interrupted gate", tt.want)
		}
	}
}

func TestSevereEscapes(t *testing.T) {
	result := testResult()
	for i, v := range []evaluator.Verdict{evaluator.VerdictDetected, evaluator.VerdictMissed, evaluator.VerdictInvalid, evaluator.VerdictMissed} {
		run := testResult().Scenarios[0]
		run.Scenario.ID = []string{"TLS-001", "TLS-002", "TLS-003", "QLT-001"}[i]
		run.Scenario.Category = domain.CategoryTLS
		if i == 3 {
			run.Scenario.Category = domain.CategoryQlt
			run.Scenario.Severity = domain.SeverityLow
		}
		run.Verdict = v
		result.Scenarios = append(result.Scenarios, run)
	}
	data, err := json.Marshal(report.Build(result, "id", 0))
	if err != nil || !strings.Contains(string(data), `"scenario_ids":["TLS-001","TLS-002"],"evaluated":3`) {
		t.Fatal("incorrect high and critical population")
	}
}

func TestInterruptionCausesSurviveProjection(t *testing.T) {
	result := testResult()
	result.State = domain.StateCancelled
	result.Err = errors.Join(errors.New("private cancellation"), execution.ErrCleanup)
	result.Baseline[0].Result.Err = context.DeadlineExceeded
	result.Baseline[0].Result.TerminationReason = "execution"
	r := report.Build(result, "id", time.Second)
	if r.Err != "cancelled" || !r.CleanupFailed || !r.Baseline[0].TimedOut || r.Baseline[0].Termination != "timeout" {
		t.Fatalf("lost interruption or cleanup cause: %v %v %v", r.Err, r.CleanupFailed, r.Baseline)
	}
}
