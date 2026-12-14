// Package evaluator implements evidence-based judgment as pure logic:
// matching normalized findings to injected defects, determining scenario
// verdicts and computing metrics. It performs no I/O, no process
// handling and no filesystem access, and takes completed inputs.
package evaluator

import (
	"encoding/json"
	"fmt"

	"github.com/unstablehumans/gateproof/internal/language"
)

// Verdict is the outcome of a scenario. Verdict names are stable
// contract values and are never localized.
type Verdict int

// MarshalJSON renders the canonical contract name.
func (v Verdict) MarshalJSON() ([]byte, error) {
	return json.Marshal(v.String())
}

// UnmarshalJSON accepts the canonical contract name.
func (v *Verdict) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	parsed, err := ParseVerdict(name)
	if err != nil {
		return fmt.Errorf("evaluator: %w", err)
	}
	*v = parsed
	return nil
}

// ParseVerdict converts a canonical contract name into a Verdict. Unknown
// names are rejected.
func ParseVerdict(name string) (Verdict, error) {
	for _, verdict := range []Verdict{
		VerdictBlocked, VerdictDetected, VerdictMissed, VerdictNotApplicable,
		VerdictInvalid, VerdictInconclusive, VerdictError, VerdictTimeout, VerdictCancelled,
	} {
		if verdict.String() == name {
			return verdict, nil
		}
	}
	return VerdictUnknown, fmt.Errorf("unknown verdict %q", name)
}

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
// defect was absent, the module rejected the mutation or unrelated issues were
// found, VerdictUnknown when validation passed and gate evaluation
// proceeds. A failed validation is never mapped to MISSED.
func ValidationVerdict(validation language.ValidationResult) Verdict {
	if validation.Invalid || !validation.DefectPresent || len(validation.UnrelatedIssues()) > 0 {
		return VerdictInvalid
	}
	return VerdictUnknown
}
