// Package engine implements the assessment lifecycle shared by CLI, TUI
// and Web: the state machine with validated transitions, the
// orchestration skeleton over ports, and typed progress events. The
// engine itself performs no process execution and no filesystem access
// beyond the workspace helpers.
package engine

import (
	"errors"
	"fmt"

	"github.com/unstablehumans/gateproof/internal/domain"
)

// ErrInvalidTransition is returned when a state transition is not
// permitted by the transition table, including any transition from a
// terminal state.
var ErrInvalidTransition = errors.New("engine: invalid state transition")

// transitions is the explicit lifecycle transition table. Terminal
// states (COMPLETED, BASELINE_FAILED, FAILED, CANCELLED, TIMEOUT) have
// no outgoing transitions.
var transitions = map[domain.AssessmentState][]domain.AssessmentState{
	domain.StateQueued: {
		domain.StatePreparing,
		domain.StateCancelled,
	},
	domain.StatePreparing: {
		domain.StateBaseline,
		domain.StateFailed,
		domain.StateCancelled,
		domain.StateTimeout,
	},
	domain.StateBaseline: {
		domain.StateRunning,
		domain.StateBaselineFailed,
		domain.StateFailed,
		domain.StateCancelled,
		domain.StateTimeout,
	},
	domain.StateRunning: {
		domain.StateFinalizing,
		domain.StateFailed,
		domain.StateCancelled,
		domain.StateTimeout,
	},
	domain.StateFinalizing: {
		domain.StateCancelled, domain.StateTimeout,
		domain.StateCompleted,
		domain.StateFailed,
	},
}

// StateMachine tracks an assessment's lifecycle state and validates
// every transition against the transition table.
type StateMachine struct {
	state domain.AssessmentState
}

// NewStateMachine returns a machine in the QUEUED state.
func NewStateMachine() *StateMachine {
	return &StateMachine{state: domain.StateQueued}
}

// NewStateMachineAt returns a machine positioned at state. It restores
// persisted assessments; callers must pass a valid state.
func NewStateMachineAt(state domain.AssessmentState) *StateMachine {
	return &StateMachine{state: state}
}

// State returns the current lifecycle state.
func (m *StateMachine) State() domain.AssessmentState {
	return m.state
}

// TransitionTo moves the machine to the next state when the transition
// table permits it; otherwise it returns an ErrInvalidTransition error
// and the state stays unchanged.
func (m *StateMachine) TransitionTo(next domain.AssessmentState) error {
	allowed, exists := transitions[m.state]
	if !exists || !contains(allowed, next) {
		return fmt.Errorf("%w: %s -> %s", ErrInvalidTransition, m.state, next)
	}
	m.state = next
	return nil
}

func contains(states []domain.AssessmentState, state domain.AssessmentState) bool {
	for _, candidate := range states {
		if candidate == state {
			return true
		}
	}
	return false
}
