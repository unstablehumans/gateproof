// Package catalog owns the versioned, embedded scenario catalog: the
// scenario data model with load-time validation, the embedded loader and
// deterministic queries. Adding a scenario is data-only: core engine
// packages do not change.
package catalog

import (
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

// LocaleEnglish is the required default locale for localized scenario
// fields. Other locales, such as ru, are optional per scenario.
const LocaleEnglish = "en"

// LocalizedText carries text per locale, keyed by locale code such as
// "en" and "ru".
type LocalizedText map[string]string

// Scenario describes one defect injected during assessments. Applicability
// conditions travel on the scenario's implementations, because they depend
// on the target's language, toolchain and structure.
type Scenario struct {
	// ID is the stable scenario identifier, for example CRYPTO-001.
	ID string
	// Version is the scenario's own version.
	Version string
	// Description describes the defect, per locale.
	Description LocalizedText
	// Category is the defect category.
	Category domain.Category
	// Severity classifies the defect impact.
	Severity domain.Severity
	// Optional marks scenarios excluded from the standard selection
	// profile; the extended profile includes them. Optionality does not
	// cancel validation.
	Optional bool
	// CWE is the CWE identifier where applicable, empty otherwise.
	CWE string
	// Implementations lists the language implementations of the defect.
	Implementations []Implementation
	// Evidence specifies how normalized findings prove the defect.
	Evidence EvidenceSpec
	// Recommendations carries remediation guidance, per locale.
	Recommendations LocalizedText
	// Tests references the automated tests covering the scenario.
	Tests []string
}

// Implementation is one language implementation of a scenario: the files
// it adds, the applicability condition evaluated by the responsible
// language module, and nothing else. A language-agnostic implementation
// uses the reserved agnostic identifier.
type Implementation struct {
	// Language is the implementation's language; domain.LanguageAgnostic
	// marks the language-agnostic implementation.
	Language domain.LanguageID
	// Files are the add-only file templates, applied in order.
	Files []FileSpec
	// Applicability is the condition evaluated by the language module
	// responsible for the target's language. It is required.
	Applicability language.ApplicabilityFunc
}

// FileSpec is one file added by an implementation. Content is rendered
// deterministically by the mutation engine from the implementation and
// the target, never from timestamps or random values.
type FileSpec struct {
	// Path is the added file's path relative to the workspace root,
	// slash-separated.
	Path string
	// Content is the file content template.
	Content string
}

// Diagnostic describes a scanner message that identifies a built-in defect.
type Diagnostic struct {
	Tool, Code, Description string
	// ParentheticalDetail is an exact trailing explanation that a text
	// adapter can capture as a rule when the tool omits its own marker.
	ParentheticalDetail string
	// Label overrides the default public code label for codes shared by defects.
	Label string
}

// Prefix is the expected diagnostic text without an optional tool label.
func (d Diagnostic) Prefix() string { return d.Code + ": " + d.Description }

// EvidenceSpec specifies predicates over normalized findings that prove a
// scenario's injected defect. Matching is conservative: a finding that
// matches none of the declared predicates is not evidence. Exit codes are
// never evidence.
type EvidenceSpec struct {
	// Files lists workspace-relative file paths a matching finding may
	// reference.
	Files []string
	// Rules lists rule identifier patterns, where the tool provides
	// reliable rule identifiers.
	Rules []string
	// Messages lists message patterns, where rule identifiers are
	// unreliable.
	Messages []string
	// Diagnostics lists alternatives anchored at the start of scanner messages.
	Diagnostics []Diagnostic
	// PerGate overrides this specification per gate name.
	PerGate map[string]EvidenceSpec
}

// ImplementationFor selects the implementation for a target language:
// the language-specific implementation when present, otherwise the
// language-agnostic implementation, otherwise none. When none exists the
// scenario is not applicable for that target.
func (s Scenario) ImplementationFor(target domain.LanguageID) (Implementation, bool) {
	for _, implementation := range s.Implementations {
		if implementation.Language == target {
			return implementation, true
		}
	}
	for _, implementation := range s.Implementations {
		if implementation.Language.IsAgnostic() {
			return implementation, true
		}
	}
	return Implementation{}, false
}

// Validate checks a scenario set for load-time validity: every scenario
// must carry its required fields, implementation languages must be unique
// within a scenario with at most one language-agnostic implementation, and
// scenario identifiers must be unique in the set. Errors name the
// offending identifier or field.
func Validate(scenarios []Scenario) error {
	seen := make(map[string]struct{}, len(scenarios))
	for _, scenario := range scenarios {
		if err := scenario.validate(); err != nil {
			return err
		}
		if _, exists := seen[scenario.ID]; exists {
			return fmt.Errorf("catalog: duplicate scenario identifier %q", scenario.ID)
		}
		seen[scenario.ID] = struct{}{}
	}
	return nil
}

func (s Scenario) validate() error {
	if s.ID == "" {
		return fmt.Errorf("catalog: scenario missing field %q", "ID")
	}
	if s.Version == "" {
		return fmt.Errorf("catalog: scenario %q missing field %q", s.ID, "Version")
	}
	if err := validateLocalizedText(s.ID, "Description", s.Description); err != nil {
		return err
	}
	if s.Category == domain.CategoryUnknown {
		return fmt.Errorf("catalog: scenario %q missing field %q", s.ID, "Category")
	}
	if s.Severity == domain.SeverityUnknown {
		return fmt.Errorf("catalog: scenario %q missing field %q", s.ID, "Severity")
	}
	if len(s.Implementations) == 0 {
		return fmt.Errorf("catalog: scenario %q missing field %q", s.ID, "Implementations")
	}
	if !s.Evidence.hasPredicate() {
		return fmt.Errorf("catalog: scenario %q missing field %q", s.ID, "Evidence")
	}
	if err := s.validateEvidence(); err != nil {
		return err
	}
	if err := validateLocalizedText(s.ID, "Recommendations", s.Recommendations); err != nil {
		return err
	}
	if len(s.Tests) == 0 {
		return fmt.Errorf("catalog: scenario %q missing field %q", s.ID, "Tests")
	}
	return s.validateImplementations()
}

func validateLocalizedText(scenarioID, field string, text LocalizedText) error {
	if len(text) == 0 {
		return fmt.Errorf("catalog: scenario %q missing field %q", scenarioID, field)
	}
	if entry, ok := text[LocaleEnglish]; !ok || entry == "" {
		return fmt.Errorf(
			"catalog: scenario %q field %q missing locale %q",
			scenarioID,
			field,
			LocaleEnglish,
		)
	}
	return nil
}

// AnchoredEvidence returns the evidence specification with file predicates
// anchored at the selected target's root. Implementation and evidence paths
// are declared target-relative; an empty target root returns the
// specification unchanged.
func (s Scenario) AnchoredEvidence(targetPath string) EvidenceSpec {
	return anchorEvidence(s.Evidence, targetPath)
}

// anchorEvidence joins one specification's file predicates with the target
// root, recursing into per-gate overrides. Identity predicates are copied
// unchanged.
func anchorEvidence(spec EvidenceSpec, targetPath string) EvidenceSpec {
	anchored := EvidenceSpec{
		Files:       make([]string, len(spec.Files)),
		Rules:       spec.Rules,
		Messages:    spec.Messages,
		Diagnostics: spec.Diagnostics,
	}
	for i, file := range spec.Files {
		anchored.Files[i] = path.Join(targetPath, file)
	}
	if len(spec.PerGate) > 0 {
		anchored.PerGate = make(map[string]EvidenceSpec, len(spec.PerGate))
		for gate, override := range spec.PerGate {
			anchored.PerGate[gate] = anchorEvidence(override, targetPath)
		}
	}
	return anchored
}

func (e EvidenceSpec) hasPredicate() bool {
	return len(e.Files) > 0 || len(e.Rules) > 0 || len(e.Messages) > 0 || len(e.Diagnostics) > 0 || len(e.PerGate) > 0
}

// validateEvidence checks the scenario and its overrides in gate-name order.
func (s Scenario) validateEvidence() error {
	specs := []EvidenceSpec{s.Evidence}
	for _, gate := range slices.Sorted(maps.Keys(s.Evidence.PerGate)) {
		specs = append(specs, s.Evidence.PerGate[gate])
	}
	for _, spec := range specs {
		for _, d := range spec.Diagnostics {
			if strings.TrimSpace(d.Tool) == "" || strings.TrimSpace(d.Code) == "" || strings.TrimSpace(d.Description) == "" {
				return fmt.Errorf("catalog: scenario %q has incomplete diagnostic evidence", s.ID)
			}
		}
		for _, file := range spec.Files {
			if !fs.ValidPath(file) {
				return fmt.Errorf(
					"catalog: scenario %q field %q has an invalid path %q",
					s.ID,
					"evidence",
					file,
				)
			}
		}
	}
	return nil
}

func (s Scenario) validateImplementations() error {
	seenLanguages := make(map[domain.LanguageID]struct{}, len(s.Implementations))
	agnosticCount := 0
	for _, implementation := range s.Implementations {
		if err := implementation.validate(); err != nil {
			return fmt.Errorf("catalog: scenario %q: %w", s.ID, err)
		}
		if implementation.Language.IsAgnostic() {
			agnosticCount++
			continue
		}
		if _, exists := seenLanguages[implementation.Language]; exists {
			return fmt.Errorf(
				"catalog: scenario %q has multiple implementations for language %q",
				s.ID,
				string(implementation.Language),
			)
		}
		seenLanguages[implementation.Language] = struct{}{}
	}
	if agnosticCount > 1 {
		return fmt.Errorf(
			"catalog: scenario %q has multiple language-agnostic implementations, at most one is allowed",
			s.ID,
		)
	}
	return nil
}

func (i Implementation) validate() error {
	if err := i.Language.Validate(); err != nil {
		return fmt.Errorf("implementation: %w", err)
	}
	if len(i.Files) == 0 {
		return fmt.Errorf("implementation for %q missing field %q", string(i.Language), "Files")
	}
	if i.Applicability == nil {
		return fmt.Errorf("implementation for %q missing field %q", string(i.Language), "Applicability")
	}
	for _, file := range i.Files {
		if file.Path == "" {
			return fmt.Errorf("implementation for %q has a file with an empty path", string(i.Language))
		}
		if !fs.ValidPath(file.Path) {
			return fmt.Errorf(
				"implementation for %q file path %q is not a valid workspace-relative path",
				string(i.Language),
				file.Path,
			)
		}
		if file.Content == "" {
			return fmt.Errorf(
				"implementation for %q file %q has empty content",
				string(i.Language),
				file.Path,
			)
		}
	}
	return nil
}
