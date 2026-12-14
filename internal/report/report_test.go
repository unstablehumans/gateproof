package report_test

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/report"
)

// gateWithArguments returns the gate under test. The argument carries a
// synthetic secret to prove reports exclude gate arguments.
func gateWithArguments() gates.Gate {
	return gates.Gate{
		Name:  "lint",
		Scope: ".", Adapter: "text", Findings: gates.FindingsSource{Stream: "stdout"},
		Executable: "/approved/golangci-lint",
		Arguments:  []string{"run", "--token=gp-synthetic-secret-value"},
		Timeout:    time.Minute,
		Success:    gates.Criteria{ExitCodes: []int{0}},
		Blocking:   gates.Criteria{ExitCodes: []int{1}},
	}
}

func testResult() engine.Result {
	gate := gateWithArguments()
	baseline := gates.NewResult("lint", 0, "", "", 2*time.Second, nil)
	scenarioGate := gates.NewResult("lint", 1, "output", "", 3*time.Second, []gates.Finding{{
		File:    "project/internal/gateproof/crypto001/weak_hash.go",
		Line:    6,
		Rule:    "gosec",
		Message: "G501: blocklisted import",
		Source:  "/approved/golangci-lint",
	}})
	scenario := engine.ScenarioRun{
		Scenario: catalog.Scenario{
			ID:              "CRYPTO-001",
			Version:         "1.0.0",
			Category:        domain.CategoryCrypto,
			Severity:        domain.SeverityHigh,
			CWE:             "CWE-916",
			Description:     catalog.LocalizedText{"en": "weak hash", "ru": "слабый хэш"},
			Recommendations: catalog.LocalizedText{"en": "use argon2id", "ru": "используйте argon2id"},
			Evidence: catalog.EvidenceSpec{
				Files: []string{"internal/gateproof/crypto001/weak_hash.go"},
				Rules: []string{"gosec"},
			},
		},
		Verdict:    evaluator.VerdictBlocked,
		Validation: &language.ValidationResult{DefectPresent: true},
		GateRuns:   []evaluator.GateRun{{Gate: gate, Baseline: baseline, Result: scenarioGate}},
	}
	return engine.Result{
		State:    domain.StateCompleted,
		Revision: "snapshot-123",
		Settings: &config.Config{
			Selection: config.Selection{Profile: "standard"},
			Limits:    config.Limits{Timeout: 15 * time.Minute, OutputBytes: 1 << 20},
			Locale:    "ru",
			Format:    "terminal",
		},
		Target: language.Target{
			ID:       "go:project",
			Language: domain.LanguageID("go"),
			Path:     "project",
			Metadata: map[string]string{
				"module":  "example.org/app",
				"go":      "1.24",
				"version": "1.25.1",
			},
		},
		EffectiveGates: []gates.Gate{gate},
		Baseline:       []evaluator.GateRun{{Gate: gate, Result: baseline}},
		Scenarios:      []engine.ScenarioRun{scenario},
	}
}

func TestBuildCapturesAssessmentFacts(t *testing.T) {
	r := report.Build(testResult(), "assessment-1", 42*time.Second)

	if r.SchemaVersion != 2 {
		t.Errorf("schema version = %d, want 2", r.SchemaVersion)
	}
	if r.AssessmentID != "assessment-1" {
		t.Errorf("assessment id = %q, want assessment-1", r.AssessmentID)
	}
	if r.EngineVersion != domain.EngineVersion || r.CatalogVersion != domain.CatalogVersion {
		t.Errorf("versions = %q/%q", r.EngineVersion, r.CatalogVersion)
	}
	if r.State != domain.StateCompleted || r.Duration != 42*time.Second {
		t.Errorf("state/duration = %v/%v", r.State, r.Duration)
	}
	if r.Project.Revision != "snapshot-123" {
		t.Errorf("revision = %q, want snapshot-123", r.Project.Revision)
	}
	if r.Target.Language != domain.LanguageID("go") || r.Target.Path != "project" {
		t.Errorf("target = %+v", r.Target)
	}
	if r.Target.Metadata["module"] != "example.org/app" {
		t.Errorf("target module fact = %q", r.Target.Metadata["module"])
	}
	if r.Target.Metadata["go"] != "1.24" || r.Target.Metadata["version"] != "1.25.1" {
		t.Errorf("declared and verified Go versions must stay distinguishable: %v", r.Target.Metadata)
	}
	if r.Selection.Profile != "standard" || r.Selection.Locale != "ru" || r.Selection.Format != "terminal" {
		t.Errorf("selection = %+v", r.Selection)
	}
	if r.Selection.Timeout != 15*time.Minute || r.Selection.OutputBytes != 1<<20 {
		t.Errorf("limits = %+v", r.Selection)
	}

	if len(r.Baseline) != 1 {
		t.Fatalf("baseline = %+v, want one run", r.Baseline)
	}
	baseline := r.Baseline[0]
	if !baseline.Successful || baseline.Blocking || baseline.ExitCode != 0 || baseline.Findings != 0 {
		t.Errorf("baseline = %+v", baseline)
	}

	if len(r.Scenarios) != 1 {
		t.Fatalf("scenarios = %+v, want one", r.Scenarios)
	}
	s := r.Scenarios[0]
	if s.Verdict != evaluator.VerdictBlocked || s.Reason != "" {
		t.Errorf("verdict = %v/%q, want BLOCKED", s.Verdict, s.Reason)
	}
	if s.Description["en"] != "weak hash" || s.Recommendations["ru"] != "используйте argon2id" {
		t.Errorf("localized fields = %+v %+v", s.Description, s.Recommendations)
	}
	if s.Validation == nil || !s.Validation.DefectPresent || len(s.Validation.Issues) != 0 {
		t.Errorf("validation = %+v, want a present defect without issues", s.Validation)
	}
	if len(s.Gates) != 1 {
		t.Fatalf("scenario gates = %+v, want one", s.Gates)
	}
	gateRun := s.Gates[0]
	if gateRun.Successful || !gateRun.Blocking || gateRun.ExitCode != 1 {
		t.Errorf("scenario gate = %+v, want blocking exit 1", gateRun)
	}
	if len(s.Evidence) != 1 || s.Evidence[0].Rule != "gosec" {
		t.Errorf("evidence = %+v, want the gosec finding", s.Evidence)
	}

	if r.Metrics.Evaluated != 1 || r.Metrics.Blocked != 1 || r.Metrics.Applicable != 1 {
		t.Errorf("metrics = %+v", r.Metrics.Metrics)
	}
	if !r.Metrics.Detection.IsAvailable || r.Metrics.Detection.Value != 1 {
		t.Errorf("detection rate = %+v, want 1", r.Metrics.Detection)
	}
}

