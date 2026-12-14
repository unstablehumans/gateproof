// Package testlang provides a synthetic language module for architecture
// tests: it proves the core engine works with any language, without a real
// toolchain. A testlang project is a directory containing a
// testlang.project marker file whose first line is the project name.
package testlang

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

// ProjectMarker is the file that marks a directory as a testlang project.
const ProjectMarker = "testlang.project"

// Module implements language.Module for the synthetic testlang language.
type Module struct{}

// Language returns the testlang identifier.
func (Module) Language() domain.LanguageID {
	return domain.LanguageID("testlang")
}

// DetectProjects returns one target per directory containing a
// testlang.project marker file.
func (Module) DetectProjects(_ context.Context, workspace *language.Workspace) ([]language.Target, error) {
	targets := []language.Target{}
	err := fs.WalkDir(workspace.FS(), ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || d.Name() != ProjectMarker {
			return nil
		}
		name, readErr := readProjectName(workspace.FS(), p)
		if readErr != nil {
			return readErr
		}
		targets = append(targets, language.Target{
			ID:       name,
			Language: domain.LanguageID("testlang"),
			Path:     path.Dir(p),
			Metadata: map[string]string{"name": name},
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	return targets, nil
}

// PrepareToolchain returns synthetic toolchain facts; testlang needs no
// real toolchain.
func (Module) PrepareToolchain(
	_ context.Context,
	_ *language.Workspace,
	_ language.Target,
) (language.Toolchain, error) {
	return language.Toolchain{
		Metadata: map[string]string{"testlang": "synthetic"},
	}, nil
}

// PrepareDependencies resolves no dependencies; the synthetic language
// has none.
func (Module) PrepareDependencies(
	_ context.Context,
	_ *language.Workspace,
	_ language.Target,
) error {
	return nil
}

// EvaluateApplicability collects the target facts and lets the condition
// decide, propagating its verdict and reason.
func (Module) EvaluateApplicability(
	_ context.Context,
	workspace *language.Workspace,
	target language.Target,
	condition language.ApplicabilityFunc,
) (language.Applicability, error) {
	metadata := map[string]string{}
	for key, value := range target.Metadata {
		metadata[key] = value
	}
	facts := language.Facts{
		Language: target.Language,
		Metadata: metadata,
		Files:    workspace.FS(),
	}
	applies, reason := condition(facts)
	return language.Applicability{Applicable: applies, Reason: reason}, nil
}

// ValidateMutation invokes the defect check on the workspace view and runs
// the synthetic toolchain check: every mutated file must exist and be
// non-empty.
func (Module) ValidateMutation(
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

	issues := []language.ValidationIssue{}
	for _, file := range mutation.Files {
		data, err := fs.ReadFile(workspace.FS(), file)
		if err != nil {
			issues = append(issues, language.ValidationIssue{
				File:            file,
				Message:         fmt.Sprintf("read mutated file: %v", err),
				InMutationFiles: true,
			})
			continue
		}
		if len(data) == 0 {
			issues = append(issues, language.ValidationIssue{
				File:            file,
				Message:         "mutated file is empty",
				InMutationFiles: true,
			})
		}
	}

	return language.ValidationResult{
		DefectPresent: defectPresent,
		Issues:        issues,
	}, nil
}

// readProjectName reads the project name from a marker file: its first
// non-empty trimmed line.
func readProjectName(files fs.FS, marker string) (string, error) {
	data, err := fs.ReadFile(files, marker)
	if err != nil {
		return "", fmt.Errorf("testlang: read project marker: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		if name := strings.TrimSpace(line); name != "" {
			return name, nil
		}
	}
	return "", errors.New("testlang: project marker has no project name")
}
