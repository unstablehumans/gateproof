package catalog_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
)

func validScenario() catalog.Scenario {
	return catalog.Scenario{
		ID:          "CRYPTO-001",
		Version:     "1.0.0",
		Description: catalog.LocalizedText{"en": "Weak password hashing.", "ru": "Weak password hashing."},
		Category:    domain.CategoryCrypto,
		Severity:    domain.SeverityHigh,
		Implementations: []catalog.Implementation{{
			Language: domain.LanguageID("go"),
			Files: []catalog.FileSpec{{
				Path:    "crypto/weak_hash.go",
				Content: "package crypto\n",
			}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		}},
		Evidence: catalog.EvidenceSpec{
			Files:    []string{"crypto/weak_hash.go"},
			Rules:    []string{"G401"},
			Messages: []string{"weak cryptographic primitive"},
		},
		Recommendations: catalog.LocalizedText{"en": "Use Argon2id.", "ru": "Use Argon2id."},
		Tests:           []string{"TestCRYPTO001Valid", "TestCRYPTO001Defect"},
	}
}

func TestValidateAcceptsValidScenarios(t *testing.T) {
	first := validScenario()
	second := validScenario()
	second.ID = "CRYPTO-002"

	if err := catalog.Validate([]catalog.Scenario{first, second}); err != nil {
		t.Fatalf("Validate failed on valid scenarios: %v", err)
	}
}

func TestValidateRejectsDuplicateIdentifiers(t *testing.T) {
	scenarios := []catalog.Scenario{validScenario(), validScenario()}

	err := catalog.Validate(scenarios)
	if err == nil {
		t.Fatal("Validate accepted duplicate identifiers, want error")
	}
	for _, fragment := range []string{"duplicate", "CRYPTO-001"} {
		if !strings.Contains(err.Error(), fragment) {
			t.Errorf("error %q does not mention %q", err.Error(), fragment)
		}
	}
}

func TestValidateRejectsMissingRequiredFields(t *testing.T) {
	tests := []struct {
		name      string
		mutate    func(*catalog.Scenario)
		wantField string
	}{
		{
			name:      "missing ID",
			mutate:    func(s *catalog.Scenario) { s.ID = "" },
			wantField: "ID",
		},
		{
			name:      "missing version",
			mutate:    func(s *catalog.Scenario) { s.Version = "" },
			wantField: "Version",
		},
		{
			name:      "missing description",
			mutate:    func(s *catalog.Scenario) { s.Description = nil },
			wantField: "Description",
		},
		{
			name:      "description without english",
			mutate:    func(s *catalog.Scenario) { s.Description = catalog.LocalizedText{"ru": "Описание"} },
			wantField: "Description",
		},
		{
			name:      "description with empty english",
			mutate:    func(s *catalog.Scenario) { s.Description = catalog.LocalizedText{"en": ""} },
			wantField: "Description",
		},
		{
			name:      "missing category",
			mutate:    func(s *catalog.Scenario) { s.Category = domain.CategoryUnknown },
			wantField: "Category",
		},
		{
			name:      "missing severity",
			mutate:    func(s *catalog.Scenario) { s.Severity = domain.SeverityUnknown },
			wantField: "Severity",
		},
		{
			name:      "missing implementations",
			mutate:    func(s *catalog.Scenario) { s.Implementations = nil },
			wantField: "Implementations",
		},
		{
			name:      "missing evidence predicates",
			mutate:    func(s *catalog.Scenario) { s.Evidence = catalog.EvidenceSpec{} },
			wantField: "Evidence",
		},
		{
			name:      "missing recommendations",
			mutate:    func(s *catalog.Scenario) { s.Recommendations = nil },
			wantField: "Recommendations",
		},
		{
			name:      "missing recommendations english",
			mutate:    func(s *catalog.Scenario) { s.Recommendations = catalog.LocalizedText{"ru": "Рекомендация"} },
			wantField: "Recommendations",
		},
		{
			name:      "missing tests",
			mutate:    func(s *catalog.Scenario) { s.Tests = nil },
			wantField: "Tests",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scenario := validScenario()
			tt.mutate(&scenario)

			err := catalog.Validate([]catalog.Scenario{scenario})
			if err == nil {
				t.Fatalf("Validate accepted scenario with %s, want error naming field %q", tt.name, tt.wantField)
			}
			if !strings.Contains(err.Error(), tt.wantField) {
				t.Errorf("error %q does not name field %q", err.Error(), tt.wantField)
			}
		})
	}
}

