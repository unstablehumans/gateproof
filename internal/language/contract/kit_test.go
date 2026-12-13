package contract_test

import (
	"context"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/contract"
)

// correctModule is a minimal well-behaved module used to verify the kit
// accepts conforming implementations.
type correctModule struct{}

func (correctModule) Language() domain.LanguageID { return domain.LanguageID("fakelang") }

func (correctModule) DetectProjects(
	context.Context,
	*language.Workspace,
) ([]language.Target, error) {
	return []language.Target{{
		ID:       "fake",
		Language: domain.LanguageID("fakelang"),
		Path:     "project",
		Metadata: map[string]string{},
	}}, nil
}

func (correctModule) PrepareToolchain(
	context.Context,
	*language.Workspace,
	language.Target,
) (language.Toolchain, error) {
	return language.Toolchain{Metadata: map[string]string{"version": "1"}}, nil
}

func (correctModule) EvaluateApplicability(
	_ context.Context,
	workspace *language.Workspace,
	target language.Target,
	condition language.ApplicabilityFunc,
) (language.Applicability, error) {
	facts := language.Facts{
		Language: target.Language,
		Metadata: map[string]string{},
		Files:    workspace.FS(),
	}
	applies, reason := condition(facts)
	return language.Applicability{Applicable: applies, Reason: reason}, nil
}

func (correctModule) ValidateMutation(
	_ context.Context,
	workspace *language.Workspace,
	_ language.Target,
	mutation language.Mutation,
) (language.ValidationResult, error) {
	defectPresent := false
	if mutation.DefectCheck != nil {
		if err := mutation.DefectCheck(workspace.FS()); err == nil {
			defectPresent = true
		}
	}
	return language.ValidationResult{
		DefectPresent: defectPresent,
		Issues:        []language.ValidationIssue{},
	}, nil
}

// brokenModule violates the contract in every operation.
type brokenModule struct{}

func (brokenModule) Language() domain.LanguageID { return domain.LanguageID("fakelang") }

func (brokenModule) DetectProjects(
	context.Context,
	*language.Workspace,
) ([]language.Target, error) {
	return []language.Target{{
		ID:       "",
		Language: domain.LanguageID("otherlang"),
		Path:     "../outside",
		Metadata: nil,
	}}, nil
}

func (brokenModule) PrepareToolchain(
	context.Context,
	*language.Workspace,
	language.Target,
) (language.Toolchain, error) {
	return language.Toolchain{}, nil
}

func (brokenModule) EvaluateApplicability(
	context.Context,
	*language.Workspace,
	language.Target,
	language.ApplicabilityFunc,
) (language.Applicability, error) {
	// Ignores the condition and reports garbage facts.
	return language.Applicability{Applicable: true, Reason: "ignored"}, nil
}

func (brokenModule) ValidateMutation(
	_ context.Context,
	_ *language.Workspace,
	_ language.Target,
	mutation language.Mutation,
) (language.ValidationResult, error) {
	// Ignores the defect check and misclassifies issues.
	return language.ValidationResult{
		DefectPresent: true,
		Issues: []language.ValidationIssue{{
			File:            mutation.Files[0],
			Message:         "bogus",
			InMutationFiles: false,
		}},
	}, nil
}

func TestCheckAcceptsCorrectModule(t *testing.T) {
	emptyFixture := fstest.MapFS{}

	violations := contract.Check(t.Context(), t.TempDir(), correctModule{}, emptyFixture)

	if len(violations) != 0 {
		for _, violation := range violations {
			t.Errorf("unexpected violation: %v", violation)
		}
	}
}

func TestCheckRejectsBrokenModule(t *testing.T) {
	emptyFixture := fstest.MapFS{}

	violations := contract.Check(t.Context(), t.TempDir(), brokenModule{}, emptyFixture)

	if len(violations) == 0 {
		t.Fatal("Check accepted a broken module, want violations")
	}

	joined := joinErrors(violations)
	expectedFragments := []string{
		"empty ID",
		"does not resolve inside",
		"nil metadata",
		"language",
		"reason",
		"defect check was not invoked",
		"reported as present",
	}
	for _, fragment := range expectedFragments {
		if !strings.Contains(joined, fragment) {
			t.Errorf("violations %q do not mention %q", joined, fragment)
		}
	}
}

func joinErrors(errs []error) string {
	messages := make([]string, 0, len(errs))
	for _, err := range errs {
		messages = append(messages, err.Error())
	}
	return strings.Join(messages, "\n")
}
