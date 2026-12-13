package evaluator

import (
	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/gates"
)

// GateRun is one gate's contribution to a scenario verdict: the gate
// definition, its baseline result and its mutated-run result.
type GateRun struct {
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

	anyDetected := false
	anyBlocked := false
	incomplete := 0
	timedOut := 0
	errored := 0
	for _, run := range runs {
		detected := len(Evidence(spec, run.Baseline, run.Result)) > 0
		blocked := detected && run.Gate.IsBlocking(run.Result)
		anyDetected = anyDetected || detected
		anyBlocked = anyBlocked || blocked

		if !run.Result.Completed() {
			incomplete++
			if run.Result.TimedOut {
				timedOut++
			} else {
				errored++
			}
		}
	}

	switch {
	case anyBlocked:
		return VerdictBlocked
	case anyDetected:
		return VerdictDetected
	case incomplete == 0:
		return VerdictMissed
	case timedOut == incomplete && incomplete == len(runs):
		return VerdictTimeout
	case errored == incomplete && incomplete == len(runs):
		return VerdictError
	default:
		return VerdictInconclusive
	}
}