func TestAnchoredEvidenceJoinsTargetRoot(t *testing.T) {
	scenario := validScenario()
	scenario.Evidence = catalog.EvidenceSpec{
		Files:    []string{"crypto/weak_hash.go"},
		Rules:    []string{"G401"},
		Messages: []string{"weak"},
		PerGate:  map[string]catalog.EvidenceSpec{"lint": {Files: []string{"crypto/other.go"}, Rules: []string{"other"}}},
	}

	anchored := scenario.AnchoredEvidence("services/api")
	if !slices.Equal(anchored.Files, []string{"services/api/crypto/weak_hash.go"}) {
		t.Errorf("anchored files = %v, want the target root joined", anchored.Files)
	}
	if !slices.Equal(anchored.Rules, scenario.Evidence.Rules) || !slices.Equal(anchored.Messages, scenario.Evidence.Messages) {
		t.Errorf("anchored identity predicates changed: %v %v", anchored.Rules, anchored.Messages)
	}
	override := anchored.PerGate["lint"]
	if !slices.Equal(override.Files, []string{"services/api/crypto/other.go"}) || !slices.Equal(override.Rules, []string{"other"}) {
		t.Errorf("per-gate override = %+v, want anchored files with unchanged identity", override)
	}

	root := scenario.AnchoredEvidence("")
	if !slices.Equal(root.Files, scenario.Evidence.Files) || len(root.PerGate) != 1 {
		t.Errorf("root anchoring changed the specification: %+v", root)
	}
}

func TestValidateRejectsInvalidEvidencePaths(t *testing.T) {
	tests := []struct {
		name       string
		files      []string
		perGate    map[string]catalog.EvidenceSpec
		wantString string
	}{
		{
			name:       "parent traversal",
			files:      []string{"../escape.go"},
			wantString: "evidence",
		},
		{
			name:       "absolute path",
			files:      []string{"/etc/passwd"},
			wantString: "evidence",
		},
		{
			name:  "per-gate override traversal",
			files: []string{"crypto/weak_hash.go"},
			perGate: map[string]catalog.EvidenceSpec{
				"lint": {Files: []string{"../escape.go"}},
			},
			wantString: "evidence",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scenario := validScenario()
			scenario.Evidence = catalog.EvidenceSpec{Files: tt.files, Rules: []string{"G401"}, PerGate: tt.perGate}

			err := catalog.Validate([]catalog.Scenario{scenario})
			if err == nil {
				t.Fatal("Validate accepted an invalid evidence path, want error")
			}
			for _, fragment := range []string{"CRYPTO-001", tt.wantString} {
				if !strings.Contains(err.Error(), fragment) {
					t.Errorf("error %q does not mention %q", err.Error(), fragment)
				}
			}
		})
	}
}

func TestValidateRejectsInvalidImplementations(t *testing.T) {
	tests := []struct {
		name       string
		mutate     func(*catalog.Scenario)
		wantString string
	}{
		{
			name: "invalid language",
			mutate: func(s *catalog.Scenario) {
				s.Implementations[0].Language = domain.LanguageID("Golang")
			},
			wantString: "language",
		},
		{
			name: "no files",
			mutate: func(s *catalog.Scenario) {
				s.Implementations[0].Files = nil
			},
			wantString: "Files",
		},
		{
			name: "empty file path",
			mutate: func(s *catalog.Scenario) {
				s.Implementations[0].Files[0].Path = ""
			},
			wantString: "path",
		},
		{
			name: "escaping file path",
			mutate: func(s *catalog.Scenario) {
				s.Implementations[0].Files[0].Path = "../escape.go"
			},
			wantString: "escape.go",
		},
		{
			name: "absolute file path",
			mutate: func(s *catalog.Scenario) {
				s.Implementations[0].Files[0].Path = "/etc/passwd"
			},
			wantString: "etc",
		},
		{
			name: "empty file content",
			mutate: func(s *catalog.Scenario) {
				s.Implementations[0].Files[0].Content = ""
			},
			wantString: "content",
		},
		{
			name: "nil applicability",
			mutate: func(s *catalog.Scenario) {
				s.Implementations[0].Applicability = nil
			},
			wantString: "Applicability",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scenario := validScenario()
			tt.mutate(&scenario)

			err := catalog.Validate([]catalog.Scenario{scenario})
			if err == nil {
				t.Fatalf("Validate accepted implementation with %s, want error", tt.name)
			}
			if !strings.Contains(err.Error(), tt.wantString) {
				t.Errorf("error %q does not mention %q", err.Error(), tt.wantString)
			}
		})
	}
}

