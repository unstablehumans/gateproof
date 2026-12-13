// Package golang is the Go language module. The actual behavior — project
// detection, toolchain preparation, applicability evaluation and mutation
// validation — lands in roadmap change 02 (implement-project-and-
// configuration). This skeleton registers the language identifier and
// returns an explicit not-implemented error from every operation.
package golang

import (
	"context"
	"errors"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

// ErrNotImplemented is returned by every operation whose behavior lands
// in roadmap change 02.
var ErrNotImplemented = errors.New("golang: not implemented (lands in change 02)")

// Module implements language.Module for Go.
type Module struct{}

// Language returns the go identifier.
func (Module) Language() domain.LanguageID {
	return domain.LanguageID("go")
}

// DetectProjects returns ErrNotImplemented until change 02.
func (Module) DetectProjects(context.Context, *language.Workspace) ([]language.Target, error) {
	return nil, ErrNotImplemented
}

// PrepareToolchain returns ErrNotImplemented until change 02.
func (Module) PrepareToolchain(
	context.Context,
	*language.Workspace,
	language.Target,
) (language.Toolchain, error) {
	return language.Toolchain{}, ErrNotImplemented
}

// EvaluateApplicability returns ErrNotImplemented until change 02.
func (Module) EvaluateApplicability(
	context.Context,
	*language.Workspace,
	language.Target,
	language.ApplicabilityFunc,
) (language.Applicability, error) {
	return language.Applicability{}, ErrNotImplemented
}

// ValidateMutation returns ErrNotImplemented until change 02.
func (Module) ValidateMutation(
	context.Context,
	*language.Workspace,
	language.Target,
	language.Mutation,
) (language.ValidationResult, error) {
	return language.ValidationResult{}, ErrNotImplemented
}
