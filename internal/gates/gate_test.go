package gates_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/gates"
)

func validGate() gates.Gate {
	return gates.Gate{
		Name:       "lint",
		Executable: "golangci-lint",
		Arguments:  []string{"run", "./..."},
		Scope:      "",
		Adapter:    "text",
		Timeout:    5 * time.Minute,
		Success:    gates.Criteria{ExitCodes: []int{0}},
		Blocking:   gates.Criteria{ExitCodes: []int{1}},
	}
}

func TestGateIsBlocking(t *testing.T) {
	tests := []struct {
		name         string
		blocking     gates.Criteria
		result       func() gates.Result
		wantBlocking bool
	}{
		{
			name:         "declared blocking exit code blocks",
			blocking:     gates.Criteria{ExitCodes: []int{1}},
			result:       func() gates.Result { return gates.NewResult("lint", 1, "", "", time.Second, nil) },
			wantBlocking: true,
		},
		{
			name:         "nonzero exit without matching criteria is not blocking",
			blocking:     gates.Criteria{ExitCodes: []int{2}},
			result:       func() gates.Result { return gates.NewResult("lint", 1, "", "", time.Second, nil) },
			wantBlocking: false,
		},
		{
			name:         "success exit code is not blocking",
			blocking:     gates.Criteria{ExitCodes: []int{1}},
			result:       func() gates.Result { return gates.NewResult("lint", 0, "", "", time.Second, nil) },
			wantBlocking: false,
		},
		{
			name:         "any of several declared codes blocks",
			blocking:     gates.Criteria{ExitCodes: []int{2, 3}},
			result:       func() gates.Result { return gates.NewResult("lint", 3, "", "", time.Second, nil) },
			wantBlocking: true,
		},
		{
			name:     "timed-out result is never blocking",
			blocking: gates.Criteria{ExitCodes: []int{1}},
			result: func() gates.Result {
				result := gates.NewResult("lint", 1, "", "", time.Second, nil)
				result.MarkTimedOut()
				return result
			},
			wantBlocking: false,
		},
		{
			name:     "infrastructure error result is never blocking",
			blocking: gates.Criteria{ExitCodes: []int{1}},
			result: func() gates.Result {
				result := gates.NewResult("lint", 1, "", "", time.Second, nil)
				result.Err = errors.New("executable not found")
				return result
			},
			wantBlocking: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gate := validGate()
			gate.Blocking = tt.blocking

			if got := gate.IsBlocking(tt.result()); got != tt.wantBlocking {
				t.Errorf("IsBlocking() = %t, want %t", got, tt.wantBlocking)
			}
		})
	}
}

func TestGateIsSuccessful(t *testing.T) {
	gate := validGate()
	gate.Success = gates.Criteria{ExitCodes: []int{0}}

	success := gates.NewResult("lint", 0, "", "", time.Second, nil)
	if !gate.IsSuccessful(success) {
		t.Error("IsSuccessful(exit 0) = false, want true")
	}

	failure := gates.NewResult("lint", 1, "", "", time.Second, nil)
	if gate.IsSuccessful(failure) {
		t.Error("IsSuccessful(exit 1) = true, want false")
	}
}

func TestValidateAcceptsValidGates(t *testing.T) {
	first := validGate()
	second := validGate()
	second.Name = "test"
	second.Executable = "go"
	second.Scope = "services/api"

	if err := gates.Validate([]gates.Gate{first, second}); err != nil {
		t.Fatalf("Validate rejected valid gates: %v", err)
	}
}

func TestValidateRejectsDuplicateNames(t *testing.T) {
	first := validGate()
	second := validGate()
	second.Executable = "go"

	err := gates.Validate([]gates.Gate{first, second})
	if err == nil {
		t.Fatal("Validate accepted duplicate gate names, want error")
	}
	if !strings.Contains(err.Error(), "lint") {
		t.Errorf("error %q does not name the duplicate gate", err.Error())
	}
}

func TestValidateRejectsMissingRequiredFields(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*gates.Gate)
		wantField string
	}{
		{
			name:      "missing name",
			mutate:    func(g *gates.Gate) { g.Name = "" },
			wantField: "Name",
		},
		{
			name:      "missing executable",
			mutate:    func(g *gates.Gate) { g.Executable = "" },
			wantField: "Executable",
		},
		{
			name:      "missing adapter",
			mutate:    func(g *gates.Gate) { g.Adapter = "" },
			wantField: "Adapter",
		},
		{
			name:      "missing timeout",
			mutate:    func(g *gates.Gate) { g.Timeout = 0 },
			wantField: "Timeout",
		},
		{
			name:      "missing success criteria",
			mutate:    func(g *gates.Gate) { g.Success = gates.Criteria{} },
			wantField: "Success",
		},
		{
			name:      "missing blocking criteria",
			mutate:    func(g *gates.Gate) { g.Blocking = gates.Criteria{} },
			wantField: "Blocking",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gate := validGate()
			tt.mutate(&gate)

			err := gates.Validate([]gates.Gate{gate})
			if err == nil {
				t.Fatalf("Validate accepted gate with %s, want error naming field %q", tt.name, tt.wantField)
			}
			if !strings.Contains(err.Error(), tt.wantField) {
				t.Errorf("error %q does not name field %q", err.Error(), tt.wantField)
			}
		})
	}
}

func TestValidateRejectsInvalidScope(t *testing.T) {
	tests := []struct {
		name   string
		scope  string
		reason string
	}{
		{name: "escaping scope", scope: "../outside", reason: "escaping"},
		{name: "absolute scope", scope: "/etc", reason: "absolute"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gate := validGate()
			gate.Scope = tt.scope

			err := gates.Validate([]gates.Gate{gate})
			if err == nil {
				t.Fatalf("Validate accepted %s scope, want error", tt.reason)
			}
			if !strings.Contains(err.Error(), "Scope") {
				t.Errorf("error %q does not name field %q", err.Error(), "Scope")
			}
		})
	}
}
