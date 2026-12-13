package evaluator_test

import (
	"testing"

	"github.com/unstablehumans/gateproof/internal/evaluator"
)

func TestComputeMetricsCountsVerdicts(t *testing.T) {
	verdicts := []evaluator.Verdict{
		evaluator.VerdictBlocked,
		evaluator.VerdictDetected,
		evaluator.VerdictMissed,
		evaluator.VerdictNotApplicable,
		evaluator.VerdictInvalid,
		evaluator.VerdictInconclusive,
		evaluator.VerdictError,
		evaluator.VerdictTimeout,
		evaluator.VerdictCancelled,
	}

	metrics := evaluator.ComputeMetrics(verdicts, 9)

	if metrics.Blocked != 1 || metrics.Detected != 1 || metrics.Missed != 1 {
		t.Errorf("evaluated counts = %d/%d/%d, want 1/1/1",
			metrics.Blocked, metrics.Detected, metrics.Missed)
	}
	if metrics.NotApplicable != 1 || metrics.Invalid != 1 || metrics.Inconclusive != 1 {
		t.Errorf("distinct outcomes = %d/%d/%d, want 1/1/1",
			metrics.NotApplicable, metrics.Invalid, metrics.Inconclusive)
	}
	if metrics.Error != 1 || metrics.Timeout != 1 || metrics.Cancelled != 1 {
		t.Errorf("incomplete counts = %d/%d/%d, want 1/1/1",
			metrics.Error, metrics.Timeout, metrics.Cancelled)
	}
	if metrics.Evaluated != 3 {
		t.Errorf("Evaluated = %d, want 3 (BLOCKED + DETECTED + MISSED)", metrics.Evaluated)
	}
	if metrics.Applicable != 9 {
		t.Errorf("Applicable = %d, want 9", metrics.Applicable)
	}
}

func TestMetricsEvaluatedExcludesErrorsAndIncomplete(t *testing.T) {
	verdicts := []evaluator.Verdict{
		evaluator.VerdictBlocked,
		evaluator.VerdictError,
		evaluator.VerdictTimeout,
		evaluator.VerdictInconclusive,
		evaluator.VerdictCancelled,
		evaluator.VerdictInvalid,
	}

	metrics := evaluator.ComputeMetrics(verdicts, 7)

	if metrics.Evaluated != 1 {
		t.Errorf("Evaluated = %d, want 1: errors and incomplete outcomes must not inflate it",
			metrics.Evaluated)
	}
}

func TestMetricsRatesFromCounts(t *testing.T) {
	verdicts := []evaluator.Verdict{
		evaluator.VerdictBlocked,
		evaluator.VerdictBlocked,
		evaluator.VerdictDetected,
		evaluator.VerdictMissed,
	}

	metrics := evaluator.ComputeMetrics(verdicts, 8)

	tests := []struct {
		name     string
		rate     evaluator.Rate
		expected float64
	}{
		{name: "detection rate", rate: metrics.DetectionRate(), expected: 0.75},
		{name: "prevention rate", rate: metrics.PreventionRate(), expected: 0.5},
		{name: "miss rate", rate: metrics.MissRate(), expected: 0.25},
		{name: "escape rate", rate: metrics.EscapeRate(), expected: 0.5},
		{name: "scenario coverage", rate: metrics.ScenarioCoverage(), expected: 0.5},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !tt.rate.IsAvailable {
				t.Fatalf("%s is N/A, want %v", tt.name, tt.expected)
			}
			if tt.rate.Value != tt.expected {
				t.Errorf("%s = %v, want %v", tt.name, tt.rate.Value, tt.expected)
			}
		})
	}
}

func TestMetricsZeroDenominatorIsNotAvailable(t *testing.T) {
	metrics := evaluator.ComputeMetrics(nil, 0)

	rates := map[string]evaluator.Rate{
		"detection":  metrics.DetectionRate(),
		"prevention": metrics.PreventionRate(),
		"miss":       metrics.MissRate(),
		"escape":     metrics.EscapeRate(),
		"coverage":   metrics.ScenarioCoverage(),
	}
	for name, rate := range rates {
		if rate.IsAvailable {
			t.Errorf("%s rate with zero denominator is available (%v), want N/A", name, rate.Value)
		}
	}
}

func TestMetricsZeroCoverageWithApplicableScenarios(t *testing.T) {
	// Ten applicable scenarios, all timing out: none evaluated.
	verdicts := make([]evaluator.Verdict, 10)
	for i := range verdicts {
		verdicts[i] = evaluator.VerdictTimeout
	}

	metrics := evaluator.ComputeMetrics(verdicts, 10)

	if metrics.Evaluated != 0 {
		t.Fatalf("Evaluated = %d, want 0", metrics.Evaluated)
	}
	coverage := metrics.ScenarioCoverage()
	if !coverage.IsAvailable {
		t.Fatal("coverage with applicable scenarios is N/A, want 0% (zero evaluated of ten applicable)")
	}
	if coverage.Value != 0 {
		t.Errorf("coverage = %v, want 0", coverage.Value)
	}

	// Effectiveness rates keep N/A: their denominator is Evaluated.
	for name, rate := range map[string]evaluator.Rate{
		"detection":  metrics.DetectionRate(),
		"prevention": metrics.PreventionRate(),
		"miss":       metrics.MissRate(),
		"escape":     metrics.EscapeRate(),
	} {
		if rate.IsAvailable {
			t.Errorf("%s rate with zero evaluated is available (%v), want N/A", name, rate.Value)
		}
	}
}

func TestMetricsIncompleteOutcomesAreNotDropped(t *testing.T) {
	verdicts := []evaluator.Verdict{
		evaluator.VerdictInconclusive,
		evaluator.VerdictError,
		evaluator.VerdictTimeout,
		evaluator.VerdictCancelled,
	}

	metrics := evaluator.ComputeMetrics(verdicts, 4)

	if got := metrics.Incomplete(); got != 4 {
		t.Errorf("Incomplete() = %d, want 4", got)
	}
	if metrics.Evaluated != 0 {
		t.Errorf("Evaluated = %d, want 0", metrics.Evaluated)
	}
}
