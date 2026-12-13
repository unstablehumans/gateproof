package evaluator_test

import (
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
)

func gateDef(name string, blockingCodes ...int) gates.Gate {
	return gates.Gate{
		Name:       name,
		Executable: "tool-" + name,
		Adapter:    "text",
		Timeout:    time.Minute,
		Success:    gates.Criteria{ExitCodes: []int{0}},
		Blocking:   gates.Criteria{ExitCodes: blockingCodes},
	}
}

func cleanResult(name string) gates.Result {
	return gates.NewResult(name, 0, "", "", time.Second, nil)
}

func evidenceFinding() gates.Finding {
	return gates.Finding{
		File:    "crypto/weak_hash.go",
		Line:    12,
		Rule:    "G401",
		Message: "weak cryptographic primitive",
	}
}

func TestDetermineVerdict(t *testing.T) {
	tests := []struct {
		name string
		runs []evaluator.GateRun
		want evaluator.Verdict
	}{
		{
			name: "evidence with blocking result blocks despite other gate",
			runs: []evaluator.GateRun{
				{
					Gate:   gateDef("lint", 1),
					Result: completedResult("lint", 1, []gates.Finding{evidenceFinding()}),
				},
				{
					Gate:   gateDef("gitleaks"),
					Result: completedResult("gitleaks", 0, []gates.Finding{evidenceFinding()}),
				},
			},
			want: evaluator.VerdictBlocked,
		},
		{
			name: "evidence without blocking is detected",
			runs: []evaluator.GateRun{
				{
					Gate:   gateDef("lint", 1),
					Result: completedResult("lint", 0, []gates.Finding{evidenceFinding()}),
				},
				{
					Gate:   gateDef("gitleaks", 1),
					Result: completedResult("gitleaks", 0, nil),
				},
			},
			want: evaluator.VerdictDetected,
		},
		{
			name: "all gates completed clean with no evidence is missed",
			runs: []evaluator.GateRun{
				{
					Gate:   gateDef("lint", 1),
					Result: completedResult("lint", 0, nil),
				},
				{
					Gate:   gateDef("gitleaks", 1),
					Result: completedResult("gitleaks", 0, nil),
				},
			},
			want: evaluator.VerdictMissed,
		},
		{
			name: "infrastructure error is inconclusive, never missed",
			runs: []evaluator.GateRun{
				{
					Gate:   gateDef("lint", 1),
					Result: erroredResult("lint"),
				},
				{
					Gate:   gateDef("gitleaks", 1),
					Result: cleanResult("gitleaks"),
				},
			},
			want: evaluator.VerdictInconclusive,
		},
		{
			name: "blocking result without evidence does not block",
			runs: []evaluator.GateRun{
				{
					Gate:   gateDef("lint", 1),
					Result: completedResult("lint", 1, nil),
				},
				{
					Gate:   gateDef("gitleaks", 1),
					Result: cleanResult("gitleaks"),
				},
			},
			want: evaluator.VerdictMissed,
		},
		{
			name: "baseline-identical findings are not evidence",
			runs: []evaluator.GateRun{
				{
					Gate:     gateDef("lint", 1),
					Baseline: completedResult("lint", 0, []gates.Finding{evidenceFinding()}),
					Result:   completedResult("lint", 1, []gates.Finding{evidenceFinding()}),
				},
			},
			want: evaluator.VerdictMissed,
		},
		{
			name: "all gates timed out",
			runs: []evaluator.GateRun{
				{
					Gate:   gateDef("lint", 1),
					Result: timedOutResult("lint"),
				},
				{
					Gate:   gateDef("gitleaks", 1),
					Result: timedOutResult("gitleaks"),
				},
			},
			want: evaluator.VerdictTimeout,
		},
		{
			name: "all gates errored",
			runs: []evaluator.GateRun{
				{
					Gate:   gateDef("lint", 1),
					Result: erroredResult("lint"),
				},
				{
					Gate:   gateDef("gitleaks", 1),
					Result: erroredResult("gitleaks"),
				},
			},
			want: evaluator.VerdictError,
		},
		{
			name: "mixed timeout and error is inconclusive",
			runs: []evaluator.GateRun{
				{
					Gate:   gateDef("lint", 1),
					Result: timedOutResult("lint"),
				},
				{
					Gate:   gateDef("gitleaks", 1),
					Result: erroredResult("gitleaks"),
				},
			},
			want: evaluator.VerdictInconclusive,
		},
		{
			name: "evidence from a completed gate outweighs another gate's timeout",
			runs: []evaluator.GateRun{
				{
					Gate:   gateDef("lint", 1),
					Result: completedResult("lint", 0, []gates.Finding{evidenceFinding()}),
				},
				{
					Gate:   gateDef("gitleaks", 1),
					Result: timedOutResult("gitleaks"),
				},
			},
			want: evaluator.VerdictDetected,
		},
		{
			name: "no gates is inconclusive",
			runs: nil,
			want: evaluator.VerdictInconclusive,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := evaluator.DetermineVerdict(evidenceSpec(), tt.runs)
			if got != tt.want {
				t.Errorf("DetermineVerdict() = %v, want %v", got, tt.want)
			}
		})
	}
}

func erroredResult(name string) gates.Result {
	result := completedResult(name, 1, nil)
	result.Err = errInfra()
	return result
}

func timedOutResult(name string) gates.Result {
	result := completedResult(name, 1, nil)
	result.MarkTimedOut()
	return result
}
