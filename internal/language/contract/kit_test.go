package contract_test

import (
	"context"
	"errors"
	"io/fs"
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

func (correctModule) PrepareDependencies(
	context.Context,
	*language.Workspace,
	language.Target,
) error {
	return nil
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

func (brokenModule) PrepareDependencies(
	context.Context,
	*language.Workspace,
	language.Target,
) error {
	// Fails dependency preparation.
	return errors.New("broken module: dependency preparation failed")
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

// mutatingModule behaves correctly except that dependency preparation
// writes a file into the workspace.
type mutatingModule struct {
	correctModule
}

// preparedFile is the path mutatingModule writes during dependency
// preparation.
const preparedFile = "contract_prepared.txt"

func (mutatingModule) PrepareDependencies(
	_ context.Context,
	workspace *language.Workspace,
	_ language.Target,
) error {
	return workspace.WriteFile(preparedFile, []byte("contract prepared dependencies\n"), 0o600)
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
		"prepare dependencies",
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

func TestCheckRejectsWorkspaceMutatingPreparation(t *testing.T) {
	emptyFixture := fstest.MapFS{}

	// Sanity-check the double through the contract: it writes a
	// workspace file and reports success.
	var module language.Module = mutatingModule{}
	workspace, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatalf("open workspace: %v", err)
	}
	if prepErr := module.PrepareDependencies(t.Context(), workspace, language.Target{}); prepErr != nil {
		t.Fatalf("PrepareDependencies = %v, want a workspace write and no error", prepErr)
	}
	if _, err := fs.ReadFile(workspace.FS(), preparedFile); err != nil {
		t.Fatalf("read prepared file: %v", err)
	}

	violations := contract.Check(t.Context(), t.TempDir(), module, emptyFixture)

	if len(violations) == 0 {
		t.Fatal("Check accepted workspace-mutating dependency preparation, want violations")
	}
	joined := joinErrors(violations)
	if !strings.Contains(joined, "changed the workspace") {
		t.Errorf("violations %q do not mention %q", joined, "changed the workspace")
	}
}

func joinErrors(errs []error) string {
	messages := make([]string, 0, len(errs))
	for _, err := range errs {
		messages = append(messages, err.Error())
	}
	return strings.Join(messages, "\n")
}
