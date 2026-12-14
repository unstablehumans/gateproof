package evaluator_test

import (
	"context"
	"errors"
	"io/fs"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/testlang"
)

func newTestlangWorkspace(t *testing.T) *language.Workspace {
	t.Helper()

	workspace, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	if err := workspace.WriteFile("project/testlang.project", []byte("demo\n"), 0o600); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	if err := workspace.WriteFile("project/mutated.tl", []byte("mutated content\n"), 0o600); err != nil {
		t.Fatalf("seed mutated file: %v", err)
	}
	return workspace
}

func testlangTarget() language.Target {
	return language.Target{
		ID:       "demo",
		Language: domain.LanguageID("testlang"),
		Path:     "project",
	}
}

func TestFailedValidationMapsToInvalidNeverMissed(t *testing.T) {
	workspace := newTestlangWorkspace(t)
	module := testlang.Module{}

	mutation := language.Mutation{
		Files:       []string{"project/mutated.tl"},
		DefectCheck: func(fs.FS) error { return errors.New("defect missing") },
	}

	validation, err := module.ValidateMutation(context.Background(), workspace, testlangTarget(), mutation)
	if err != nil {
		t.Fatalf("ValidateMutation failed: %v", err)
	}

	got := evaluator.ValidationVerdict(validation)
	if got != evaluator.VerdictInvalid {
		t.Errorf("failed validation verdict = %v, want INVALID (never MISSED)", got)
	}
	if got == evaluator.VerdictMissed {
		t.Error("failed validation mapped to MISSED, want INVALID")
	}
}

func TestPassedValidationContinuesToGateEvaluation(t *testing.T) {
	workspace := newTestlangWorkspace(t)
	module := testlang.Module{}

	mutation := language.Mutation{
		Files:       []string{"project/mutated.tl"},
		DefectCheck: func(fs.FS) error { return nil },
	}

	validation, err := module.ValidateMutation(context.Background(), workspace, testlangTarget(), mutation)
	if err != nil {
		t.Fatalf("ValidateMutation failed: %v", err)
	}

	got := evaluator.ValidationVerdict(validation)
	if got != evaluator.VerdictUnknown {
		t.Errorf("passed validation verdict = %v, want VerdictUnknown (continue to gates)", got)
	}
}

func TestUnrelatedIssuesInvalidate(t *testing.T) {
	validation := language.ValidationResult{
		DefectPresent: true,
		Issues: []language.ValidationIssue{{
			File:            "project/existing.tl",
			Message:         "unrelated toolchain error",
			InMutationFiles: false,
		}},
	}

	if got := evaluator.ValidationVerdict(validation); got != evaluator.VerdictInvalid {
		t.Errorf("unrelated-issue verdict = %v, want INVALID", got)
	}
}

func TestVerdictStringNames(t *testing.T) {
	tests := []struct {
		verdict  evaluator.Verdict
		expected string
	}{
		{verdict: evaluator.VerdictUnknown, expected: "UNKNOWN"},
		{verdict: evaluator.VerdictBlocked, expected: "BLOCKED"},
		{verdict: evaluator.VerdictDetected, expected: "DETECTED"},
		{verdict: evaluator.VerdictMissed, expected: "MISSED"},
		{verdict: evaluator.VerdictNotApplicable, expected: "NOT_APPLICABLE"},
		{verdict: evaluator.VerdictInvalid, expected: "INVALID"},
		{verdict: evaluator.VerdictInconclusive, expected: "INCONCLUSIVE"},
		{verdict: evaluator.VerdictError, expected: "ERROR"},
		{verdict: evaluator.VerdictTimeout, expected: "TIMEOUT"},
		{verdict: evaluator.VerdictCancelled, expected: "CANCELLED"},
	}

	for _, tt := range tests {
		if got := tt.verdict.String(); got != tt.expected {
			t.Errorf("verdict String() = %q, want %q", got, tt.expected)
		}
	}
}

func TestModuleInvalidatesPresentDefect(t *testing.T) {
	result := language.ValidationResult{DefectPresent: true, Invalid: true, Issues: []language.ValidationIssue{{InMutationFiles: true}}}
	if got := evaluator.ValidationVerdict(result); got != evaluator.VerdictInvalid {
		t.Errorf("verdict %v, want INVALID", got)
	}
}
