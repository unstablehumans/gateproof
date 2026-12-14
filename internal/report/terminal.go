package report

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"text/tabwriter"

	"github.com/rivo/uniseg"
	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

// Terminal renders only recorded facts. All external strings pass through
// SingleLine before reaching either a text line or a matrix cell.
func (r Report) Terminal(translator *i18n.Translator, locale string) string {
	return r.TerminalWithWidth(translator, locale, 0)
}

// TerminalWithWidth renders a styled report for a capable terminal. A missing
// or invalid width selects the original plain presentation.
func (r Report) TerminalWithWidth(translator *i18n.Translator, locale string, width int) string {
	text := func(key string) string {
		if translator == nil {
			return key
		}
		return translator.Message(locale, key)
	}
	t := terminal{locale: locale, message: text, width: width}
	if width > 0 {
		t.outcome(r)
		t.threshold(r.Threshold)
		t.headline(r.Metrics)
		t.escapes(r.Scenarios)
		t.matrix(r)
		t.b.WriteByte('\n')
	}
	t.header(r)
	t.section("baseline")
	for _, g := range r.Baseline {
		t.gate(g)
	}
	t.section("metrics")
	t.summary(r.Metrics, width <= 0)
	if r.SchemaVersion == SchemaVersion {
		t.rate(displayRate{
			key: "high", rate: r.HighCritical.Rate,
			num: len(r.HighCritical.IDs), den: strconv.Itoa(r.HighCritical.Evaluated),
		})
		for _, category := range r.Categories {
			fmt.Fprintf(&t.b, "\n%s\n", t.bold(category.Category.String()))
			t.summary(category.Metrics, true)
		}
	}
	if width <= 0 {
		t.threshold(r.Threshold)
		t.matrix(r)
	}
	if len(r.Scenarios) > 0 {
		t.section("scenarios")
		for _, s := range r.Scenarios {
			t.details(s)
		}
		if width <= 0 {
			t.escapes(r.Scenarios)
		}
	}
	fmt.Fprintf(&t.b, "\n%s\n%s\n", t.label("command_only"), t.label("catalog_only"))
	return t.b.String()
}

type terminal struct {
	b       strings.Builder
	width   int
	message func(string) string
	locale  string
}

func (t *terminal) label(key string) string { return i18n.SingleLine(t.message("report." + key)) }
func (t *terminal) section(key string)      { fmt.Fprintf(&t.b, "\n%s\n", t.bold(t.label(key))) }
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

func (t *terminal) threshold(v *Threshold) {
	if v == nil {
		return
	}
	if t.width <= 0 {
		t.b.WriteByte('\n')
	}
	fmt.Fprintf(
		&t.b,
		"%s: %s%% — %s\n",
		t.label("threshold"),
		i18n.SingleLine(v.Minimum.String()),
		t.bold(t.label("threshold."+v.Reason)),
	)
}

func (t *terminal) escapes(rows []Scenario) {
	escapes := []string{}
	for _, s := range rows {
		severe := s.Severity == domain.SeverityHigh || s.Severity == domain.SeverityCritical
		if severe && (s.Verdict == evaluator.VerdictDetected || s.Verdict == evaluator.VerdictMissed) {
			escapes = append(escapes, fmt.Sprintf("%s (%s)", i18n.SingleLine(s.ID), t.verdict(s.Verdict)))
		}
	}
	if len(escapes) > 0 {
		fmt.Fprintf(&t.b, "\n%s: %s\n", t.bold(t.label("escapes")), strings.Join(escapes, ", "))
	}
}

func (t *terminal) outcome(r Report) {
	fmt.Fprintf(&t.b, "%s: %s\n", t.label("state"), t.bold(r.State.String()))
	if r.Err != "" {
		t.value("error", t.cause(r.Err))
	}
	if r.CleanupFailed {
		fmt.Fprintln(&t.b, t.label("cleanup"))
	}
	if r.SchemaVersion == 1 {
		fmt.Fprintln(&t.b, t.label("legacy"))
	} else if r.Incomplete {
		fmt.Fprintln(&t.b, t.bold(t.label("partial")))
	} else if t.width > 0 {
		fmt.Fprintln(&t.b, t.label("complete"))
	}
}

