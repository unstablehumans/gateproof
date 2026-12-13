package domain

import "testing"

func TestParseAssessmentState(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  AssessmentState
		expectErr bool
	}{
		{name: "queued", input: "QUEUED", expected: StateQueued},
		{name: "preparing", input: "PREPARING", expected: StatePreparing},
		{name: "baseline", input: "BASELINE", expected: StateBaseline},
		{name: "running", input: "RUNNING", expected: StateRunning},
		{name: "finalizing", input: "FINALIZING", expected: StateFinalizing},
		{name: "completed", input: "COMPLETED", expected: StateCompleted},
		{name: "baseline failed", input: "BASELINE_FAILED", expected: StateBaselineFailed},
		{name: "failed", input: "FAILED", expected: StateFailed},
		{name: "cancelled", input: "CANCELLED", expected: StateCancelled},
		{name: "timeout", input: "TIMEOUT", expected: StateTimeout},
		{name: "unknown state", input: "BOGUS", expectErr: true},
		{name: "empty state", input: "", expectErr: true},
		{name: "lowercase state", input: "queued", expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseAssessmentState(tt.input)
			if tt.expectErr {
				if err == nil {
					t.Fatalf("ParseAssessmentState(%q) succeeded with %v, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseAssessmentState(%q) failed: %v", tt.input, err)
			}
			if got != tt.expected {
				t.Errorf("ParseAssessmentState(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestAssessmentStateString(t *testing.T) {
	names := []string{
		"QUEUED",
		"PREPARING",
		"BASELINE",
		"RUNNING",
		"FINALIZING",
		"COMPLETED",
		"BASELINE_FAILED",
		"FAILED",
		"CANCELLED",
		"TIMEOUT",
	}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			state, err := ParseAssessmentState(name)
			if err != nil {
				t.Fatalf("ParseAssessmentState(%q) failed: %v", name, err)
			}
			if got := state.String(); got != name {
				t.Errorf("AssessmentState.String() = %q, want %q", got, name)
			}
		})
	}
}

func TestAssessmentStateIsTerminal(t *testing.T) {
	tests := []struct {
		name           string
		state          AssessmentState
		expectTerminal bool
	}{
		{name: "queued", state: StateQueued, expectTerminal: false},
		{name: "preparing", state: StatePreparing, expectTerminal: false},
		{name: "baseline", state: StateBaseline, expectTerminal: false},
		{name: "running", state: StateRunning, expectTerminal: false},
		{name: "finalizing", state: StateFinalizing, expectTerminal: false},
		{name: "completed", state: StateCompleted, expectTerminal: true},
		{name: "baseline failed", state: StateBaselineFailed, expectTerminal: true},
		{name: "failed", state: StateFailed, expectTerminal: true},
		{name: "cancelled", state: StateCancelled, expectTerminal: true},
		{name: "timeout", state: StateTimeout, expectTerminal: true},
		{name: "unknown zero value", state: StateUnknown, expectTerminal: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.state.IsTerminal(); got != tt.expectTerminal {
				t.Errorf("(%v).IsTerminal() = %t, want %t", tt.state, got, tt.expectTerminal)
			}
		})
	}
}
