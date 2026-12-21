// Package report builds the versioned assessment report shared by all
// interfaces and renders it as terminal text, JSON or HTML. The model carries no
// gate arguments: they never appear in any rendering.
package report

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"path"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/usage"
)

// SchemaVersion is the version of the report schema.
const SchemaVersion = 2

// Report is the outcome of one assessment: identity, facts, per-scenario
// results and metrics. It is locale-independent data; renderers apply the
// locale.
type Report struct {
	ResourceUsage  *usage.Peaks                `json:"resource_usage,omitempty"`
	Environment    Environment                 `json:"environment"`
	Limitations    []string                    `json:"limitations"`
	Categories     []evaluator.CategorySummary `json:"categories"`
	HighCritical   evaluator.Escapes           `json:"high_critical"`
	Incomplete     bool                        `json:"incomplete"`
	CleanupFailed  bool                        `json:"cleanup_failed,omitempty"`
	Threshold      *Threshold                  `json:"threshold,omitempty"`
	SchemaVersion  int                         `json:"schema_version"`
	AssessmentID   string                      `json:"assessment_id"`
	EngineVersion  string                      `json:"engine_version"`
	CatalogVersion string                      `json:"catalog_version"`
	State          domain.AssessmentState      `json:"state"`
	Err            string                      `json:"error,omitempty"`
	Duration       time.Duration               `json:"duration"`
	Project        Project                     `json:"project"`
	Target         Target                      `json:"target"`
	Selection      Selection                   `json:"selection"`
	Baseline       []GateRun                   `json:"baseline"`
	Scenarios      []Scenario                  `json:"scenarios"`
	Metrics        Metrics                     `json:"metrics"`
}

// Project identifies the assessed revision.
type Project struct {
	Kind     string `json:"kind"`
	Name     string `json:"name"`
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
	Include     Filter        `json:"include"`
	Exclude     Filter        `json:"exclude"`
	Inventory   []Item        `json:"inventory"`
	Gates       []Definition  `json:"gates"`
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
	Verdict     evaluator.Verdict `json:"verdict,omitempty"`
	Name        string            `json:"name"`
	Executable  string            `json:"executable"`
	ExitCode    int               `json:"exit_code"`
	Duration    time.Duration     `json:"duration"`
	Version     string            `json:"version,omitempty"`
	TimedOut    bool              `json:"timed_out,omitempty"`
	Termination string            `json:"termination,omitempty"`
	Successful  bool              `json:"successful"`
	Blocking    bool              `json:"blocking"`
	Findings    int               `json:"findings"`
	Err         string            `json:"error,omitempty"`
}

