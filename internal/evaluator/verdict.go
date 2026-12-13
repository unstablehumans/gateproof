// Package evaluator implements evidence-based judgment as pure logic:
// matching normalized findings to injected defects, determining scenario
// verdicts and computing metrics. It performs no I/O, no process
// handling and no filesystem access, and takes completed inputs.
package evaluator

import "github.com/unstablehumans/gateproof/internal/language"

// Verdict is the outcome of a scenario. Verdict names are stable
// contract values and are never localized.
type Verdict int

// Scenario verdicts. VerdictUnknown is the zero value and means no
// verdict has been determined yet.
const (
	VerdictUnknown Verdict = iota
	VerdictBlocked
	VerdictDetected
	VerdictMissed
	VerdictNotApplicable
	VerdictInvalid
	VerdictInconclusive
	VerdictError
	VerdictTimeout
	VerdictCancelled
)

// String returns the canonical contract name of the verdict.
func (v Verdict) String() string {
	switch v {
	case VerdictBlocked:
		return "BLOCKED"
	case VerdictDetected:
		return "DETECTED"
	case VerdictMissed:
		return "MISSED"
	case VerdictNotApplicable:
		return "NOT_APPLICABLE"
	case VerdictInvalid:
		return "INVALID"
	case VerdictInconclusive:
		return "INCONCLUSIVE"
	case VerdictError:
		return "ERROR"
	case VerdictTimeout:
		return "TIMEOUT"
	case VerdictCancelled:
		return "CANCELLED"
	default:
		return "UNKNOWN"
	}
}

// ValidationVerdict maps a completed mutation validation to the scenario
// verdict that replaces gate evaluation: INVALID when the injected
// defect was not verified present or unrelated toolchain issues were
// found, VerdictUnknown when validation passed and gate evaluation
// proceeds. A failed validation is never mapped to MISSED.
func ValidationVerdict(validation language.ValidationResult) Verdict {
	if !validation.DefectPresent || len(validation.UnrelatedIssues()) > 0 {
		return VerdictInvalid
	}
	return VerdictUnknown
}
