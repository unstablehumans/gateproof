package report

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
)

const maxReportBytes = 64 << 20

var errSaved = errors.New("report: cannot read saved report")

// SavedReport is a read-only snapshot. For schema 2 we keep the validated
// document alongside the typed view to distinguish absent optional fields
// from explicit false, empty strings, zeroes and empty arrays.
type SavedReport struct {
	Report
	document json.RawMessage
}

// ReadFile validates a single, bounded local document. Neither filesystem
// nor JSON errors may disclose supplied paths, keys or content.
func ReadFile(path string) (SavedReport, error) {
	path = filepath.Clean(path)
	info, err := os.Lstat(path)
	if err != nil || !info.Mode().IsRegular() || info.Size() > maxReportBytes {
		return SavedReport{}, errSaved
	}
	return readSaved(path, info)
}

func readSaved(path string, info os.FileInfo) (SavedReport, error) {
	f, err := os.OpenFile(filepath.Clean(path), os.O_RDONLY|savedOpenFlags, 0)
	if err != nil {
		return SavedReport{}, errSaved
	}
	defer func() { _ = f.Close() }()
	opened, err := f.Stat()
	if err != nil || !opened.Mode().IsRegular() || !os.SameFile(info, opened) {
		return SavedReport{}, errSaved
	}
	var buf bytes.Buffer
	buf.Grow(int(info.Size()) + bytes.MinRead)
	if _, err := buf.ReadFrom(io.LimitReader(f, maxReportBytes+1)); err != nil || buf.Len() > maxReportBytes {
		return SavedReport{}, errSaved
	}
	var header struct {
		Version int `json:"schema_version"`
	}
	data := bytes.Trim(buf.Bytes(), " \r\n\t")
	if !utf8.Valid(data) || json.Unmarshal(data, &header) != nil || (header.Version != 1 && header.Version != SchemaVersion) {
		return SavedReport{}, errSaved
	}
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	var r Report
	if !validShape(d, "report", header.Version, 0) || json.Unmarshal(data, &r) != nil {
		return SavedReport{}, errSaved
	}
	if r.SchemaVersion == 1 {
		sanitizeLegacy(&r)
	}
	if !validReport(r) {
		return SavedReport{}, errSaved
	}
	saved := SavedReport{Report: r}
	if r.SchemaVersion == SchemaVersion {
		saved.document = data
	}
	return saved, nil
}

// WriteJSON re-encodes the verified schema 2 document with the usual JSON
// escaping. Schema 1 always uses the sanitized projection.
func (s SavedReport) WriteJSON(w io.Writer) error {
	if s.document == nil {
		return WriteJSON(w, s.Report)
	}
	data, err := json.Marshal(s.document)
	return writeDocument(w, data, err)
}

// WriteJSON checks the entire encoded size before committing any output.
func WriteJSON(w io.Writer, r Report) error {
	data, err := json.Marshal(r)
	if err == nil && r.SchemaVersion == 1 {
		data, err = legacyJSON(data)
	}
	return writeDocument(w, data, err)
}

func writeDocument(w io.Writer, data []byte, err error) error {
	if err != nil || len(data) > maxReportBytes {
		return errors.New("report: cannot encode report within size limit")
	}
	n, err := w.Write(data)
	if err == nil && n != len(data) {
		return io.ErrShortWrite
	}
	return err
}

// encoding/json alone accepts repeated and case-folded keys, nulls and
// absent zero-valued fields. Validate exact keys against each wire version.
type fields struct {
	required, optional, added string
}

const gateFields = "name executable exit_code duration successful blocking findings"
const gateOptions = "version timed_out termination error"

