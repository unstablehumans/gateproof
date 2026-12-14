// Package contract provides the language module contract test kit. Every
// language module runs the kit from its own tests against a fixture
// workspace covering all contract operations: identity, detection,
// toolchain preparation, dependency preparation, applicability evaluation
// and mutation validation.
package contract

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/unstablehumans/gateproof/internal/language"
)

// Run runs the contract kit for module against a workspace prepared from
// the fixture files and fails t on every violation. The fixture must
// contain files for which module.DetectProjects reports at least one
// target.
func Run(t *testing.T, module language.Module, fixture fs.FS) {
	t.Helper()

	violations := Check(t.Context(), t.TempDir(), module, fixture)
	for _, violation := range violations {
		t.Errorf("contract violation: %v", violation)
	}
}

// Check runs the contract kit for module against a workspace prepared
// under dir from the fixture files, and returns all violations. A module
// conforms to the contract when Check returns no errors.
func Check(ctx context.Context, dir string, module language.Module, fixture fs.FS) []error {
	violations := []error{}

	root := filepath.Join(dir, "workspace")
	if err := os.MkdirAll(root, 0o750); err != nil {
		return []error{fmt.Errorf("contract: create workspace: %w", err)}
	}
	workspace, err := language.OpenWorkspace(root)
	if err != nil {
		return []error{fmt.Errorf("contract: open workspace: %w", err)}
	}
	if err := copyFixture(workspace, fixture); err != nil {
		return append(violations, fmt.Errorf("contract: copy fixture: %w", err))
	}

	violations = append(violations, checkIdentity(module)...)
	if len(violations) > 0 {
		return violations
	}

	targets, err := module.DetectProjects(ctx, workspace)
	if err != nil {
		return append(violations, fmt.Errorf("contract: detect projects: %w", err))
	}
	if len(targets) == 0 {
		return append(violations, errors.New("contract: fixture produced no targets"))
	}
	for _, target := range targets {
		violations = append(violations, checkTarget(module, workspace, target)...)
	}
	target := targets[0]

	toolchain, err := module.PrepareToolchain(ctx, workspace, target)
	if err != nil {
		violations = append(violations, fmt.Errorf("contract: prepare toolchain: %w", err))
	} else if toolchain.Metadata == nil {
		violations = append(violations, errors.New("contract: toolchain metadata is nil"))
	}

	violations = append(violations, checkDependencyPreparation(ctx, module, workspace, target)...)
	violations = append(violations, checkApplicability(ctx, module, workspace, target)...)
	violations = append(violations, checkMutationValidation(ctx, module, workspace, target)...)

	return violations
}

// copyFixture writes every fixture file into the workspace.
func copyFixture(workspace *language.Workspace, fixture fs.FS) error {
	return fs.WalkDir(fixture, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(fixture, p)
		if err != nil {
			return err
		}
		return workspace.WriteFile(p, data, 0o600)
	})
}

