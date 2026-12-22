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
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/evaluator"
)

const maxReportBytes = 64 << 20

var errSaved = errors.New("report: cannot read saved report")

// SavedReport retains only the typed projection and fields whose presence
// or exact decimal representation would otherwise be lost on encoding.
type SavedReport struct {
	Report
	extras []savedField
}

type savedField struct {
	path  []string
	value any // A typed zero value or a range-checked json.Number.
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
	d := shapeDecoder{Decoder: json.NewDecoder(bytes.NewReader(data)), version: header.Version}
	d.UseNumber()
	var r Report
	if !d.validShape("report", false) || json.Unmarshal(data, &r) != nil {
		return SavedReport{}, errSaved
	}
	if r.SchemaVersion == 1 {
		sanitizeLegacy(&r)
	}
	if !validReport(r) {
		return SavedReport{}, errSaved
	}
	return SavedReport{Report: r, extras: d.extras}, nil
}

// WriteJSON always starts from the typed report. Only explicit optional
// zeroes and exact rates can supplement that projection.
func (s SavedReport) WriteJSON(w io.Writer) error {
	if len(s.extras) == 0 {
		return WriteJSON(w, s.Report)
	}
	data, err := json.Marshal(s.Report)
	if err != nil {
		return errSaved
	}
	doc, err := projectedObject(data)
	if err != nil {
		return errSaved
	}
	for _, field := range s.extras {
		if !field.restore(doc) {
			return errSaved
		}
	}
	data, err = json.Marshal(doc)
	return writeDocument(w, data, err)
}

func (field savedField) restore(node any) bool {
	for _, step := range field.path[:len(field.path)-1] {
		switch v := node.(type) {
		case map[string]any:
			node = v[step]
		case []any:
			index, err := strconv.Atoi(step)
			if err != nil || index < 0 || index >= len(v) {
				return false
			}
			node = v[index]
		default:
			return false
		}
	}
	obj, ok := node.(map[string]any)
	if !ok {
		return false
	}
	obj[field.path[len(field.path)-1]] = field.value
	return true
}

// WriteJSON checks the entire encoded size before committing any output.
func WriteJSON(w io.Writer, r Report) error {
	data, err := MarshalJSONDocument(r)
	return writeDocument(w, data, err)
}

// MarshalJSONDocument builds the bounded JSON shared by CLI, HTML and Web.
// Preserve the assessment if only the resource extension exceeds the limit.
func MarshalJSONDocument(r Report) ([]byte, error) {
	return marshalDocument(r, maxReportBytes)
}

func marshalDocument(r Report, limit int) ([]byte, error) {
	if r.ResourceUsage != nil && (r.SchemaVersion != SchemaVersion || !r.ResourceUsage.Valid()) {
		return nil, errors.New("report: invalid resource usage")
	}
	data, err := json.Marshal(r)
	if err == nil && r.SchemaVersion == 1 {
		data, err = legacyJSON(data)
	}
	if err == nil && len(data) > limit && r.ResourceUsage != nil && r.ResourceUsage.Disk.PeakBreakdown != nil {
		// Keep the observed peak and coverage without mutating the caller's snapshot.
		peaks := *r.ResourceUsage
		peaks.Disk.PeakBreakdown = nil
		r.ResourceUsage = &peaks
		data, err = json.Marshal(r)
	}
	if err == nil && len(data) > limit && r.ResourceUsage != nil {
		r.ResourceUsage = nil
		data, err = json.Marshal(r)
	}
	if err != nil || len(data) > limit {
		return nil, errEncode
	}
	return data, nil
}

var errEncode = errors.New("report: cannot encode report within size limit")