var objects = map[string]fields{
	"report":          {"schema_version assessment_id engine_version catalog_version state duration project target selection baseline scenarios metrics", "error", "environment limitations categories high_critical incomplete"},
	"environment":     {required: "mode os arch"},
	"project":         {required: "revision", added: "kind name"},
	"target":          {required: "id language path", optional: "metadata"},
	"selection":       {required: "profile locale format timeout output_bytes scenarios", added: "include exclude inventory gates"},
	"include":         {required: "ids categories"},
	"exclude":         {required: "ids categories"},
	"inventory":       {required: "id version category severity applicability", optional: "reason"},
	"definitions":     {required: "name executable scope adapter findings timeout success blocking"},
	"baseline":        {required: gateFields, optional: gateOptions},
	"gates":           {gateFields, gateOptions, "verdict"},
	"scenarios":       {"id version category severity description recommendations verdict gates evidence", "cwe reason validation error", "incomplete"},
	"description":     {required: "en ru"},
	"recommendations": {required: "en ru"},
	"validation":      {required: "defect_present", optional: "issues"},
	"issues":          {required: "message in_mutation_files", optional: "file"},
	"evidence":        {required: "file line rule message severity source", added: "gate_name"},
	"metrics":         {required: "evaluated blocked detected missed not_applicable invalid inconclusive error timeout cancelled applicable detection_rate prevention_rate miss_rate escape_rate coverage_rate", added: "selected unknown_applicability unstarted"},
	"categories":      {required: "category metrics"},
	"high_critical":   {required: "scenario_ids evaluated escape_rate"},
	"rate":            {required: "value available"},
	"threshold":       {required: "minimum_percent confirmed reason"},
}

func validShape(d *json.Decoder, name string, version, depth int) bool {
	token, err := d.Token()
	if err != nil || token == nil || depth > 12 {
		return false
	}
	switch token {
	case json.Delim('['):
		for d.More() {
			if !validShape(d, name, version, depth+1) {
				return false
			}
		}
	case json.Delim('{'):
		if strings.HasSuffix(name, "_rate") {
			name = "rate"
		}
		spec := objects[name]
		if version == SchemaVersion {
			spec.required += " " + spec.added
			switch name {
			case "report":
				spec.optional += " cleanup_failed threshold"
			case "metrics":
				spec.optional += " partial"
			}
		}
		required, optional := strings.Fields(spec.required), strings.Fields(spec.optional)
		seen := map[string]bool{}
		for d.More() {
			word, err := d.Token()
			key, ok := word.(string)
			if err != nil || !ok || seen[key] || name != "metadata" && !slices.Contains(required, key) && !slices.Contains(optional, key) {
				return false
			}
			seen[key] = true
			if name == "metadata" {
				key = "fact"
			}
			if name == "selection" && key == "gates" {
				key = "definitions"
			}
			if !validShape(d, key, version, depth+1) {
				return false
			}
		}
		for _, key := range required {
			if !seen[key] {
				return false
			}
		}
	default:
		if name == "minimum_percent" {
			_, ok := token.(json.Number)
			return ok
		}
		return true
	}
	_, err = d.Token()
	return err == nil
}

// Use only the typed projection for legacy output. Remove the fields added
// in schema 2 so that a zero value never implies a recorded measurement.
func legacyJSON(data []byte) ([]byte, error) {
	var doc map[string]any
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if err := d.Decode(&doc); err != nil {
		return nil, err
	}
	remove := func(name string, v any) {
		obj, _ := v.(map[string]any)
		for _, field := range strings.Fields(objects[name].added) {
			delete(obj, field)
		}
	}
	remove("report", doc)
	for _, name := range []string{"project", "selection", "metrics"} {
		remove(name, doc[name])
	}
	rows, _ := doc["scenarios"].([]any)
	for _, row := range rows {
		remove("scenarios", row)
	}
	return json.Marshal(doc)
}

func safeError(code string, gate bool) string {
	switch code {
	case "", "error", "timeout", "cancelled", "cleanup":
		return code
	case "overflow", "signal", "execution", "adapter", "findings":
		if gate {
			return code
		}
	}
	return "error"
}

