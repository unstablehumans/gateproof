package evaluator_test

import (
	"context"
	"errors"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestSameAdapterDistinctGateEvidence(t *testing.T) {
	f := []gates.Finding{evidenceFinding()}
	runs := []evaluator.GateRun{
		{Gate: gateDef("old", 1), Baseline: completedResult("old", 0, f), Result: completedResult("old", 1, f)},
		{Gate: gateDef("new", 1), Result: completedResult("new", 1, f)},
		{Gate: gateDef("broken", 1), Result: completedResult("broken", 1, f)},
	}
	runs[2].Result.Err = errors.Join(context.Canceled, execution.ErrCleanup)
	for i := range runs {
		runs[i].Evaluate(evidenceSpec())
	}
	if runs[0].Verdict != evaluator.VerdictMissed || len(runs[0].Matches) != 0 || runs[1].Verdict != evaluator.VerdictBlocked || len(runs[1].Matches) != 1 || runs[2].Verdict != evaluator.VerdictCancelled || len(runs[2].Matches) != 0 {
		t.Fatal("evidence crossed gate or interruption boundary")
	}
	if evaluator.Aggregate(runs) != evaluator.VerdictBlocked || !evaluator.Incomplete(evaluator.VerdictBlocked, runs, 3) || !evaluator.Incomplete(evaluator.VerdictBlocked, runs[:2], 3) {
		t.Fatal("lost partial gate coverage")
	}
}

func TestCategoryCoverageWithUnknown(t *testing.T) {
	total, groups, high := evaluator.Summarize([]evaluator.Entry{
		{Category: domain.CategoryTLS, Applicability: "unknown", Verdict: evaluator.VerdictError},
		{Category: domain.CategoryCrypto, Applicability: "yes", Verdict: evaluator.VerdictDetected},
		{Category: domain.CategoryCrypto, Applicability: "yes"},
		{Category: domain.CategoryTLS, Applicability: "yes"},
	})
	if total.Coverage.IsAvailable || total.Unknown != 1 || total.Unstarted != 2 || total.Applicable != 3 || total.Evaluated != 1 || high.Rate.IsAvailable || len(groups) != 2 || groups[0].Metrics.Coverage.Value != 0.5 || groups[1].Metrics.Coverage.IsAvailable {
		t.Fatal(total, groups, high)
	}
}