func TestBuildCountsIncompleteScenarios(t *testing.T) {
	result := testResult()
	verdicts := []evaluator.Verdict{
		evaluator.VerdictBlocked, evaluator.VerdictMissed, evaluator.VerdictNotApplicable,
		evaluator.VerdictError, evaluator.VerdictInvalid,
	}
	result.Scenarios = nil
	for i, verdict := range verdicts {
		one := testResult().Scenarios[0]
		one.Scenario.ID = fmt.Sprintf("CRYPTO-%03d", i+1)
		one.Verdict = verdict
		switch verdict {
		case evaluator.VerdictBlocked:
		// Keep the completed gate from the fixture.
		case evaluator.VerdictMissed:
			one.GateRuns[0].Result = gates.NewResult("lint", 0, "", "", time.Second, nil)
		default:
			one.GateRuns = nil
		}
		result.Scenarios = append(result.Scenarios, one)
	}

	r := report.Build(result, "id", time.Second)
	if r.Metrics.Evaluated != 2 || r.Metrics.Blocked != 1 || r.Metrics.Missed != 1 {
		t.Errorf("evaluated metrics = %+v", r.Metrics.Metrics)
	}
	if r.Metrics.NotApplicable != 1 || r.Metrics.Error != 1 || r.Metrics.Invalid != 1 {
		t.Errorf("incomplete counts = %+v", r.Metrics.Metrics)
	}
	if r.Metrics.Applicable != 4 {
		t.Errorf("applicable = %d, want 4 (selected minus not applicable)", r.Metrics.Applicable)
	}
	if r.Metrics.Incomplete() != 2 {
		t.Errorf("incomplete = %d, want 2", r.Metrics.Incomplete())
	}
	if !r.Metrics.Detection.IsAvailable || r.Metrics.Detection.Value != 0.5 {
		t.Errorf("detection rate = %+v, want 0.5", r.Metrics.Detection)
	}
}

func TestNewAssessmentIDIsUniqueUUIDv4(t *testing.T) {
	first, err := report.NewAssessmentID()
	if err != nil {
		t.Fatalf("NewAssessmentID failed: %v", err)
	}
	second, err := report.NewAssessmentID()
	if err != nil {
		t.Fatalf("NewAssessmentID failed: %v", err)
	}
	if first == second {
		t.Fatalf("assessment ids are not unique: %q", first)
	}
	if len(first) != 36 ||
		first[8] != '-' || first[13] != '-' || first[18] != '-' || first[23] != '-' {
		t.Fatalf("assessment id %q is not a formatted UUID", first)
	}
	if first[14] != '4' {
		t.Errorf("assessment id %q is not version 4", first)
	}
	switch first[19] {
	case '8', '9', 'a', 'b':
	default:
		t.Errorf("assessment id %q has no UUID v4 variant", first)
	}
}

func TestJSONRoundTrips(t *testing.T) {
	r := report.Build(testResult(), "assessment-json", time.Minute)

	data, err := json.Marshal(r)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	var back report.Report
	if err := json.Unmarshal(data, &back); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if !reflect.DeepEqual(r, back) {
		t.Errorf("round trip changed the report:\n want %+v\n got  %+v", r, back)
	}
}

func TestJSONContractValuesAreCanonical(t *testing.T) {
	result := testResult()
	failed := testResult().Scenarios[0]
	failed.Verdict = evaluator.VerdictError
	failed.GateRuns = nil
	result.Scenarios = append(result.Scenarios, failed)

	data, err := json.Marshal(report.Build(result, "id", time.Second))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, fragment := range []string{
		`"state":"COMPLETED"`,
		`"verdict":"BLOCKED"`,
		`"verdict":"ERROR"`,
		`"category":"CRYPTO"`,
		`"severity":"high"`,
	} {
		if !strings.Contains(string(data), fragment) {
			t.Errorf("JSON does not contain %s:\n%s", fragment, data)
		}
	}
}

func TestJSONExcludesGateArguments(t *testing.T) {
	data, err := json.Marshal(report.Build(testResult(), "id", time.Second))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	if strings.Contains(string(data), "gp-synthetic-secret-value") {
		t.Fatal("report JSON contains a gate argument value")
	}
}
