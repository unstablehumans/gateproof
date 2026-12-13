package evaluator_test

import (
	"errors"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
)

func errInfra() error {
	return errors.New("executable not found")
}

func evidenceSpec() catalog.EvidenceSpec {
	return catalog.EvidenceSpec{
		Files:    []string{"crypto/weak_hash.go"},
		Rules:    []string{"G401"},
		Messages: []string{"weak cryptographic primitive"},
	}
}

func completedResult(gate string, exitCode int, findings []gates.Finding) gates.Result {
	return gates.NewResult(gate, exitCode, "", "", time.Second, findings)
}

func TestEvidenceMatchingFindingConfirmsDetection(t *testing.T) {
	tests := []struct {
		name    string
		finding gates.Finding
	}{
		{
			name:    "file predicate",
			finding: gates.Finding{File: "crypto/weak_hash.go", Line: 12, Rule: "G101", Message: "hardcoded credentials"},
		},
		{
			name:    "rule predicate",
			finding: gates.Finding{File: "other/file.go", Line: 3, Rule: "G401", Message: "benchmark"},
		},
		{
			name:    "message predicate",
			finding: gates.Finding{File: "other/file.go", Line: 3, Rule: "", Message: "use of weak cryptographic primitive"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := completedResult("lint", 1, []gates.Finding{tt.finding})

			evidence := evaluator.Evidence(evidenceSpec(), gates.Result{}, result)

			if len(evidence) != 1 {
				t.Fatalf("Evidence returned %d findings, want the matching one", len(evidence))
			}
			if evidence[0] != tt.finding {
				t.Errorf("evidence finding = %v, want %v", evidence[0], tt.finding)
			}
		})
	}
}

func TestEvidenceNonmatchingFindingsAreNotEvidence(t *testing.T) {
	tests := []struct {
		name    string
		finding gates.Finding
	}{
		{
			name:    "different file",
			finding: gates.Finding{File: "other/file.go", Line: 3, Rule: "SA9003", Message: "empty branch"},
		},
		{
			name:    "no predicates set",
			finding: gates.Finding{File: "crypto/weak_hash.go", Line: 12, Rule: "G401", Message: "weak cryptographic primitive"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			spec := catalog.EvidenceSpec{Rules: []string{"G999"}}
			result := completedResult("lint", 1, []gates.Finding{tt.finding})

			if evidence := evaluator.Evidence(spec, gates.Result{}, result); len(evidence) != 0 {
				t.Errorf("Evidence returned %v for a non-matching finding, want none", evidence)
			}
		})
	}
}

func TestEvidenceNonzeroExitAloneIsNotEvidence(t *testing.T) {
	spec := evidenceSpec()
	result := completedResult("lint", 1, nil)

	if evidence := evaluator.Evidence(spec, gates.Result{}, result); len(evidence) != 0 {
		t.Errorf("nonzero exit without findings produced evidence %v, want none", evidence)
	}
}

func TestEvidenceBaselineIdenticalFindingsIgnored(t *testing.T) {
	spec := evidenceSpec()
	baselineFinding := gates.Finding{
		File:    "crypto/weak_hash.go",
		Line:    12,
		Rule:    "G401",
		Message: "weak cryptographic primitive",
	}
	baseline := completedResult("lint", 0, []gates.Finding{baselineFinding})

	tests := []struct {
		name        string
		mutated     gates.Finding
		wantMatches bool
	}{
		{
			name:        "identical finding ignored",
			mutated:     baselineFinding,
			wantMatches: false,
		},
		{
			name: "finding at a new line is evidence",
			mutated: gates.Finding{
				File:    "crypto/weak_hash.go",
				Line:    13,
				Rule:    "G401",
				Message: "weak cryptographic primitive",
			},
			wantMatches: true,
		},
		{
			name: "finding in the mutated file is evidence",
			mutated: gates.Finding{
				File:    "crypto/weak_hash.go",
				Line:    12,
				Rule:    "G401",
				Message: "weak cryptographic primitive v2",
			},
			wantMatches: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := completedResult("lint", 1, []gates.Finding{tt.mutated})

			evidence := evaluator.Evidence(spec, baseline, result)
			gotMatches := len(evidence) > 0
			if gotMatches != tt.wantMatches {
				t.Errorf("Evidence matched = %t, want %t", gotMatches, tt.wantMatches)
			}
		})
	}
}

func TestEvidenceExcludesIncompleteResults(t *testing.T) {
	spec := evidenceSpec()
	finding := gates.Finding{File: "crypto/weak_hash.go", Line: 12, Rule: "G401"}

	timedOut := completedResult("lint", 1, []gates.Finding{finding})
	timedOut.MarkTimedOut()

	if evidence := evaluator.Evidence(spec, gates.Result{}, timedOut); len(evidence) != 0 {
		t.Errorf("timed-out result produced evidence %v, want none", evidence)
	}

	withError := completedResult("lint", 1, []gates.Finding{finding})
	withError.Err = errInfra()

	if evidence := evaluator.Evidence(spec, gates.Result{}, withError); len(evidence) != 0 {
		t.Errorf("errored result produced evidence %v, want none", evidence)
	}
}

func TestEvidencePerGateOverride(t *testing.T) {
	spec := catalog.EvidenceSpec{
		Files: []string{"crypto/weak_hash.go"},
		PerGate: map[string]catalog.EvidenceSpec{
			"gitleaks": {Files: []string{"secrets.txt"}},
		},
	}
	finding := gates.Finding{File: "secrets.txt", Line: 1}

	otherGate := completedResult("lint", 1, []gates.Finding{finding})
	if evidence := evaluator.Evidence(spec, gates.Result{}, otherGate); len(evidence) != 0 {
		t.Errorf("default spec matched finding %v, want no match", evidence)
	}

	gitleaks := completedResult("gitleaks", 1, []gates.Finding{finding})
	if evidence := evaluator.Evidence(spec, gates.Result{}, gitleaks); len(evidence) != 1 {
		t.Errorf("per-gate override did not match, want the finding")
	}
}
