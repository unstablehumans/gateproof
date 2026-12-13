package domain

import (
	"encoding/json"
	"fmt"
)

// AssessmentState is the lifecycle state of an assessment. State names are
// stable contract values and are never localized.
type AssessmentState int

// Assessment states. StateUnknown is the zero value and catches
// uninitialized state variables; it is not a parseable contract value.
const (
	StateUnknown AssessmentState = iota
	StateQueued
	StatePreparing
	StateBaseline
	StateRunning
	StateFinalizing
	StateCompleted
	StateBaselineFailed
	StateFailed
	StateCancelled
	StateTimeout
)

// String returns the canonical contract name of the state.
func (s AssessmentState) String() string {
	switch s {
	case StateQueued:
		return "QUEUED"
	case StatePreparing:
		return "PREPARING"
	case StateBaseline:
		return "BASELINE"
	case StateRunning:
		return "RUNNING"
	case StateFinalizing:
		return "FINALIZING"
	case StateCompleted:
		return "COMPLETED"
	case StateBaselineFailed:
		return "BASELINE_FAILED"
	case StateFailed:
		return "FAILED"
	case StateCancelled:
		return "CANCELLED"
	case StateTimeout:
		return "TIMEOUT"
	default:
		return "UNKNOWN"
	}
}

// MarshalJSON renders the canonical contract name.
func (s AssessmentState) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// UnmarshalJSON accepts the canonical contract name.
func (s *AssessmentState) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	parsed, err := ParseAssessmentState(name)
	if err != nil {
		return fmt.Errorf("domain: %w", err)
	}
	*s = parsed
	return nil
}

// ParseAssessmentState converts a contract name into an AssessmentState.
// Unknown names are rejected.
func ParseAssessmentState(name string) (AssessmentState, error) {
	switch name {
	case "QUEUED":
		return StateQueued, nil
	case "PREPARING":
		return StatePreparing, nil
	case "BASELINE":
		return StateBaseline, nil
	case "RUNNING":
		return StateRunning, nil
	case "FINALIZING":
		return StateFinalizing, nil
	case "COMPLETED":
		return StateCompleted, nil
	case "BASELINE_FAILED":
		return StateBaselineFailed, nil
	case "FAILED":
		return StateFailed, nil
	case "CANCELLED":
		return StateCancelled, nil
	case "TIMEOUT":
		return StateTimeout, nil
	default:
		return StateUnknown, fmt.Errorf("unknown assessment state %q", name)
	}
}

// IsTerminal reports whether the state is one of the terminal states:
// no further transitions are permitted from it.
func (s AssessmentState) IsTerminal() bool {
	switch s {
	case StateCompleted, StateBaselineFailed, StateFailed, StateCancelled, StateTimeout:
		return true
	default:
		return false
	}
}
