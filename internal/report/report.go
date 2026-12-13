// Package report builds the versioned assessment report shared by all
// interfaces and renders it as terminal text or JSON. The model carries no
// gate arguments: they never appear in any rendering.
package report

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
)

// SchemaVersion is the version of the report schema.
const SchemaVersion = 1

// Report is the outcome of one assessment: identity, facts, per-scenario
// results and metrics. It is locale-independent data; renderers apply the
// locale.
type Report struct {
	SchemaVersion  int                    `json:"schema_version"`
	AssessmentID   string                 `json:"assessment_id"`
	EngineVersion  string                 `json:"engine_version"`
	CatalogVersion string                 `json:"catalog_version"`
	State          domain.AssessmentState `json:"state"`
	Err            string                 `json:"error,omitempty"`
	Duration       time.Duration          `json:"duration"`
	Project        Project                `json:"project"`
	Target         Target                 `json:"target"`
	Selection      Selection              `json:"selection"`
	Baseline       []GateRun              `json:"baseline"`
	Scenarios      []Scenario             `json:"scenarios"`
	Metrics        Metrics                `json:"metrics"`
}

// Project identifies the assessed revision.
type Project struct {
	Revision string `json:"revision"`
}

// Target summarizes the assessed target with its generic facts.
type Target struct {
	ID       string            `json:"id"`
	Language domain.LanguageID `json:"language"`
	Path     string            `json:"path"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Selection summarizes the effective settings. Gate arguments are excluded
// by construction.
type Selection struct {
	Profile     string        `json:"profile"`
	Locale      string        `json:"locale"`
	Format      string        `json:"format"`
	Timeout     time.Duration `json:"timeout"`
	OutputBytes int64         `json:"output_bytes"`
	Scenarios   int           `json:"scenarios"`
}

// GateRun summarizes one gate run. Err carries a content-free failure
// category, never captured output.
type GateRun struct {
	Name        string        `json:"name"`
	Executable  string        `json:"executable"`
	ExitCode    int           `json:"exit_code"`
	Duration    time.Duration `json:"duration"`
	Version     string        `json:"version,omitempty"`
	TimedOut    bool          `json:"timed_out,omitempty"`
	Termination string        `json:"termination,omitempty"`
	Successful  bool          `json:"successful"`
	Blocking    bool          `json:"blocking"`
	Findings    int           `json:"findings"`
	Err         string        `json:"error,omitempty"`
}

// Scenario summarizes one scenario run with its localized texts, verdict,
// validation outcome, gate runs and the evidence that matched.
type Scenario struct {
	ID              string                `json:"id"`
	Version         string                `json:"version"`
	Category        domain.Category       `json:"category"`
	Severity        domain.Severity       `json:"severity"`
	CWE             string                `json:"cwe,omitempty"`
	Description     catalog.LocalizedText `json:"description"`
	Recommendations catalog.LocalizedText `json:"recommendations"`
	Verdict         evaluator.Verdict     `json:"verdict"`
	Reason          string                `json:"reason,omitempty"`
	Validation      *Validation           `json:"validation,omitempty"`
	Gates           []GateRun             `json:"gates"`
	Evidence        []gates.Finding       `json:"evidence"`
	Err             string                `json:"error,omitempty"`
}

// Validation is the mutation validation outcome.
type Validation struct {
	DefectPresent bool              `json:"defect_present"`
	Issues        []ValidationIssue `json:"issues,omitempty"`
}

// ValidationIssue is one toolchain issue found during mutation validation.
type ValidationIssue struct {
	File            string `json:"file,omitempty"`
	Message         string `json:"message"`
	InMutationFiles bool   `json:"in_mutation_files"`
}

// Metrics embeds the evaluator's counts and carries the computed rates.
type Metrics struct {
	evaluator.Metrics
	Detection  evaluator.Rate `json:"detection_rate"`
	Prevention evaluator.Rate `json:"prevention_rate"`
	Miss       evaluator.Rate `json:"miss_rate"`
	Escape     evaluator.Rate `json:"escape_rate"`
	Coverage   evaluator.Rate `json:"coverage_rate"`
}

// NewAssessmentID returns a fresh UUID v4 assessment identifier.
func NewAssessmentID() (string, error) {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("report: generate assessment id: %w", err)
	}
	b[6] = (b[6] & 0x0f) | 0x40
	b[8] = (b[8] & 0x3f) | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16]), nil
}

// Build derives the report from an engine result. The caller supplies the
// assessment identity and the measured wall-clock duration. Applicable
// counts the started scenarios that received a verdict other than
// NOT_APPLICABLE; interrupted runs therefore undercount coverage, which the
// report makes visible through its state and completeness fields.
func Build(result engine.Result, assessmentID string, duration time.Duration) Report {
	verdicts := make([]evaluator.Verdict, len(result.Scenarios))
	notApplicable := 0
	for i, run := range result.Scenarios {
		verdicts[i] = run.Verdict
		if run.Verdict == evaluator.VerdictNotApplicable {
			notApplicable++
		}
	}
	metrics := evaluator.ComputeMetrics(verdicts, len(result.Scenarios)-notApplicable)

	return Report{
		SchemaVersion:  SchemaVersion,
		AssessmentID:   assessmentID,
		EngineVersion:  domain.EngineVersion,
		CatalogVersion: domain.CatalogVersion,
		State:          result.State,
		Err:            errorCategory(result.Err),
		Duration:       duration,
		Project:        Project{Revision: result.Revision},
		Target: Target{
			ID:       result.Target.ID,
			Language: result.Target.Language,
			Path:     result.Target.Path,
			Metadata: result.Target.Metadata,
		},
		Selection: selection(result.Settings, len(result.Scenarios)),
		Baseline:  gateRuns(result.Baseline),
		Scenarios: scenarios(result),
		Metrics: Metrics{
			Metrics:    metrics,
			Detection:  metrics.DetectionRate(),
			Prevention: metrics.PreventionRate(),
			Miss:       metrics.MissRate(),
			Escape:     metrics.EscapeRate(),
			Coverage:   metrics.ScenarioCoverage(),
		},
	}
}

// selection summarizes the effective settings without gate arguments.
func selection(settings *config.Config, scenarioCount int) Selection {
	if settings == nil {
		return Selection{Scenarios: scenarioCount}
	}
	return Selection{
		Profile:     settings.Selection.Profile,
		Locale:      settings.Locale,
		Format:      settings.Format,
		Timeout:     settings.Limits.Timeout,
		OutputBytes: settings.Limits.OutputBytes,
		Scenarios:   scenarioCount,
	}
}

// gateRuns summarizes baseline runs.
func gateRuns(runs []evaluator.GateRun) []GateRun {
	out := make([]GateRun, len(runs))
	for i, run := range runs {
		out[i] = summarize(run)
	}
	return out
}

// scenarios summarizes scenario runs, re-deriving the evidence that matched
// the anchored specification per gate run.
func scenarios(result engine.Result) []Scenario {
	spec := func(scenario catalog.Scenario) catalog.EvidenceSpec {
		return scenario.AnchoredEvidence(result.Target.Path)
	}
	out := make([]Scenario, len(result.Scenarios))
	for i, run := range result.Scenarios {
		evidence := []gates.Finding{}
		for _, gateRun := range run.GateRuns {
			evidence = append(evidence, evaluator.Evidence(spec(run.Scenario), gateRun.Baseline, gateRun.Result)...)
		}
		var validation *Validation
		if run.Validation != nil {
			var issues []ValidationIssue
			if len(run.Validation.Issues) > 0 {
				issues = make([]ValidationIssue, len(run.Validation.Issues))
				for j, issue := range run.Validation.Issues {
					issues[j] = ValidationIssue{
						File:            issue.File,
						Message:         issue.Message,
						InMutationFiles: issue.InMutationFiles,
					}
				}
			}
			validation = &Validation{DefectPresent: run.Validation.DefectPresent, Issues: issues}
		}
		out[i] = Scenario{
			ID:              run.Scenario.ID,
			Version:         run.Scenario.Version,
			Category:        run.Scenario.Category,
			Severity:        run.Scenario.Severity,
			CWE:             run.Scenario.CWE,
			Description:     run.Scenario.Description,
			Recommendations: run.Scenario.Recommendations,
			Verdict:         run.Verdict,
			Reason:          run.Reason,
			Validation:      validation,
			Gates:           gateRuns(run.GateRuns),
			Evidence:        evidence,
			Err:             errorCategory(run.Err),
		}
	}
	return out
}

// summarize condenses one gate run. Executable arguments are dropped;
// failures become content-free categories.
func summarize(run evaluator.GateRun) GateRun {
	result := run.Result
	out := GateRun{
		Name:        run.Gate.Name,
		Executable:  run.Gate.Executable,
		ExitCode:    result.ExitCode,
		Duration:    result.Duration,
		Version:     result.Version,
		TimedOut:    result.TimedOut,
		Termination: result.TerminationReason,
		Successful:  run.Gate.IsSuccessful(result),
		Blocking:    run.Gate.IsBlocking(result),
		Findings:    len(result.Findings),
	}
	if result.Err != nil {
		if out.Termination == "" {
			out.Termination = "error"
		}
		out.Err = out.Termination
	}
	return out
}

// errorCategory reduces an error to a content-free category so no captured
// output or argument ever reaches the report.
func errorCategory(err error) string {
	switch {
	case err == nil:
		return ""
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	case errors.Is(err, execution.ErrCleanup):
		return "cleanup"
	default:
		return "error"
	}
}