// Scenario summarizes one scenario run with its localized texts, verdict,
// validation outcome, gate runs and the evidence that matched.
type Scenario struct {
	Incomplete      bool                  `json:"incomplete"`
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
	Evidence        []Finding             `json:"evidence"`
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

type Metrics = evaluator.Summary

type Threshold struct {
	Minimum   json.Number `json:"minimum_percent"`
	Confirmed bool        `json:"confirmed"`
	Reason    string      `json:"reason"`
}

type Finding struct {
	gates.Finding
	GateName string `json:"gate_name,omitempty"`
}

type Environment struct {
	Mode string `json:"mode"`
	OS   string `json:"os"`
	Arch string `json:"arch"`
}

type Filter struct {
	IDs        []string          `json:"ids"`
	Categories []domain.Category `json:"categories"`
}

type Item struct {
	ID            string          `json:"id"`
	Version       string          `json:"version"`
	Category      domain.Category `json:"category"`
	Severity      domain.Severity `json:"severity"`
	Applicability string          `json:"applicability"`
	Reason        string          `json:"reason,omitempty"`
}

type Definition struct {
	Name       string        `json:"name"`
	Executable string        `json:"executable"`
	Scope      string        `json:"scope"`
	Adapter    string        `json:"adapter"`
	Findings   string        `json:"findings"`
	Timeout    time.Duration `json:"timeout"`
	Success    []int         `json:"success"`
	Blocking   []int         `json:"blocking"`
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

// Build projects engine facts without exposing command inputs or raw diagnostics.
func Build(result engine.Result, assessmentID string, duration time.Duration) Report {
	r := Report{
		SchemaVersion: SchemaVersion, AssessmentID: assessmentID, EngineVersion: domain.EngineVersion, CatalogVersion: domain.CatalogVersion,
		State: result.State, Err: errorCategory(result.Err), Duration: duration,
		CleanupFailed: errors.Is(result.Err, execution.ErrCleanup),
		Environment:   Environment{Mode: "native", OS: runtime.GOOS, Arch: runtime.GOARCH},
		Limitations:   []string{"command_only", "catalog_only"},
		Project:       Project{Revision: result.Revision},
		Target:        Target{ID: result.Target.ID, Language: result.Target.Language, Path: result.Target.Path, Metadata: publicFacts(result.Target.Metadata)},
		Baseline:      gateRuns(result.Baseline), Scenarios: scenarios(result),
		Selection: selection(result.Settings, result.EffectiveGates),
	}
	// An interrupt may carry a caller-defined (private) cancellation cause.
	// Keep it distinct from a secondary cleanup failure.
	switch result.State {
	case domain.StateCancelled:
		r.Err = "cancelled"
	case domain.StateTimeout:
		r.Err = "timeout"
	}
	entries := make([]evaluator.Entry, 0, len(result.Inventory))
	// Runs are keyed by scenario ID: parallel scheduling may leave holes,
	// so recorded runs are not necessarily a prefix of the selection.
	runByID := make(map[string]engine.ScenarioRun, len(result.Scenarios))
	for _, run := range result.Scenarios {
		runByID[run.Scenario.ID] = run
	}
	rowByID := make(map[string]Scenario, len(r.Scenarios))
	for _, row := range r.Scenarios {
		rowByID[row.ID] = row
	}
	add := func(sc catalog.Scenario, status, reason string) {
		r.Selection.Inventory = append(r.Selection.Inventory, Item{sc.ID, sc.Version, sc.Category, sc.Severity, status, reason})
		entry := evaluator.Entry{ID: sc.ID, Category: sc.Category, Severity: sc.Severity, Applicability: status}
		if run, ok := runByID[sc.ID]; ok {
			entry.Verdict = run.Verdict
			entry.Partial = rowByID[sc.ID].Incomplete && (entry.Verdict == evaluator.VerdictBlocked || entry.Verdict == evaluator.VerdictDetected || entry.Verdict == evaluator.VerdictMissed)
		}
		entries = append(entries, entry)
	}
	for _, selected := range result.Inventory {
		switch {
		case selected.Decision == nil:
			add(selected.Scenario, "unknown", "")
		case selected.Decision.Applicable:
			add(selected.Scenario, "yes", "")
		default:
			add(selected.Scenario, "no", selected.Decision.Reason)
		}
	}
	// Older callers may provide just the completed rows.
	if result.Inventory == nil {
		for _, run := range result.Scenarios {
			status := "yes"
			if run.Verdict == evaluator.VerdictNotApplicable {
				status = "no"
			}
			add(run.Scenario, status, run.Reason)
		}
	}
	r.Selection.Scenarios = len(entries)
	r.Metrics, r.Categories, r.HighCritical = evaluator.Summarize(entries)
	r.Incomplete = result.State != domain.StateCompleted || r.Metrics.Unknown > 0 || r.Metrics.Unstarted > 0 || slices.ContainsFunc(r.Scenarios, func(s Scenario) bool { return s.Incomplete })
	return r
}

func publicFacts(facts map[string]string) map[string]string {
	var out map[string]string
	for _, k := range []string{"module", "go", "version", "toolchain"} {
		if v := facts[k]; v != "" && domain.ValidPath(v) {
			if out == nil {
				out = map[string]string{}
			}
			out[k] = v
		}
	}
	return out
}

// BaseName strips both Unix and Windows directory prefixes from public labels.
func BaseName(name string) string {
	if name == "" {
		return ""
	}
	return path.Base(strings.ReplaceAll(name, "\\", "/"))
}

func selection(settings *config.Config, defs []gates.Gate) Selection {
	var c config.Config
	if settings != nil {
		c = *settings
	}
	filter := func(f config.Filter) Filter {
		return Filter{IDs: append([]string{}, f.IDs...), Categories: append([]domain.Category{}, f.Categories...)}
	}
	sel := Selection{Profile: c.Selection.Profile, Locale: c.Locale, Format: c.Format, Timeout: c.Limits.Timeout, OutputBytes: c.Limits.OutputBytes,
		Include: filter(c.Selection.Include), Exclude: filter(c.Selection.Exclude), Inventory: []Item{}, Gates: []Definition{}}
	for _, g := range defs {
		kind := g.Findings.Stream
		if g.Findings.File != "" {
			kind = "file"
		}
		sel.Gates = append(sel.Gates, Definition{g.Name, BaseName(g.Executable), g.Scope, g.Adapter, kind, g.Timeout, g.Success.ExitCodes, g.Blocking.ExitCodes})
	}
	return sel
}

// gateRuns summarizes baseline runs.
func gateRuns(runs []evaluator.GateRun) []GateRun {
	out := make([]GateRun, len(runs))
	for i, run := range runs {
		out[i] = summarize(run)
	}
	return out
}

func scenarios(result engine.Result) []Scenario {
	out := make([]Scenario, len(result.Scenarios))
	for i, run := range result.Scenarios {
		evidence := []Finding{}
		runs := make([]GateRun, 0, len(run.GateRuns))
		for _, gateRun := range run.GateRuns {
			if gateRun.Verdict == evaluator.VerdictUnknown {
				gateRun.Evaluate(run.Scenario.AnchoredEvidence(result.Target.Path))
			}
			runs = append(runs, summarize(gateRun))
			for _, match := range gateRun.Matches {
				match.Source = BaseName(gateRun.Gate.Executable)
				match.Message = "matched"
				match.Line = max(0, match.Line)
				if !domain.ValidPath(match.File) {
					match.File = ""
				}
				evidence = append(evidence, Finding{match, gateRun.Gate.Name})
			}
		}
		var validation *Validation
		if run.Validation != nil {
			var issues []ValidationIssue
			if len(run.Validation.Issues) > 0 {
				issues = make([]ValidationIssue, len(run.Validation.Issues))
				for j, issue := range run.Validation.Issues {
					issues[j] = ValidationIssue{
						File:            relative(issue.File),
						Message:         "validation",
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
			Gates:           runs,
			Incomplete:      evaluator.Incomplete(run.Verdict, run.GateRuns, len(result.EffectiveGates)),
			Evidence:        evidence,
			Err:             errorCategory(run.Err),
		}
		if run.Err != nil {
			switch run.Verdict {
			case evaluator.VerdictCancelled:
				out[i].Err = "cancelled"
			case evaluator.VerdictTimeout:
				out[i].Err = "timeout"
			}
		}
	}
	return out
}

// summarize condenses one gate run. Executable arguments are dropped;
// failures become content-free categories.
func summarize(run evaluator.GateRun) GateRun {
	result := run.Result
	out := GateRun{
		Name:       run.Gate.Name,
		Executable: BaseName(run.Gate.Executable), Verdict: run.Verdict,
		ExitCode:    result.ExitCode,
		Duration:    result.Duration,
		Version:     result.Version,
		TimedOut:    result.TimedOut,
		Termination: result.TerminationReason,
		Successful:  run.Gate.IsSuccessful(result),
		Blocking:    run.Gate.IsBlocking(result),
		Findings:    len(result.Findings),
	}
	if run.Verdict == evaluator.VerdictTimeout || errors.Is(result.Err, context.DeadlineExceeded) || errors.Is(result.Err, execution.ErrTimeout) {
		out.TimedOut = true
		out.Termination = "timeout"
	}
	if run.Verdict == evaluator.VerdictCancelled || errors.Is(result.Err, context.Canceled) {
		out.Termination = "cancelled"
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
	case errors.Is(err, execution.ErrCleanup):
		return "cleanup"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	default:
		return "error"
	}
}

func relative(file string) string {
	if domain.ValidPath(file) {
		return file
	}
	return ""
}
