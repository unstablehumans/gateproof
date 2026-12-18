// Package language defines the language module contract, the
// containment-checked workspace file-access helpers, and the static
// language registry. Core engine packages depend only on this contract,
// never on concrete language modules.
package language

import (
	"context"
	"errors"
	"io/fs"
	"path"

	"github.com/unstablehumans/gateproof/internal/domain"
)

// Module is the contract every language module implements: identity,
// detection, toolchain preparation, dependency preparation, applicability
// evaluation and mutation validation. Operations are named in
// language-neutral terms so that implementing a new toolchain requires no
// contract changes: ValidateMutation runs the language's toolchain check,
// which is not necessarily a compiler. All operations receive the
// workspace and must keep file access inside it.
type Module interface {
	// Language returns the identifier of the supported language.
	Language() domain.LanguageID

	// DetectProjects returns candidate targets found in the workspace,
	// with generic key-value metadata.
	DetectProjects(ctx context.Context, workspace *Workspace) ([]Target, error)

	// PrepareToolchain prepares the language toolchain for the target and
	// returns generic toolchain facts.
	PrepareToolchain(ctx context.Context, workspace *Workspace, target Target) (Toolchain, error)

	// PrepareDependencies resolves the target's dependencies into
	// caller-resolved host caches so gate commands can run against them
	// without network access.
	PrepareDependencies(ctx context.Context, workspace *Workspace, target Target) error

	// EvaluateApplicability evaluates an implementation's applicability
	// condition against the target, collecting the language-specific facts
	// the condition needs.
	EvaluateApplicability(
		ctx context.Context,
		workspace *Workspace,
		target Target,
		condition ApplicabilityFunc,
	) (Applicability, error)

	// ValidateMutation validates that the injected defect is present and
	// that the toolchain reports no issues unrelated to the mutation.
	ValidateMutation(
		ctx context.Context,
		workspace *Workspace,
		target Target,
		mutation Mutation,
	) (ValidationResult, error)
}

// Target is a candidate project target detected in a workspace.
type Target struct {
	// ID identifies the target within the assessment.
	ID string
	// Language is the target's language.
	Language domain.LanguageID
	// Path is the target root relative to the workspace root.
	Path string
	// Metadata holds generic facts about the target, such as module
	// identifiers or toolchain versions. Keys are language-defined.
	Metadata map[string]string
}

// Toolchain describes a prepared language toolchain.
type Toolchain struct {
	// Metadata holds toolchain facts as generic key-value pairs.
	// Keys are language-defined, for example tool versions.
	Metadata map[string]string
}

// Facts carries the facts a language module collects about a target for
// applicability evaluation. Language-specific details travel as generic
// metadata keys, never as contract fields.
type Facts struct {
	// Language is the target's language.
	Language domain.LanguageID
	// Metadata holds generic target and toolchain facts.
	Metadata map[string]string
	// Files is a read-only view of the workspace.
	Files fs.FS
}

// ApplicabilityFunc is the applicability condition of a scenario
// implementation, evaluated with facts collected by the responsible
// language module. It returns whether the implementation applies and a
// machine-readable reason code when it does not.
type ApplicabilityFunc func(facts Facts) (applies bool, reason string)

// Applicability is the outcome of evaluating an applicability condition.
type Applicability struct {
	// Applicable reports whether the condition applies.
	Applicable bool
	// Reason is a machine-readable reason code, set when not applicable.
	Reason string
}

// Mutation is the validation context for an applied mutation: the files it
// added and the check verifying the injected defect is present.
type Mutation struct {
	// Files lists the paths added by the mutation, relative to the
	// workspace root.
	Files []string
	// DefectCheck verifies that the injected defect is present in the
	// mutated workspace.
	DefectCheck func(workspace fs.FS) error
}

// ValidationIssue is a toolchain issue found during mutation validation.
type ValidationIssue struct {
	// File is the issue location relative to the workspace root; empty
	// when the issue is not file-specific.
	File string
	// Message describes the issue.
	Message string
	// InMutationFiles reports whether the issue is located in a file
	// added by the mutation.
	InMutationFiles bool
}

// ValidationResult reports the outcome of mutation validation.
type ValidationResult struct {
	// Invalid marks a completed module check that rejects the mutation
	// independently of defect presence and issue locations.
	Invalid bool
	// DefectPresent reports whether the injected defect was verified
	// present after application.
	DefectPresent bool
	// Issues lists toolchain issues found during validation.
	Issues []ValidationIssue
}

// UnrelatedIssues returns the issues located outside the mutation's files.
func (r ValidationResult) UnrelatedIssues() []ValidationIssue {
	unrelated := []ValidationIssue{}
	for _, issue := range r.Issues {
		if !issue.InMutationFiles {
			unrelated = append(unrelated, issue)
		}
	}
	return unrelated
}

// DirectoryResolver optionally identifies the discovered project owning a directory.
// Candidates are indexed by canonical directory for this language only.
type DirectoryResolver interface {
	ResolveDirectory(context.Context, *Workspace, string, map[string]Target, func(string) bool) (string, error)
}

// ErrUncoveredBoundary means selection could conceal a nearer project.
var ErrUncoveredBoundary = errors.New("language: source scope may hide a project boundary")

// ProjectRoot returns the owning project directory, including "." for the repository root.
func (t Target) ProjectRoot() string {
	if owner := t.Metadata["project_root"]; owner != "" {
		return owner
	}
	return path.Clean(t.Path)
}

// ErrNoOwner is an explicit negative claim. All other resolver errors
// prevent another language from winning by default.
var ErrNoOwner = errors.New("language: no eligible project owner")

// ManifestProvider identifies the project manifest for a bound target.
type ManifestProvider interface {
	Manifest(Target) string
}
