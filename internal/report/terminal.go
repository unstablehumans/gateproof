package report

import (
	"fmt"
	"maps"
	"slices"
	"strings"
	"text/tabwriter"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

// Terminal renders only recorded facts. All external strings pass through
// SingleLine before reaching either a text line or a matrix cell.
func (r Report) Terminal(translator *i18n.Translator, locale string) string {
	text := func(key string) string {
		if translator == nil {
			return key
		}
		return translator.Message(locale, key)
	}
	t := terminal{locale: locale, message: text}
	t.header(r)
	t.section("baseline")
	for _, g := range r.Baseline {
		t.gate(g)
	}
	t.section("metrics")
	t.summary(r.Metrics)
	if r.SchemaVersion == SchemaVersion {
		t.rate("high", r.HighCritical.Rate, len(r.HighCritical.IDs), r.HighCritical.Evaluated)
		for _, category := range r.Categories {
			fmt.Fprintf(&t.b, "\n%s\n", category.Category)
			t.summary(category.Metrics)
		}
	}
	if r.Threshold != nil {
		fmt.Fprintf(&t.b, "\n%s: %s%% — %s\n", t.label("threshold"), r.Threshold.Minimum, t.label("threshold."+r.Threshold.Reason))
	}
	if len(r.Scenarios) > 0 {
		t.matrix(r)
		t.section("scenarios")
		var escapes []string
		for _, s := range r.Scenarios {
			t.details(s)
			if (s.Severity == domain.SeverityHigh || s.Severity == domain.SeverityCritical) && (s.Verdict == evaluator.VerdictDetected || s.Verdict == evaluator.VerdictMissed) {
				escapes = append(escapes, fmt.Sprintf("%s (%s)", i18n.SingleLine(s.ID), s.Verdict))
			}
		}
		if len(escapes) > 0 {
			fmt.Fprintf(&t.b, "\n%s: %s\n", t.label("escapes"), strings.Join(escapes, ", "))
		}
	}
	fmt.Fprintf(&t.b, "\n%s\n%s\n", t.label("command_only"), t.label("catalog_only"))
	return t.b.String()
}

type terminal struct {
	b       strings.Builder
	message func(string) string
	locale  string
}

func (t *terminal) label(key string) string { return t.message("report." + key) }
func (t *terminal) section(key string)      { fmt.Fprintf(&t.b, "\n%s\n", t.label(key)) }
func (t *terminal) value(key string, v any) {
	fmt.Fprintf(&t.b, "%s: %s\n", t.label(key), i18n.SingleLine(fmt.Sprint(v)))
}
func (t *terminal) answer(ok bool) string {
	if ok {
		return t.label("yes")
	}
	return t.label("no")
}
func (t *terminal) localized(v catalog.LocalizedText) string {
	if v[t.locale] != "" {
		return i18n.SingleLine(v[t.locale])
	}
	return i18n.SingleLine(v[i18n.DefaultLocale])
}

func (t *terminal) header(r Report) {
	fmt.Fprintln(&t.b, t.label("title"))
	t.value("assessment", r.AssessmentID)
	t.value("state", r.State)
	if r.Err != "" {
		t.value("error", t.cause(r.Err))
	}
	if r.CleanupFailed {
		fmt.Fprintln(&t.b, t.label("cleanup"))
	}
	if r.SchemaVersion == 1 {
		fmt.Fprintln(&t.b, t.label("legacy"))
	} else if r.Incomplete {
		fmt.Fprintln(&t.b, t.label("partial"))
	}
	t.value("duration", r.Duration)
	t.value("schema", r.SchemaVersion)
	fmt.Fprintf(&t.b, "%s: %s   %s: %s\n", t.message("cli.version.engine"), i18n.SingleLine(r.EngineVersion), t.message("cli.version.catalog"), i18n.SingleLine(r.CatalogVersion))
	if r.Environment.Mode != "" {
		t.value("env", r.Environment.Mode+" "+r.Environment.OS+"/"+r.Environment.Arch)
	}
	if r.Project.Kind != "" {
		t.value("project", r.Project.Kind+" "+r.Project.Name)
	}
	if r.Project.Revision != "" {
		t.value("revision", r.Project.Revision)
	}
	if r.Target.ID != "" {
		path := r.Target.Path
		if path == "" {
			path = "."
		}
		t.value("target", fmt.Sprintf("%s (%s, %s)", r.Target.ID, r.Target.Language, path))
	}
	for _, k := range slices.Sorted(maps.Keys(r.Target.Metadata)) {
		fmt.Fprintf(&t.b, "  %s: %s\n", i18n.SingleLine(k), i18n.SingleLine(r.Target.Metadata[k]))
	}
	sel := r.Selection
	if sel.Profile == "" {
		return
	}
	t.section("settings")
	t.value("profile", sel.Profile+" / "+sel.Locale+" / "+sel.Format)
	t.value("limits", fmt.Sprintf("%v / %d B", sel.Timeout, sel.OutputBytes))
	t.filter("include", sel.Include)
	t.filter("exclude", sel.Exclude)
	t.value("selected", sel.Scenarios)
	for _, entry := range sel.Inventory {
		fmt.Fprintf(&t.b, "  %s @%s [%s, %s]  %s: %s", i18n.SingleLine(entry.ID), i18n.SingleLine(entry.Version), entry.Category, entry.Severity, t.label("applicable"), t.label(entry.Applicability))
		if entry.Reason != "" {
			fmt.Fprintf(&t.b, " (%s)", t.reason(entry.Reason))
		}
		t.b.WriteByte('\n')
	}
	for _, g := range sel.Gates {
		t.value("gate", fmt.Sprintf("%s (%s, %s, %s, %s, %v) %s %v / %s %v", g.Name, g.Executable, g.Scope, g.Adapter, g.Findings, g.Timeout, t.label("success"), g.Success, t.label("blocking"), g.Blocking))
	}
}
func (t *terminal) filter(key string, f Filter) {
	if len(f.Categories)+len(f.IDs) > 0 {
		t.value(key, fmt.Sprintf("%v %v", f.Categories, f.IDs))
	}
}
func (t *terminal) reason(code string) string {
	switch code {
	case "missing_otel_trace":
		return t.message("cli.catalog.missing_otel_trace")
	case "no_implementation":
		return t.label(code)
	default:
		return i18n.SingleLine(code)
	}
}

func (t *terminal) cause(code string) string {
	switch code {
	case "cleanup":
		return t.label("cleanup")
	case "error", "timeout", "cancelled", "overflow", "signal", "execution", "adapter", "findings", "validation":
		return t.label("cause." + code)
	default:
		return t.label("unavailable")
	}
}

func (t *terminal) gate(g GateRun) {
	fmt.Fprintf(&t.b, "  %s  %s %s  %v", i18n.SingleLine(g.Name), i18n.SingleLine(g.Executable), i18n.SingleLine(g.Version), g.Duration)
	if g.Err != "" || g.TimedOut || g.Termination != "" {
		cause := g.Termination
		if cause == "" {
			cause = g.Err
		}
		if g.TimedOut {
			cause = "timeout"
		}
		fmt.Fprintf(&t.b, "  %s: %s", t.label("error"), t.cause(cause))
	} else {
		fmt.Fprintf(&t.b, "  %s %d  %s %d  %s %s  %s %s", t.label("exit"), g.ExitCode, t.label("findings"), g.Findings, t.label("success"), t.answer(g.Successful), t.label("blocking"), t.answer(g.Blocking))
	}
	t.b.WriteByte('\n')
}

func (t *terminal) details(s Scenario) {
	fmt.Fprintf(&t.b, "\n%s @%s [%s, %s] %s %s\n", i18n.SingleLine(s.ID), i18n.SingleLine(s.Version), s.Category, s.Severity, s.Verdict, i18n.SingleLine(s.CWE))
	if s.Incomplete {
		fmt.Fprintln(&t.b, t.label("partial_row"))
	}
	fmt.Fprintln(&t.b, t.localized(s.Description))
	if s.Reason != "" {
		t.value("reason", t.reason(s.Reason))
	}
	if s.Err != "" {
		t.value("error", t.cause(s.Err))
	}
	if v := s.Validation; v != nil {
		t.value("validation", t.answer(v.DefectPresent))
		for _, issue := range v.Issues {
			t.value("issues", strings.TrimSpace(issue.File+" "+t.cause(issue.Message)))
		}
	}
	for _, g := range s.Gates {
		t.gate(g)
	}
	for _, f := range s.Evidence {
		name := f.GateName
		if name == "" {
			name = t.label("unavailable")
		}
		t.value("evidence", fmt.Sprintf("%s  %s:%d %s", name, f.File, f.Line, f.Rule))
	}
	t.value("guidance", t.localized(s.Recommendations))
}

func (t *terminal) matrix(r Report) {
	names := []string{}
	for _, g := range r.Selection.Gates {
		names = append(names, g.Name)
	}
	if r.SchemaVersion == 1 {
		seen := map[string]bool{}
		for _, s := range r.Scenarios {
			for _, g := range s.Gates {
				if !seen[g.Name] {
					seen[g.Name] = true
					names = append(names, g.Name)
				}
			}
		}
	}
	if len(names) == 0 {
		return
	}
	t.section("matrix")
	// Bound both the cross product and tabwriter padding for untrusted files.
	if len(names) > 4096/len(r.Scenarios) ||
		slices.ContainsFunc(names, func(name string) bool { return len(name) > 128 }) ||
		slices.ContainsFunc(r.Scenarios, func(s Scenario) bool { return len(s.ID) > 128 }) {
		t.sparseMatrix(r.Scenarios, names)
		return
	}
	w := tabwriter.NewWriter(&t.b, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprint(w, "ID")
	for _, name := range names {
		_, _ = fmt.Fprintf(w, "\t%s", i18n.SingleLine(name))
	}
	_, _ = fmt.Fprintln(w)
	for _, s := range r.Scenarios {
		cells := map[string]string{}
		for _, g := range s.Gates {
			if _, duplicate := cells[g.Name]; duplicate || g.Verdict == evaluator.VerdictUnknown {
				cells[g.Name] = t.label("unavailable")
			} else {
				cells[g.Name] = g.Verdict.String()
			}
		}
		_, _ = fmt.Fprint(w, i18n.SingleLine(s.ID))
		for _, name := range names {
			cell, ok := cells[name]
			if !ok {
				cell = t.label("missing")
			}
			_, _ = fmt.Fprintf(w, "\t%s", cell)
		}
		_, _ = fmt.Fprintln(w)
	}
	_ = w.Flush()
}

// Numbered columns preserve effective order without repeating long labels.
func (t *terminal) sparseMatrix(rows []Scenario, names []string) {
	fmt.Fprintln(&t.b, t.label("sparse"))
	columns := make(map[string]int, len(names))
	for i, name := range names {
		columns[name] = i + 1
		fmt.Fprintf(&t.b, "[%d] %s\n", i+1, i18n.SingleLine(name))
	}
	for _, s := range rows {
		fmt.Fprint(&t.b, i18n.SingleLine(s.ID))
		cells := make(map[int]string, len(s.Gates))
		for _, g := range s.Gates {
			v := g.Verdict.String()
			if g.Verdict == evaluator.VerdictUnknown {
				v = t.label("unavailable")
			}
			cells[columns[g.Name]] = v
		}
		for _, i := range slices.Sorted(maps.Keys(cells)) {
			fmt.Fprintf(&t.b, "  [%d] %s", i, cells[i])
		}
		t.b.WriteByte('\n')
	}
}

func (t *terminal) summary(m Metrics) {
	if m.Selected != 0 {
		fmt.Fprintf(&t.b, "  %s %d  %s %d  %s %d  %s %d\n", t.label("selected"), m.Selected, t.label("applicable"), m.Applicable, t.label("unknown"), m.Unknown, t.label("unstarted"), m.Unstarted)
	}
	fmt.Fprintf(&t.b, "  %s %d  BLOCKED %d  DETECTED %d  MISSED %d\n", t.label("evaluated"), m.Evaluated, m.Blocked, m.Detected, m.Missed)
	fmt.Fprintf(&t.b, "  NOT_APPLICABLE %d  INVALID %d  INCONCLUSIVE %d  ERROR %d  TIMEOUT %d  CANCELLED %d\n", m.NotApplicable, m.Invalid, m.Inconclusive, m.Error, m.Timeout, m.Cancelled)
	fmt.Fprintf(&t.b, "  %s: %d\n", t.label("incomplete"), m.Incomplete())
	t.rate("detection_rate", m.Detection, m.Blocked+m.Detected, m.Evaluated)
	t.rate("prevention_rate", m.Prevention, m.Blocked, m.Evaluated)
	t.rate("miss_rate", m.Miss, m.Missed, m.Evaluated)
	t.rate("escape_rate", m.Escape, m.Detected+m.Missed, m.Evaluated)
	if m.Unknown > 0 {
		fmt.Fprintf(&t.b, "  %s: N/A (%d/?)\n", t.label("coverage_rate"), m.Evaluated)
	} else {
		t.rate("coverage_rate", m.Coverage, m.Evaluated, m.Applicable)
	}
}
func (t *terminal) rate(key string, value evaluator.Rate, num, den int) {
	pct := "N/A"
	if value.IsAvailable {
		pct = fmt.Sprintf("%.0f%%", value.Value*100)
	}
	fmt.Fprintf(&t.b, "  %s: %s (%d/%d)\n", t.label(key), pct, num, den)
}