func writeDocument(w io.Writer, data []byte, err error) error {
	if err != nil || len(data) > maxReportBytes {
		return errEncode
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
	"resource_usage":  {required: "memory disk"},
	"memory":          {required: "coverage", optional: "peak_bytes"},
	"disk":            {required: "coverage", optional: "peak_bytes peak_breakdown"},
	"peak_breakdown":  {required: "acquisition_bytes snapshot_bytes workspace_bytes dependency_cache_bytes build_cache_bytes temporary_bytes other_bytes"},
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

type shapeDecoder struct {
	*json.Decoder
	version int
	path    []string
	extras  []savedField
}

func (d *shapeDecoder) retain(value any) {
	if d.version == SchemaVersion {
		d.extras = append(d.extras, savedField{slices.Clone(d.path), value})
	}
}

func (d *shapeDecoder) child(key, name string, optional bool) bool {
	d.path = append(d.path, key)
	ok := d.validShape(name, optional)
	d.path = d.path[:len(d.path)-1]
	return ok
}

func (d *shapeDecoder) validShape(name string, optional bool) bool {
	token, err := d.Token()
	if err != nil || token == nil || len(d.path) > 12 {
		return false
	}
	switch token {
	case json.Delim('['):
		if optional && name == "issues" && !d.More() {
			d.retain([]ValidationIssue{})
		}
		for i := 0; d.More(); i++ {
			if !d.child(strconv.Itoa(i), name, false) {
				return false
			}
		}
	case json.Delim('{'):
		if optional && name == "metadata" && !d.More() {
			d.retain(map[string]string{})
		}
		if !d.validObject(name) {
			return false
		}
	default:
		if name == "minimum_percent" {
			_, ok := token.(json.Number)
			return ok
		}
		if optional && name != "peak_bytes" {
			switch token {
			case false:
				d.retain(false)
			case "":
				d.retain("")
			case json.Number("0"), json.Number("-0"):
				d.retain(0)
			}
		}
		return true
	}
	_, err = d.Token()
	return err == nil
}

func (d *shapeDecoder) validObject(name string) bool {
	if strings.HasSuffix(name, "_rate") {
		name = "rate"
	}
	spec := objects[name]
	if d.version == SchemaVersion {
		spec.required += " " + spec.added
		switch name {
		case "report":
			spec.optional += " cleanup_failed threshold resource_usage"
		case "metrics":
			spec.optional += " partial"
		}
	}
	required, optional := strings.Fields(spec.required), strings.Fields(spec.optional)
	seen := map[string]bool{}
	var value json.Number
	var available bool
	for d.More() {
		word, err := d.Token()
		key, ok := word.(string)
		opt := slices.Contains(optional, key)
		if err != nil || !ok || seen[key] || name != "metadata" && !slices.Contains(required, key) && !opt {
			return false
		}
		seen[key] = true
		child := key
		switch {
		case name == "rate":
			t, err := d.Token()
			if key == "available" {
				available, ok = t.(bool)
			} else {
				value, ok = t.(json.Number)
			}
			if err != nil || !ok {
				return false
			}
			continue
		case name == "metadata":
			child = "fact"
		case name == "selection" && key == "gates":
			child = "definitions"
		}
		if !d.child(key, child, opt) {
			return false
		}
	}
	for _, key := range required {
		if !seen[key] {
			return false
		}
	}
	return name != "rate" || d.validRate(value, available)
}

func (d *shapeDecoder) validRate(value json.Number, available bool) bool {
	if !exactRate(value, available) {
		return false
	}
	f, err := value.Float64()
	if err != nil {
		return false
	}
	rounded, err := json.Marshal(f)
	if err != nil {
		return false
	}
	if string(rounded) != value.String() {
		d.path = append(d.path, "value")
		d.retain(value)
		d.path = d.path[:len(d.path)-1]
	}
	return true
}

// Compare the position of the first significant digit with the decimal
// point. Exponents only shift that position, never allocate powers of ten.
func exactRate(value json.Number, available bool) bool {
	text, negative := strings.CutPrefix(value.String(), "-")
	var exponent int64
	if i := strings.IndexAny(text, "eE"); i >= 0 {
		// JSON syntax has already been checked. ParseInt saturates on
		// overflow, well outside any decimal shift in a 64 MiB input.
		exponent, _ = strconv.ParseInt(text[i+1:], 10, 32)
		text = text[:i]
	}
	whole, fraction, _ := strings.Cut(text, ".")
	digits := strings.TrimLeft(whole+fraction, "0")
	if digits == "" {
		return true
	}
	if negative || !available {
		return false
	}
	places := int64(len(digits)-len(fraction)) + exponent
	return places < 1 || places == 1 && digits[0] == '1' && strings.Trim(digits[1:], "0") == ""
}

func projectedObject(data []byte) (map[string]any, error) {
	var doc map[string]any
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	err := d.Decode(&doc)
	return doc, err
}

// Use only the typed projection for legacy output. Remove the fields added
// in schema 2 so that a zero value never implies a recorded measurement.
func legacyJSON(data []byte) ([]byte, error) {
	doc, err := projectedObject(data)
	if err != nil {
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
			g.Executable = BaseName(g.Executable)
			g.Err = safeError(g.Err, true)
			g.Termination = safeError(g.Termination, true)
		}
	}
	// Schema 1 allowed arbitrary configured locales with English fallback.
	if r.Selection.Locale != "" && r.Selection.Locale != "ru" {
		r.Selection.Locale = "en"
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
	validFormat := slices.Contains([]string{"", "terminal", "json"}, sel.Format) || r.SchemaVersion == SchemaVersion && sel.Format == "html"
	if safeError(r.Err, false) != r.Err || r.AssessmentID == "" || r.CatalogVersion == "" || r.EngineVersion == "" || !r.State.IsTerminal() || r.Duration < 0 ||
		sel.Scenarios < 0 || sel.OutputBytes < 0 || sel.Timeout < 0 || !validMetrics(r.Metrics) ||
		!slices.Contains([]string{"", "standard", "extended", "custom"}, sel.Profile) ||
		!slices.Contains([]string{"", "ru", "en"}, sel.Locale) ||
		!validFormat ||
		r.Target.Language != "" && r.Target.Language.Validate() != nil || relative(r.Target.Path) != r.Target.Path {
		return false
	}
	var defs map[string]string
	if r.SchemaVersion == SchemaVersion {
		if r.ResourceUsage != nil && !r.ResourceUsage.Valid() || !validSelection(r) || !maps.Equal(publicFacts(r.Target.Metadata), r.Target.Metadata) {
			return false
		}
		defs = map[string]string{}
		for _, g := range sel.Gates {
			if g.Name == "" || defs[g.Name] != "" || g.Executable == "" || BaseName(g.Executable) != g.Executable || relative(g.Scope) != g.Scope ||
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
	if !slices.Contains([]string{"", "local", "git"}, r.Project.Kind) || BaseName(r.Project.Name) != r.Project.Name ||
		r.Environment.Mode != "native" || r.Environment.OS == "" || r.Environment.Arch == "" ||
		sel.Scenarios != len(sel.Inventory) || len(r.Scenarios) > sel.Scenarios || r.Metrics.Selected != sel.Scenarios ||
		r.HighCritical.Evaluated < 0 || !validRate(r.HighCritical.Rate) {
		return false
	}
	if len(r.Limitations) != 2 || !slices.Contains(r.Limitations, "command_only") || !slices.Contains(r.Limitations, "catalog_only") {
		return false
	}
	if t := r.Threshold; t != nil && (t.Confirmed != (t.Reason == "confirmed") ||
		!ValidMinimum(t.Minimum.String()) || !slices.Contains([]string{"state", "no_results", "incomplete", "below", "confirmed"}, t.Reason)) {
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