func sanitizeLegacy(r *Report) {
	sanitizeRuns := func(runs []GateRun) {
		for i := range runs {
			g := &runs[i]
			g.Executable = program(g.Executable)
			g.Err = safeError(g.Err, true)
			g.Termination = safeError(g.Termination, true)
		}
	}
	r.Err = safeError(r.Err, false)
	r.Target.Metadata = publicFacts(r.Target.Metadata)
	sanitizeRuns(r.Baseline)
	for i := range r.Scenarios {
		s := &r.Scenarios[i]
		s.Err = safeError(s.Err, false)
		sanitizeRuns(s.Gates)
		for i := range s.Evidence {
			f := &s.Evidence[i]
			f.Rule, f.Source, f.Message = "", "", "matched"
			f.File = relative(f.File)
		}
		if s.Validation != nil {
			for i := range s.Validation.Issues {
				issue := &s.Validation.Issues[i]
				issue.File, issue.Message = relative(issue.File), "validation"
			}
		}
	}
}

func validReport(r Report) bool {
	sel := r.Selection
	if safeError(r.Err, false) != r.Err || r.AssessmentID == "" || r.CatalogVersion == "" || r.EngineVersion == "" || !r.State.IsTerminal() || r.Duration < 0 ||
		sel.Scenarios < 0 || sel.OutputBytes < 0 || sel.Timeout < 0 || !validMetrics(r.Metrics) ||
		!slices.Contains([]string{"", "standard", "extended", "custom"}, sel.Profile) ||
		!slices.Contains([]string{"", "ru", "en"}, sel.Locale) ||
		!slices.Contains([]string{"", "terminal", "json"}, sel.Format) ||
		r.Target.Language != "" && r.Target.Language.Validate() != nil || relative(r.Target.Path) != r.Target.Path {
		return false
	}
	var defs map[string]string
	if r.SchemaVersion == SchemaVersion {
		if !validSelection(r) || !maps.Equal(publicFacts(r.Target.Metadata), r.Target.Metadata) {
			return false
		}
		defs = map[string]string{}
		for _, g := range sel.Gates {
			if g.Name == "" || defs[g.Name] != "" || g.Executable == "" || program(g.Executable) != g.Executable || relative(g.Scope) != g.Scope ||
				g.Timeout <= 0 || g.Adapter == "" || !slices.Contains([]string{"stdout", "stderr", "both", "file"}, g.Findings) || !validCodes(g.Success) || !validCodes(g.Blocking) {
				return false
			}
			defs[g.Name] = g.Executable
		}
	}
	if _, ok := validRuns(r.Baseline, defs, false); !ok {
		return false
	}
	rows := map[string]bool{}
	for _, s := range r.Scenarios {
		if safeError(s.Err, false) != s.Err || s.ID == "" || s.Version == "" || rows[s.ID] || s.Severity == domain.SeverityUnknown {
			return false
		}
		rows[s.ID] = true
		runs, ok := validRuns(s.Gates, defs, true)
		if !ok {
			return false
		}
		matched := map[string]int{}
		for _, f := range s.Evidence {
			if f.Line < 0 {
				return false
			}
			if defs != nil {
				g, ok := runs[f.GateName]
				matched[f.GateName]++
				if !ok || matched[f.GateName] > g.Findings || g.Verdict != evaluator.VerdictDetected && g.Verdict != evaluator.VerdictBlocked ||
					f.Source != g.Executable || f.Message != "matched" || relative(f.File) != f.File {
					return false
				}
			}
		}
		for _, g := range runs {
			if (g.Verdict == evaluator.VerdictBlocked || g.Verdict == evaluator.VerdictDetected) && matched[g.Name] == 0 {
				return false
			}
		}
		if defs != nil && s.Validation != nil {
			for _, issue := range s.Validation.Issues {
				if issue.Message != "validation" || relative(issue.File) != issue.File {
					return false
				}
			}
		}
	}
	return true
}