// snapshotWorkspace records the path and content of every file in the
// workspace.
func snapshotWorkspace(workspace *language.Workspace) (map[string]string, error) {
	snapshot := map[string]string{}
	err := fs.WalkDir(workspace.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		data, err := fs.ReadFile(workspace.FS(), p)
		if err != nil {
			return err
		}
		snapshot[p] = string(data)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return snapshot, nil
}

// checkIdentity verifies the module's language identifier is valid and
// not the reserved agnostic pseudo-identifier.
func checkIdentity(module language.Module) []error {
	violations := []error{}

	id := module.Language()
	if err := id.Validate(); err != nil {
		violations = append(violations, fmt.Errorf("contract: module language: %w", err))
	}
	if id.IsAgnostic() {
		violations = append(violations, errors.New("contract: module uses the reserved agnostic identifier"))
	}
	return violations
}

// checkTarget verifies the structure of a detected target.
func checkTarget(module language.Module, workspace *language.Workspace, target language.Target) []error {
	violations := []error{}

	if target.ID == "" {
		violations = append(violations, errors.New("contract: target has empty ID"))
	}
	if target.Language != module.Language() {
		violations = append(violations, fmt.Errorf(
			"contract: target language %q does not match module language %q",
			string(target.Language),
			string(module.Language()),
		))
	}
	if target.Path != "" {
		if _, err := workspace.Resolve(target.Path); err != nil {
			violations = append(violations, fmt.Errorf(
				"contract: target path %q does not resolve inside the workspace: %w",
				target.Path,
				err,
			))
		}
	}
	if target.Metadata == nil {
		violations = append(violations, fmt.Errorf("contract: target %q has nil metadata", target.ID))
	}
	return violations
}

// checkDependencyPreparation verifies the module prepares the target's
// dependencies without changing the workspace.
func checkDependencyPreparation(
	ctx context.Context,
	module language.Module,
	workspace *language.Workspace,
	target language.Target,
) []error {
	violations := []error{}

	before, err := snapshotWorkspace(workspace)
	if err != nil {
		return []error{fmt.Errorf("contract: snapshot workspace: %w", err)}
	}
	if err := module.PrepareDependencies(ctx, workspace, target); err != nil {
		violations = append(violations, fmt.Errorf("contract: prepare dependencies: %w", err))
	}
	after, err := snapshotWorkspace(workspace)
	if err != nil {
		return append(violations, fmt.Errorf("contract: snapshot workspace: %w", err))
	}
	if !maps.Equal(before, after) {
		violations = append(violations, errors.New("contract: dependency preparation changed the workspace"))
	}
	return violations
}

// checkApplicability verifies the module evaluates the given condition and
// propagates its verdict and reason.
func checkApplicability(
	ctx context.Context,
	module language.Module,
	workspace *language.Workspace,
	target language.Target,
) []error {
	violations := []error{}

	var captured language.Facts
	appliesCondition := func(facts language.Facts) (bool, string) {
		captured = facts
		return true, ""
	}
	got, err := module.EvaluateApplicability(ctx, workspace, target, appliesCondition)
	if err != nil {
		violations = append(violations, fmt.Errorf("contract: evaluate applicability: %w", err))
	} else {
		if !got.Applicable {
			violations = append(violations, errors.New("contract: applicable condition reported as not applicable"))
		}
		if got.Reason != "" {
			violations = append(violations, fmt.Errorf(
				"contract: reason %q set for an applicable condition",
				got.Reason,
			))
		}
		if captured.Language != module.Language() {
			violations = append(violations, fmt.Errorf(
				"contract: condition facts language %q does not match module language %q",
				string(captured.Language),
				string(module.Language()),
			))
		}
		if captured.Files == nil {
			violations = append(violations, errors.New("contract: condition facts have no file view"))
		}
		if captured.Metadata == nil {
			violations = append(violations, errors.New("contract: condition facts have nil metadata"))
		}
	}

	notAppliesCondition := func(language.Facts) (bool, string) {
		return false, "kit-not-applicable"
	}
	got, err = module.EvaluateApplicability(ctx, workspace, target, notAppliesCondition)
	if err != nil {
		violations = append(violations, fmt.Errorf("contract: evaluate applicability: %w", err))
	} else {
		if got.Applicable {
			violations = append(violations, errors.New("contract: not-applicable condition reported as applicable"))
		}
		if got.Reason != "kit-not-applicable" {
			violations = append(violations, fmt.Errorf(
				"contract: condition reason not propagated: got %q, want %q",
				got.Reason,
				"kit-not-applicable",
			))
		}
	}
	return violations
}

// checkMutationValidation verifies the module invokes the defect check
// with a working, escape-rejecting workspace view, reflects its outcome in
// DefectPresent and classifies issues consistently with the mutation's
// files.
func checkMutationValidation(
	ctx context.Context,
	module language.Module,
	workspace *language.Workspace,
	target language.Target,
) []error {
	violations := []error{}

	const mutationFile = "contract_mutation.txt"
	const mutationContent = "contract mutation\n"
	if err := workspace.WriteFile(mutationFile, []byte(mutationContent), 0o600); err != nil {
		return []error{fmt.Errorf("contract: write mutation file: %w", err)}
	}

	invoked := false
	mutation := language.Mutation{
		Files: []string{mutationFile},
		DefectCheck: func(files fs.FS) error {
			invoked = true
			data, err := fs.ReadFile(files, mutationFile)
			if err != nil {
				return fmt.Errorf("contract: read mutation file through module view: %w", err)
			}
			if string(data) != mutationContent {
				return fmt.Errorf("contract: mutation file content %q, want %q", data, mutationContent)
			}
			if _, err := files.Open("../" + mutationFile); err == nil {
				return errors.New("contract: module view allowed an escaping path")
			}
			return nil
		},
	}

	result, err := module.ValidateMutation(ctx, workspace, target, mutation)
	if err != nil {
		violations = append(violations, fmt.Errorf("contract: validate mutation: %w", err))
		return violations
	}
	if !invoked {
		violations = append(violations, errors.New("contract: defect check was not invoked"))
	}
	if !result.DefectPresent {
		violations = append(violations, errors.New("contract: passing defect check reported as not present"))
	}
	violations = append(violations, checkIssueClassification(workspace, mutation.Files, result.Issues)...)

	mutation.DefectCheck = func(fs.FS) error {
		return errors.New("contract: defect missing")
	}
	result, err = module.ValidateMutation(ctx, workspace, target, mutation)
	if err != nil {
		violations = append(violations, fmt.Errorf("contract: validate mutation: %w", err))
		return violations
	}
	if result.DefectPresent {
		violations = append(violations, errors.New("contract: failing defect check reported as present"))
	}
	violations = append(violations, checkIssueClassification(workspace, mutation.Files, result.Issues)...)

	return violations
}

// checkIssueClassification verifies every reported issue references a
// path inside the workspace and is marked in the mutation's files exactly
// when its file belongs to the mutation.
func checkIssueClassification(
	workspace *language.Workspace,
	files []string,
	issues []language.ValidationIssue,
) []error {
	violations := []error{}

	for _, issue := range issues {
		if issue.File != "" {
			if _, err := workspace.Resolve(issue.File); err != nil {
				violations = append(violations, fmt.Errorf(
					"contract: issue file %q does not resolve inside the workspace: %w",
					issue.File,
					err,
				))
				continue
			}
		}
		expected := issue.File != "" && slices.Contains(files, issue.File)
		if issue.InMutationFiles != expected {
			violations = append(violations, fmt.Errorf(
				"contract: issue %q InMutationFiles = %t, want %t",
				issue.File,
				issue.InMutationFiles,
				expected,
			))
		}
	}
	return violations
}
