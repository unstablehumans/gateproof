package report

import (
	"fmt"
	"maps"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

// Terminal renders the report as locale-aware plain text. Statuses,
// verdicts, identifiers and contract values stay locale-independent; a nil
// translator falls back to message keys.
func (r Report) Terminal(translator *i18n.Translator, locale string) string {
	label := func(key string) string {
		if translator == nil {
			return key
		}
		return translator.Message(locale, key)
	}
	var b strings.Builder
	b.WriteString(label("report.title"))
	b.WriteString("\n")
	fmt.Fprintf(&b, "%s: %s\n", label("report.assessment"), r.AssessmentID)
	fmt.Fprintf(&b, "%s: %s\n", label("report.state"), r.State)
	if r.Err != "" {
		fmt.Fprintf(&b, "%s: %s\n", label("report.error"), r.Err)
	}
	fmt.Fprintf(&b, "%s: %v\n", label("report.duration"), r.Duration)
	fmt.Fprintf(&b, "%s: %s\n", label("report.revision"), r.Project.Revision)
	fmt.Fprintf(&b, "%s: %s (%s, %s)\n", label("report.target"), r.Target.ID, r.Target.Language, r.Target.Path)
	for _, key := range slices.Sorted(maps.Keys(r.Target.Metadata)) {
		fmt.Fprintf(&b, "  %s: %s\n", key, r.Target.Metadata[key])
	}

	b.WriteString("\n")
	b.WriteString(label("report.baseline"))
	b.WriteString("\n")
	for _, run := range r.Baseline {
		fmt.Fprintf(&b, "  %s: exit %d, findings %d", run.Name, run.ExitCode, run.Findings)
		if run.TimedOut {
			b.WriteString(", timed out")
		}
		if run.Err != "" {
			fmt.Fprintf(&b, " (%s)", run.Err)
		}
		b.WriteString("\n")
	}

	b.WriteString("\n")
	b.WriteString(label("report.scenarios"))
	b.WriteString("\n")
	escapes := []string{}
	for _, s := range r.Scenarios {
		fmt.Fprintf(&b, "  %s [%s] %s\n", s.ID, s.Severity, s.Verdict)
		if s.Reason != "" {
			fmt.Fprintf(&b, "    %s\n", s.Reason)
		}
		if s.Err != "" {
			fmt.Fprintf(&b, "    %s: %s\n", label("report.error"), s.Err)
		}
		for _, finding := range s.Evidence {
			fmt.Fprintf(&b, "    %s: %s:%d %s\n", label("report.evidence"), finding.File, finding.Line, finding.Rule)
		}
		if unblocked(s) {
			escapes = append(escapes, fmt.Sprintf("%s (%s)", s.ID, s.Verdict))
		}
	}
	if len(escapes) > 0 {
		fmt.Fprintf(&b, "\n%s: %s\n", label("report.escapes"), strings.Join(escapes, "; "))
		// The remediation guidance is the designed answer to an escaped
		// high or critical scenario.
		for _, s := range r.Scenarios {
			if unblocked(s) && s.Recommendations[locale] != "" {
				fmt.Fprintf(&b, "  %s: %s\n", s.ID, s.Recommendations[locale])
			}
		}
	}

	b.WriteString("\n")
	b.WriteString(label("report.metrics"))
	b.WriteString("\n")
	fmt.Fprintf(&b, "  evaluated: %d; blocked: %d; detected: %d; missed: %d\n",
		r.Metrics.Evaluated, r.Metrics.Blocked, r.Metrics.Detected, r.Metrics.Missed)
	fmt.Fprintf(&b, "  not applicable: %d; invalid: %d; inconclusive: %d; error: %d; timeout: %d; cancelled: %d\n",
		r.Metrics.NotApplicable, r.Metrics.Invalid, r.Metrics.Inconclusive, r.Metrics.Error, r.Metrics.Timeout, r.Metrics.Cancelled)
	fmt.Fprintf(&b, "  %s: %d\n", label("report.incomplete"), r.Metrics.Incomplete())
	rate(&b, label, "report.detection_rate", r.Metrics.Detection, r.Metrics.Blocked+r.Metrics.Detected, r.Metrics.Evaluated)
	rate(&b, label, "report.prevention_rate", r.Metrics.Prevention, r.Metrics.Blocked, r.Metrics.Evaluated)
	rate(&b, label, "report.miss_rate", r.Metrics.Miss, r.Metrics.Missed, r.Metrics.Evaluated)
	rate(&b, label, "report.escape_rate", r.Metrics.Escape, r.Metrics.Detected+r.Metrics.Missed, r.Metrics.Evaluated)
	rate(&b, label, "report.coverage_rate", r.Metrics.Coverage, r.Metrics.Evaluated, r.Metrics.Applicable)
	return b.String()
}

// unblocked reports whether the scenario escaped blocking while being high
// or critical severity: detected or missed without a blocking result.
func unblocked(s Scenario) bool {
	if s.Severity != domain.SeverityHigh && s.Severity != domain.SeverityCritical {
		return false
	}
	return s.Verdict == evaluator.VerdictDetected || s.Verdict == evaluator.VerdictMissed
}

// rate writes one rate line: a percentage with its absolute counts, or N/A
// when the denominator is zero.
func rate(b *strings.Builder, label func(string) string, key string, value evaluator.Rate, numerator, denominator int) {
	if !value.IsAvailable {
		fmt.Fprintf(b, "  %s: N/A (0/%d)\n", label(key), denominator)
		return
	}
	fmt.Fprintf(b, "  %s: %.0f%% (%d/%d)\n", label(key), value.Value*100, numerator, denominator)
}