func validSelection(r Report) bool {
	sel := r.Selection
	if !slices.Contains([]string{"", "local", "git"}, r.Project.Kind) || program(r.Project.Name) != r.Project.Name ||
		r.Environment.Mode != "native" || r.Environment.OS == "" || r.Environment.Arch == "" ||
		sel.Scenarios != len(sel.Inventory) || len(r.Scenarios) > sel.Scenarios || r.Metrics.Selected != sel.Scenarios ||
		r.HighCritical.Evaluated < 0 || !validRate(r.HighCritical.Rate) {
		return false
	}
	if len(r.Limitations) != 2 || !slices.Contains(r.Limitations, "command_only") || !slices.Contains(r.Limitations, "catalog_only") {
		return false
	}
	if t := r.Threshold; t != nil && (!ValidMinimum(t.Minimum.String()) || !slices.Contains([]string{"state", "no_results", "incomplete", "below", "confirmed"}, t.Reason)) {
		return false
	}
	ids := map[string]bool{}
	escapes := map[string]bool{}
	groups := map[domain.Category]bool{}
	for i, item := range sel.Inventory {
		if item.ID == "" || ids[item.ID] || item.Version == "" || item.Severity == domain.SeverityUnknown || !slices.Contains([]string{"yes", "no", "unknown"}, item.Applicability) {
			return false
		}
		ids[item.ID] = true
		groups[item.Category] = true
		if i < len(r.Scenarios) {
			s := r.Scenarios[i]
			if (s.Verdict == evaluator.VerdictDetected || s.Verdict == evaluator.VerdictMissed) && (s.Severity == domain.SeverityHigh || s.Severity == domain.SeverityCritical) {
				escapes[s.ID] = true
			}
			if s.ID != item.ID || s.Version != item.Version || s.Category != item.Category || s.Severity != item.Severity {
				return false
			}
		}
	}
	for _, c := range r.Categories {
		if !groups[c.Category] || !validMetrics(c.Metrics) {
			return false
		}
		delete(groups, c.Category)
	}
	for _, id := range r.HighCritical.IDs {
		if !escapes[id] {
			return false
		}
		delete(escapes, id)
	}
	return len(groups) == 0 && len(escapes) == 0
}

func validRuns(gates []GateRun, defs map[string]string, scenario bool) (map[string]GateRun, bool) {
	runs := map[string]GateRun{}
	for _, g := range gates {
		if _, ok := runs[g.Name]; ok || g.Name == "" || g.Executable == "" || g.Duration < 0 || g.Findings < 0 || defs != nil && defs[g.Name] != g.Executable {
			return nil, false
		}
		if safeError(g.Err, true) != g.Err || safeError(g.Termination, true) != g.Termination {
			return nil, false
		}
		if scenario && defs != nil {
			switch g.Verdict {
			case evaluator.VerdictBlocked, evaluator.VerdictDetected, evaluator.VerdictMissed, evaluator.VerdictCancelled, evaluator.VerdictTimeout, evaluator.VerdictError:
			default:
				return nil, false
			}
		}
		runs[g.Name] = g
	}
	return runs, true
}

func validCodes(codes []int) bool {
	return len(codes) > 0 && !slices.ContainsFunc(codes, func(code int) bool { return code < 0 || code > 255 })
}

func validMetrics(m Metrics) bool {
	return min(m.Selected, m.Unknown, m.Unstarted, m.Evaluated, m.Blocked, m.Detected, m.Missed, m.NotApplicable, m.Invalid, m.Inconclusive, m.Error, m.Timeout, m.Cancelled, m.Applicable, m.Partial) >= 0 &&
		validRate(m.Detection) && validRate(m.Prevention) && validRate(m.Miss) && validRate(m.Escape) && validRate(m.Coverage)
}

func validRate(rate evaluator.Rate) bool {
	return rate.Value >= 0 && rate.Value <= 1 && (rate.IsAvailable || rate.Value == 0)
}