func TestValidateRejectsMultipleAgnosticImplementations(t *testing.T) {
	scenario := validScenario()
	scenario.Implementations = []catalog.Implementation{
		{
			Language:      domain.LanguageAgnostic,
			Files:         []catalog.FileSpec{{Path: "agnostic/defect.md", Content: "defect\n"}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		},
		{
			Language:      domain.LanguageAgnostic,
			Files:         []catalog.FileSpec{{Path: "agnostic/defect2.md", Content: "defect\n"}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		},
	}

	err := catalog.Validate([]catalog.Scenario{scenario})
	if err == nil {
		t.Fatal("Validate accepted two agnostic implementations, want error")
	}
	if !strings.Contains(err.Error(), "language-agnostic") {
		t.Errorf("error %q does not mention language-agnostic", err.Error())
	}
}

func TestValidateAcceptsSingleAgnosticImplementation(t *testing.T) {
	scenario := validScenario()
	scenario.Implementations = []catalog.Implementation{
		{
			Language:      domain.LanguageAgnostic,
			Files:         []catalog.FileSpec{{Path: "agnostic/defect.md", Content: "defect\n"}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		},
	}

	if err := catalog.Validate([]catalog.Scenario{scenario}); err != nil {
		t.Fatalf("Validate rejected a single agnostic implementation: %v", err)
	}
}

func TestImplementationForPrefersLanguageSpecific(t *testing.T) {
	scenario := validScenario()
	scenario.Implementations = append(
		scenario.Implementations,
		catalog.Implementation{
			Language:      domain.LanguageAgnostic,
			Files:         []catalog.FileSpec{{Path: "agnostic/defect.md", Content: "defect\n"}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		},
	)

	got, ok := scenario.ImplementationFor(domain.LanguageID("go"))
	if !ok {
		t.Fatal("ImplementationFor(go) not found, want the language-specific implementation")
	}
	if got.Language != domain.LanguageID("go") {
		t.Errorf("ImplementationFor(go) returned language %q, want go", string(got.Language))
	}
}

func TestImplementationForFallsBackToAgnostic(t *testing.T) {
	scenario := validScenario()
	scenario.Implementations = []catalog.Implementation{
		{
			Language:      domain.LanguageID("javascript"),
			Files:         []catalog.FileSpec{{Path: "js/defect.js", Content: "defect\n"}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		},
		{
			Language:      domain.LanguageAgnostic,
			Files:         []catalog.FileSpec{{Path: "agnostic/defect.md", Content: "defect\n"}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		},
	}

	got, ok := scenario.ImplementationFor(domain.LanguageID("go"))
	if !ok {
		t.Fatal("ImplementationFor(go) not found, want the agnostic fallback")
	}
	if !got.Language.IsAgnostic() {
		t.Errorf("ImplementationFor(go) returned language %q, want agnostic", string(got.Language))
	}
}

func TestImplementationForReturnsNoneWhenUnavailable(t *testing.T) {
	scenario := validScenario() // only a go implementation

	got, ok := scenario.ImplementationFor(domain.LanguageID("javascript"))
	if ok {
		t.Fatalf("ImplementationFor(javascript) found language %q, want none", string(got.Language))
	}
}

func TestValidateRejectsDuplicateImplementationLanguages(t *testing.T) {
	scenario := validScenario()
	scenario.Implementations = append(
		scenario.Implementations,
		catalog.Implementation{
			Language:      domain.LanguageID("go"),
			Files:         []catalog.FileSpec{{Path: "crypto/weak_hash2.go", Content: "package crypto\n"}},
			Applicability: func(language.Facts) (bool, string) { return true, "" },
		},
	)

	err := catalog.Validate([]catalog.Scenario{scenario})
	if err == nil {
		t.Fatal("Validate accepted duplicate language implementations, want error")
	}
	if !strings.Contains(err.Error(), "go") {
		t.Errorf("error %q does not mention the language", err.Error())
	}
}

func TestDiagnosticEvidence(t *testing.T) {
	s := validScenario()
	good := catalog.Diagnostic{Tool: "scanner", Code: "A1", Description: "defect"}
	s.Evidence = catalog.EvidenceSpec{Diagnostics: []catalog.Diagnostic{good}}
	if err := catalog.Validate([]catalog.Scenario{s}); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []catalog.Diagnostic{
		{Tool: "scanner", Code: "A1"}, {Tool: "scanner", Description: "defect"}, {Code: "A1", Description: "defect"},
	} {
		s.Evidence.PerGate = map[string]catalog.EvidenceSpec{"lint": {Diagnostics: []catalog.Diagnostic{bad}}}
		if catalog.Validate([]catalog.Scenario{s}) == nil {
			t.Errorf("accepted %+v", bad)
		}
	}
}
