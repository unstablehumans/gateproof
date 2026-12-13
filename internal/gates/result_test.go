package gates_test

import (
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestNewResultCapturesRunOutputs(t *testing.T) {
	findings := []gates.Finding{{
		File:     "src/main.go",
		Line:     42,
		Rule:     "G401",
		Message:  "weak cryptographic primitive",
		Severity: domain.SeverityHigh,
		Source:   "text",
	}}

	result := gates.NewResult("lint", 1, "issues found\n", "warning\n", 3*time.Second, findings)

	if result.Gate != "lint" {
		t.Errorf("Gate = %q, want %q", result.Gate, "lint")
	}
	if result.ExitCode != 1 {
		t.Errorf("ExitCode = %d, want 1", result.ExitCode)
	}
	if result.Stdout != "issues found\n" {
		t.Errorf("Stdout = %q, want %q", result.Stdout, "issues found\n")
	}
	if result.Stderr != "warning\n" {
		t.Errorf("Stderr = %q, want %q", result.Stderr, "warning\n")
	}
	if result.Duration != 3*time.Second {
		t.Errorf("Duration = %v, want 3s", result.Duration)
	}
	if !slices.Equal(result.Findings, findings) {
		t.Errorf("Findings = %v, want %v", result.Findings, findings)
	}
	if result.TimedOut {
		t.Error("TimedOut = true, want false")
	}
}

func TestMarkTimedOut(t *testing.T) {
	result := gates.NewResult("lint", 0, "", "", time.Second, nil)
	if !result.Completed() {
		t.Error("fresh result is not completed, want completed")
	}

	result.MarkTimedOut()

	if !result.TimedOut {
		t.Error("TimedOut = false after MarkTimedOut, want true")
	}
	if result.Completed() {
		t.Error("timed-out result counts as completed, want not completed")
	}
}

func TestCompleted(t *testing.T) {
	tests := []struct {
		name          string
		timedOut      bool
		err           error
		wantCompleted bool
	}{
		{name: "normal run", wantCompleted: true},
		{name: "timed out", timedOut: true, wantCompleted: false},
		{name: "infrastructure error", err: errors.New("executable not found"), wantCompleted: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := gates.NewResult("lint", 1, "", "", time.Second, nil)
			result.TimedOut = tt.timedOut
			result.Err = tt.err

			if got := result.Completed(); got != tt.wantCompleted {
				t.Errorf("Completed() = %t, want %t", got, tt.wantCompleted)
			}
		})
	}
}
