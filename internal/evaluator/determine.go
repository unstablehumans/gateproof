package evaluator

import (
	"context"
	"errors"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
)

// GateRun is one gate's contribution to a scenario verdict: the gate
// definition, its baseline result and its mutated-run result.
type GateRun struct {
	Verdict Verdict
	Matches []gates.Finding
	// Gate is the gate definition with the declared criteria.
	Gate gates.Gate
	// Baseline is the gate's result on the unmodified baseline.
	Baseline gates.Result
	// Result is the gate's result on the mutated workspace.
	Result gates.Result
}

// DetermineVerdict determines a scenario verdict from the per-gate runs:
//
//   - BLOCKED when at least one gate confirms matching evidence with a
//     result satisfying its declared blocking criteria;
//   - DETECTED when evidence is confirmed without a confirmed blocking
//     result;
//   - MISSED only when every gate completed normally and none confirmed
//     evidence;
//   - TIMEOUT or ERROR when every gate failed with the same
//     unambiguous cause and none confirmed evidence;
//   - INCONCLUSIVE otherwise, for example mixed failures.
//
// A blocking gate result without matching evidence never blocks the
// scenario: the block is about something else. Infrastructure failures
// and timeouts never produce BLOCKED, DETECTED or MISSED.
func DetermineVerdict(spec catalog.EvidenceSpec, runs []GateRun) Verdict {
	if len(runs) == 0 {
		return VerdictInconclusive
	}

	runs = slices.Clone(runs)
	for i := range runs {
		runs[i].Evaluate(spec)
	}
	return Aggregate(runs)
}

// Evaluate retains one gate's judgment and matching identities. It keeps
// raw adapter output only in Result, separate from the public evidence.
func (r *GateRun) Evaluate(spec catalog.EvidenceSpec) {
	r.Matches = Evidence(spec, r.Baseline, r.Result)
	if override, ok := spec.PerGate[r.Result.Gate]; ok {
		spec = override
	}
	for i, f := range r.Matches {
		if !slices.Contains(spec.Rules, f.Rule) {
			f.Rule = ""
			for _, predicate := range spec.Messages {
				if strings.Contains(f.Message, predicate) {
					f.Rule = predicate
					break
				}
			}
		}
		f.Message = ""
		r.Matches[i] = f
	}
	switch {
	case r.Result.TimedOut || errors.Is(r.Result.Err, context.DeadlineExceeded) || errors.Is(r.Result.Err, execution.ErrTimeout):
		r.Verdict = VerdictTimeout
	case errors.Is(r.Result.Err, context.Canceled):
		r.Verdict = VerdictCancelled
	case !r.Result.Completed():
		r.Verdict = VerdictError
	case len(r.Matches) == 0:
		r.Verdict = VerdictMissed
	case r.Gate.IsBlocking(r.Result):
		r.Verdict = VerdictBlocked
	default:
		r.Verdict = VerdictDetected
	}
}

// Aggregate combines already evaluated gate runs, preserving partial detection.
func Aggregate(runs []GateRun) Verdict {
	if len(runs) == 0 {
		return VerdictInconclusive
	}
	counts := map[Verdict]int{}
	for _, r := range runs {
		counts[r.Verdict]++
	}
	if counts[VerdictBlocked] > 0 {
		return VerdictBlocked
	}
	if counts[VerdictDetected] > 0 {
		return VerdictDetected
	}
	if counts[runs[0].Verdict] == len(runs) {
		return runs[0].Verdict
	}
	return VerdictInconclusive
}
