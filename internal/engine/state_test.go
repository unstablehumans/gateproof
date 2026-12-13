package engine_test

import (
	"errors"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
)

func TestStateMachineHappyPath(t *testing.T) {
	machine := engine.NewStateMachine()

	if got := machine.State(); got != domain.StateQueued {
		t.Fatalf("initial state = %v, want QUEUED", got)
	}

	happyPath := []domain.AssessmentState{
		domain.StatePreparing,
		domain.StateBaseline,
		domain.StateRunning,
		domain.StateFinalizing,
		domain.StateCompleted,
	}
	for _, next := range happyPath {
		if err := machine.TransitionTo(next); err != nil {
			t.Fatalf("transition to %v failed: %v", next, err)
		}
	}

	if got := machine.State(); got != domain.StateCompleted {
		t.Errorf("final state = %v, want COMPLETED", got)
	}
}

func TestStateMachineRejectsTransitionsFromTerminalStates(t *testing.T) {
	terminalStates := []domain.AssessmentState{
		domain.StateCompleted,
		domain.StateBaselineFailed,
		domain.StateFailed,
		domain.StateCancelled,
		domain.StateTimeout,
	}
	nextStates := []domain.AssessmentState{
		domain.StateQueued,
		domain.StateRunning,
		domain.StateCompleted,
		domain.StateFailed,
	}

	for _, terminal := range terminalStates {
		for _, next := range nextStates {
			t.Run(terminal.String()+"->"+next.String(), func(t *testing.T) {
				machine := engine.NewStateMachineAt(terminal)

				err := machine.TransitionTo(next)
				if !errors.Is(err, engine.ErrInvalidTransition) {
					t.Fatalf("transition from terminal %v to %v error = %v, want ErrInvalidTransition",
						terminal, next, err)
				}
				if got := machine.State(); got != terminal {
					t.Errorf("state changed to %v after rejected transition, want %v", got, terminal)
				}
			})
		}
	}
}

func TestStateMachineBaselineFailure(t *testing.T) {
	machine := engine.NewStateMachine()
	for _, state := range []domain.AssessmentState{
		domain.StatePreparing,
		domain.StateBaseline,
	} {
		if err := machine.TransitionTo(state); err != nil {
			t.Fatalf("transition to %v failed: %v", state, err)
		}
	}

	if err := machine.TransitionTo(domain.StateBaselineFailed); err != nil {
		t.Fatalf("baseline failure transition failed: %v", err)
	}
	if got := machine.State(); got != domain.StateBaselineFailed {
		t.Errorf("state = %v, want BASELINE_FAILED", got)
	}
}

func TestStateMachineCancellation(t *testing.T) {
	tests := []struct {
		name  string
		steps []domain.AssessmentState
	}{
		{
			name:  "cancel while queued",
			steps: []domain.AssessmentState{domain.StateCancelled},
		},
		{
			name: "cancel while preparing",
			steps: []domain.AssessmentState{
				domain.StatePreparing,
				domain.StateCancelled,
			},
		},
		{
			name: "cancel while running",
			steps: []domain.AssessmentState{
				domain.StatePreparing,
				domain.StateBaseline,
				domain.StateRunning,
				domain.StateCancelled,
			},
		},
		{
			name: "cancel while finalizing",
			steps: []domain.AssessmentState{
				domain.StatePreparing,
				domain.StateBaseline,
				domain.StateRunning,
				domain.StateFinalizing,
				domain.StateCancelled,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			machine := engine.NewStateMachine()
			for _, state := range tt.steps {
				if err := machine.TransitionTo(state); err != nil {
					t.Fatalf("transition to %v failed: %v", state, err)
				}
			}
			if got := machine.State(); got != domain.StateCancelled {
				t.Errorf("state = %v, want CANCELLED", got)
			}
		})
	}
}

func TestStateMachineTimeout(t *testing.T) {
	tests := []struct {
		name  string
		steps []domain.AssessmentState
	}{
		{
			name: "timeout while preparing",
			steps: []domain.AssessmentState{
				domain.StatePreparing,
				domain.StateTimeout,
			},
		},
		{
			name: "timeout while running",
			steps: []domain.AssessmentState{
				domain.StatePreparing,
				domain.StateBaseline,
				domain.StateRunning,
				domain.StateTimeout,
			},
		},
		{
			name: "timeout while finalizing",
			steps: []domain.AssessmentState{
				domain.StatePreparing,
				domain.StateBaseline,
				domain.StateRunning,
				domain.StateFinalizing,
				domain.StateTimeout,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			machine := engine.NewStateMachine()
			for _, state := range tt.steps {
				if err := machine.TransitionTo(state); err != nil {
					t.Fatalf("transition to %v failed: %v", state, err)
				}
			}
			if got := machine.State(); got != domain.StateTimeout {
				t.Errorf("state = %v, want TIMEOUT", got)
			}
		})
	}
}

func TestStateMachineRejectsIllegalTransitions(t *testing.T) {
	tests := []struct {
		name  string
		steps []domain.AssessmentState
	}{
		{
			name: "queued cannot skip to running",
			steps: []domain.AssessmentState{
				domain.StateRunning,
			},
		},
		{
			name: "queued cannot complete directly",
			steps: []domain.AssessmentState{
				domain.StateCompleted,
			},
		},
		{
			name: "baseline cannot complete directly",
			steps: []domain.AssessmentState{
				domain.StatePreparing,
				domain.StateBaseline,
				domain.StateCompleted,
			},
		},
		{
			name: "running cannot declare baseline failure",
			steps: []domain.AssessmentState{
				domain.StatePreparing,
				domain.StateBaseline,
				domain.StateRunning,
				domain.StateBaselineFailed,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			machine := engine.NewStateMachine()
			var lastErr error
			for _, state := range tt.steps {
				lastErr = machine.TransitionTo(state)
				if lastErr != nil {
					break
				}
			}
			if !errors.Is(lastErr, engine.ErrInvalidTransition) {
				t.Fatalf("error = %v, want ErrInvalidTransition", lastErr)
			}
		})
	}
}