func (t *terminal) header(r Report) {
	fmt.Fprintln(&t.b, t.bold(t.label("title")))
	t.value("assessment", r.AssessmentID)
	if t.width <= 0 {
		t.outcome(r)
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
	fmt.Fprintf(
		&t.b,
		"\n%s @%s [%s, %s] %s %s\n",
		t.bold(i18n.SingleLine(s.ID)),
		i18n.SingleLine(s.Version),
		s.Category,
		s.Severity,
		t.verdict(s.Verdict),
		i18n.SingleLine(s.CWE),
	)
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
	if len(r.Scenarios) == 0 {
		return
	}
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
	header := []matrixCell{{text: "ID"}}
	for _, name := range names {
		header = append(header, matrixCell{text: i18n.SingleLine(name)})
	}
	table := [][]matrixCell{header}
	for _, s := range r.Scenarios {
		cells := make(map[string]matrixCell, len(s.Gates))
		for _, g := range s.Gates {
			if _, duplicate := cells[g.Name]; duplicate {
				cells[g.Name] = t.cell(evaluator.VerdictUnknown)
			} else {
				cells[g.Name] = t.cell(g.Verdict)
			}
		}
		row := []matrixCell{{text: i18n.SingleLine(s.ID)}}
		for _, name := range names {
			cell, ok := cells[name]
			if !ok {
				cell.text = t.label("missing")
			}
			row = append(row, cell)
		}
		table = append(table, row)
	}
	if t.width > 0 {
		if !t.drawTable(table) {
			t.sparseMatrix(r.Scenarios, names)
		}
		return
	}
	w := tabwriter.NewWriter(&t.b, 0, 0, 2, ' ', 0)
	for _, row := range table {
		for i, c := range row {
			if i > 0 {
				_, _ = fmt.Fprint(w, "\t")
			}
			_, _ = fmt.Fprint(w, c.text)
		}
		_, _ = fmt.Fprintln(w)
	}
	_ = w.Flush()
}

type matrixCell struct {
	text    string
	verdict evaluator.Verdict
}

func (t *terminal) cell(v evaluator.Verdict) matrixCell {
	if v == evaluator.VerdictUnknown {
		return matrixCell{text: t.label("unavailable")}
	}
	return matrixCell{text: v.String(), verdict: v}
}

func (t *terminal) cellText(c matrixCell) string {
	if c.verdict != evaluator.VerdictUnknown {
		return t.verdict(c.verdict)
	}
	return c.text
}

// Numbered columns preserve effective order without repeating long labels.
func (t *terminal) sparseMatrix(rows []Scenario, names []string) {
	t.legend()
	columns := make(map[string]int, len(names))
	for i, name := range names {
		columns[name] = i + 1
		fmt.Fprintf(&t.b, "[%d] %s\n", i+1, i18n.SingleLine(name))
	}
	for _, s := range rows {
		id := i18n.SingleLine(s.ID)
		fmt.Fprint(&t.b, id)
		cells := make(map[int]matrixCell, len(s.Gates))
		used := uniseg.StringWidth(id)
		for _, g := range s.Gates {
			cells[columns[g.Name]] = t.cell(g.Verdict)
		}
		for index, i := range slices.Sorted(maps.Keys(cells)) {
			prefix := fmt.Sprintf("[%d] ", i)
			cell := cells[i]
			size := len(prefix) + uniseg.StringWidth(cell.text)
			sep := "  "
			// Keep the full scenario ID on its own line on narrow terminals.
			standaloneID := index == 0 && t.width <= 40
			if t.width > 0 && (used+len(sep)+size > t.width || standaloneID) {
				t.b.WriteByte('\n')
				used = 0
				sep = strings.Repeat(" ", min(4, max(0, t.width-size)))
			}
			fmt.Fprint(&t.b, sep, prefix, t.cellText(cell))
			used += len(sep) + size
		}
		t.b.WriteByte('\n')
	}
}

func (t *terminal) summary(m Metrics, allRates bool) {
	if m.Selected != 0 {
		fmt.Fprintf(
			&t.b,
			"  %s %d  %s %d  %s %d  %s %d\n",
			t.label("selected"), m.Selected,
			t.label("applicable"), m.Applicable,
			t.label("unknown"), m.Unknown,
			t.label("unstarted"), m.Unstarted,
		)
	}
	fmt.Fprintf(
		&t.b,
		"  %s %d  %s %d  %s %d  %s %d\n",
		t.label("evaluated"), m.Evaluated,
		t.verdict(evaluator.VerdictBlocked), m.Blocked,
		t.verdict(evaluator.VerdictDetected), m.Detected,
		t.verdict(evaluator.VerdictMissed), m.Missed,
	)
	fmt.Fprintf(
		&t.b,
		"  NOT_APPLICABLE %d  INVALID %d  INCONCLUSIVE %d  %s %d  TIMEOUT %d  CANCELLED %d\n",
		m.NotApplicable,
		m.Invalid,
		m.Inconclusive,
		t.verdict(evaluator.VerdictError),
		m.Error,
		m.Timeout,
		m.Cancelled,
	)
	fmt.Fprintf(&t.b, "  %s: %d\n", t.label("incomplete"), m.Incomplete())
	if allRates {
		t.rate(detection(m))
		t.rate(prevention(m))
	}
	t.rate(displayRate{key: "miss_rate", rate: m.Miss, num: m.Missed, den: strconv.Itoa(m.Evaluated)})
	t.rate(displayRate{key: "escape_rate", rate: m.Escape, num: m.Detected + m.Missed, den: strconv.Itoa(m.Evaluated)})
	if allRates {
		t.rate(coverage(m))
	}
}

type displayRate struct {
	key  string
	rate evaluator.Rate
	num  int
	den  string
}

func detection(m Metrics) displayRate {
	return displayRate{key: "detection_rate", rate: m.Detection, num: m.Blocked + m.Detected, den: strconv.Itoa(m.Evaluated)}
}

func prevention(m Metrics) displayRate {
	return displayRate{key: "prevention_rate", rate: m.Prevention, num: m.Blocked, den: strconv.Itoa(m.Evaluated)}
}

func coverage(m Metrics) displayRate {
	if m.Unknown > 0 {
		return displayRate{key: "coverage_rate", num: m.Evaluated, den: "?"}
	}
	return displayRate{key: "coverage_rate", rate: m.Coverage, num: m.Evaluated, den: strconv.Itoa(m.Applicable)}
}

func (r displayRate) text() string {
	pct := "N/A"
	if r.rate.IsAvailable {
		pct = fmt.Sprintf("%.0f%%", r.rate.Value*100)
	}
	return fmt.Sprintf("%s (%d/%s)", pct, r.num, r.den)
}

func (t *terminal) rate(r displayRate) {
	fmt.Fprintf(&t.b, "  %s: %s\n", t.label(r.key), r.text())
}
