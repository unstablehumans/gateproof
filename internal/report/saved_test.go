package report_test

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/report"
)

func savedFile(t *testing.T, data string) string {
	t.Helper()
	dir, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()
	if err := dir.WriteFile("saved.json", []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir.Name(), "saved.json")
}

func TestReadFileLegacy(t *testing.T) {
	r, err := report.ReadFile("testdata/saved/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	s := r.Scenarios[0]
	if r.SchemaVersion != 1 || r.Metrics.Detected != 1 || s.Verdict != evaluator.VerdictDetected ||
		s.Gates[0].Verdict != evaluator.VerdictUnknown || s.Gates[0].Executable != "check" ||
		s.Evidence[0].GateName != "" || s.Evidence[0].Rule != "" || s.Evidence[0].Source != "" ||
		r.Target.Metadata["module"] != "example.org/demo" {
		t.Fatal("legacy results or public facts changed")
	}
	var out strings.Builder
	if err := r.WriteJSON(&out); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String()+r.Terminal(nil, "en")+r.Terminal(nil, "ru"), "private-marker") {
		t.Error("legacy input leaked")
	}
	for _, field := range []string{"incomplete", "gate_name", "selected", "environment", "categories", "inventory", "high_critical"} {
		if strings.Contains(out.String(), `"`+field+`"`) {
			t.Errorf("fabricated %s", field)
		}
	}
	back, err := report.ReadFile(savedFile(t, out.String()))
	if err != nil || !reflect.DeepEqual(r, back) {
		t.Errorf("legacy projection failed to round-trip: %v", err)
	}
}

func currentReport() report.Report {
	result := testResult()
	result.State = domain.StateCancelled
	r := report.Build(result, "saved", time.Second)
	r.Project.Kind, r.Project.Name = "git", "demo"
	r.SetThreshold("99.999")
	return r
}

func TestReadFileCurrent(t *testing.T) {
	for name, r := range map[string]report.Report{
		"interrupted": currentReport(),
		"early":       report.Build(engine.Result{State: domain.StateFailed}, "early", time.Second),
	} {
		t.Run(name, func(t *testing.T) {
			var out strings.Builder
			if err := report.WriteJSON(&out, r); err != nil {
				t.Fatal(err)
			}
			back, err := report.ReadFile(savedFile(t, out.String()))
			if err != nil || !reflect.DeepEqual(r, back.Report) {
				t.Fatalf("report differs: %v", err)
			}
		})
	}
}

func TestReadFileRejectsInvalidInput(t *testing.T) {
	data, err := json.Marshal(currentReport())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, from, to string }{
		{"duplicate", `"line":6`, `"line":1,"\u006cine":6`},
		{"unsupported", `"schema_version":2`, `"schema_version":42`},
		{"wrong schema", `"schema_version":2`, `"schema_version":1`},
		{"alias", `"assessment_id"`, `"ASSESSMENT_ID"`},
		{"null", `"duration":1000000000`, `"duration":null`},
		{"duration", `"duration":1000000000`, `"duration":-1`},
		{"nonterminal", `"CANCELLED"`, `"RUNNING"`},
		{"missing flag", `"incomplete":false,`, ``},
		{"missing count", `"blocked":1,`, ``},
		{"negative partial", `"blocked":1`, `"blocked":1,"partial":-1`},
		{"untrusted error", `"state":"CANCELLED"`, `"state":"CANCELLED","error":"private-marker"`},
		{"untrusted scenario error", `"cwe":"CWE-916"`, `"cwe":"CWE-916","error":"private-marker"`},
		{"untrusted gate error", `"exit_code":1`, `"exit_code":1,"error":"private-marker"`},
		{"untrusted termination", `"exit_code":0`, `"exit_code":0,"termination":"private-marker"`},
		{"unknown limitation", `"command_only"`, `"private-marker"`},
		{"unknown escape", `"scenario_ids":[]`, `"scenario_ids":["unknown"]`},
		{"blocked escape", `"scenario_ids":[]`, `"scenario_ids":["CRYPTO-001"]`},
		{"missed gate with evidence", `"verdict":"BLOCKED","name"`, `"verdict":"MISSED","name"`},
		{"unsupported locale", `"locale":"ru"`, `"locale":"de"`},
		{"negative", `"blocked":1`, `"blocked":-1`},
		{"rate", `"value":1`, `"value":1.1`},
		{"unavailable", `"value":1,"available":true`, `"value":1,"available":false`},
		{"threshold", `"minimum_percent":99.999`, `"minimum_percent":"99.999"`},
		{"arguments", `"adapter":"text"`, `"adapter":"text","args":["private-marker"]`},
		{"raw stream", `"exit_code":1`, `"exit_code":1,"stdout":"private-marker"`},
		{"metadata", `"module":"example.org/app"`, `"private-marker":"example.org/app"`},
		{"free message", `"message":"matched"`, `"message":"private-marker"`},
		{"bad verdict", `"verdict":"BLOCKED"`, `"verdict":"private-marker"`},
		{"scenario verdict on gate", `"verdict":"BLOCKED","name"`, `"verdict":"INVALID","name"`},
		{"absent gate verdict", `"verdict":"BLOCKED","name"`, `"name"`},
		{"baseline verdict", `"exit_code":0`, `"exit_code":0,"verdict":"MISSED"`},
		{"unknown gate", `"name":"lint"`, `"name":"other"`},
		{"unknown attribution", `"gate_name":"lint"`, `"gate_name":"other"`},
		{"missing attribution", `,"gate_name":"lint"`, ``},
		{"invalid applicability", `"applicability":"yes"`, `"applicability":"sometimes"`},
		{"additional document", `{`, `{}{`},
		{"truncated", `{`, ``},
	} {
		t.Run(tc.name, func(t *testing.T) {
			bad := strings.Replace(string(data), tc.from, tc.to, 1)
			if bad == string(data) {
				t.Fatal("stale test case")
			}
			if _, err := report.ReadFile(savedFile(t, bad)); err == nil || strings.Contains(err.Error(), "private-marker") {
				t.Errorf("unsafe acceptance or diagnostic: %v", err)
			}
		})
	}
}

func TestReadFileDuplicateAssociations(t *testing.T) {
	for _, name := range []string{"definition", "baseline", "scenario"} {
		t.Run(name, func(t *testing.T) {
			r := currentReport()
			switch name {
			case "definition":
				r.Selection.Gates = append(r.Selection.Gates, r.Selection.Gates[0])
			case "baseline":
				r.Baseline = append(r.Baseline, r.Baseline[0])
			case "scenario":
				s := &r.Scenarios[0]
				s.Gates = append(s.Gates, s.Gates[0])
			}
			data, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := report.ReadFile(savedFile(t, string(data))); err == nil {
				t.Error("duplicate gate accepted")
			}
		})
	}
}

func TestReadFileNonRegular(t *testing.T) {
	path := savedFile(t, "{}")
	link := path + "-link"
	target, err := filepath.Abs("testdata/saved/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{t.TempDir(), link, path + "-missing"} {
		if _, err := report.ReadFile(file); err == nil {
			t.Error("accepted a nonregular file")
		}
	}
}

func TestSavedReportSizeLimit(t *testing.T) {
	const limit = 64 << 20
	r := currentReport()
	var out bytes.Buffer
	if err := report.WriteJSON(&out, r); err != nil {
		t.Fatal(err)
	}
	// A JSON-safe HTML escape uses six bytes per character.
	padding := limit - out.Len()
	r.AssessmentID += strings.Repeat("<", padding/6) + strings.Repeat("x", padding%6)
	small := bytes.Clone(out.Bytes())
	out.Reset()
	if err := report.WriteJSON(&out, r); err != nil || out.Len() != limit {
		t.Fatalf("boundary write: %d %v", out.Len(), err)
	}
	// Count trailing whitespace as part of the input budget as well.
	copy(out.Bytes(), small)
	space := out.Bytes()[len(small):]
	for i := range space {
		space[i] = ' '
	}
	path := filepath.Join(t.TempDir(), "boundary.json")
	if err := os.WriteFile(path, out.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := report.ReadFile(path); err != nil {
		t.Fatalf("boundary read: %v", err)
	}
	out.WriteByte(' ')
	if err := os.WriteFile(path, out.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := report.ReadFile(path); err == nil {
		t.Error("accepted extra byte")
	}
	r.AssessmentID += "x"
	out.Reset()
	if err := report.WriteJSON(&out, r); err == nil || out.Len() != 0 {
		t.Error("expected overflow with empty output")
	}
	if err := report.WriteHTML(&out, r); err == nil || out.Len() != 0 {
		t.Error("expected overflow before writing any HTML")
	}
}

func TestWriteJSONOutputFailure(t *testing.T) {
	pr, pw := io.Pipe()
	if err := pr.Close(); err != nil {
		t.Fatal(err)
	}
	if err := report.WriteJSON(pw, currentReport()); err == nil {
		t.Error("lost write failure")
	}
}

func TestReadFileRejectsInvalidLegacy(t *testing.T) {
	data, err := os.ReadFile("testdata/saved/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, from, to string }{
		{"missing count", `"detected": 1,`, ``},
		{"missing gate flag", `"blocking": false,`, ``},
		{"missing verdict", `"verdict": "DETECTED",`, ``},
		{"v2 report", `"schema_version": 1,`, `"schema_version": 1, "incomplete":false,`},
		{"v2 gate", `"findings": 1`, `"findings":1,"verdict":"DETECTED"`},
		{"v2 finding", `"line": 7,`, `"line": 7, "gate_name":"check",`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			invalid := strings.Replace(string(data), tc.from, tc.to, 1)
			if invalid == string(data) || !json.Valid([]byte(invalid)) {
				t.Fatal("stale test case")
			}
			if _, err := report.ReadFile(savedFile(t, invalid)); err == nil {
				t.Fatal("accepted invalid v1 report")
			}
		})
	}
}

func TestReadFileGateEvidenceCounts(t *testing.T) {
	for _, tc := range []struct {
		name              string
		findings, matched int
		valid             bool
	}{
		{"missing evidence", 1, 0, false},
		{"no findings", 0, 1, false},
		{"too many matches", 1, 2, false},
		{"unrelated finding allowed", 2, 1, true},
		{"all matched", 2, 2, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := currentReport()
			s := &r.Scenarios[0]
			// A second positive gate cannot borrow evidence from the first.
			def := r.Selection.Gates[0]
			def.Name = "second"
			r.Selection.Gates = append(r.Selection.Gates, def)
			g := s.Gates[0]
			g.Name, g.Verdict, g.Findings = "second", evaluator.VerdictDetected, tc.findings
			s.Gates = append(s.Gates, g)
			f := s.Evidence[0]
			f.GateName = "second"
			for range tc.matched {
				s.Evidence = append(s.Evidence, f)
			}
			data, err := json.Marshal(r)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := report.ReadFile(savedFile(t, string(data))); (err == nil) != tc.valid {
				t.Fatalf("accepted = %v, want %v", err == nil, tc.valid)
			}
		})
	}
}

func TestSavedRateExactBounds(t *testing.T) {
	doc, err := json.Marshal(currentReport())
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name, value      string
		available, valid bool
	}{
		{"above one rounded to one", "1.00000000000000001", true, false},
		{"above one with exponent", "100000000000000001e-17", true, false},
		{"negative underflow", "-1e-500", true, false},
		{"unavailable underflow", "1e-500", false, false},
		{"huge exponent", "1e999999999999999999", true, false},
		{"legitimate zero", "0e9999999999", false, true},
		{"exact decimal", "0.99999999999999999", true, true},
		{"one with exponent", "0.01E+2", true, true},
		{"small ratio", "1e-500", true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pair := `"value":` + tc.value + `,"available":` + strconv.FormatBool(tc.available)
			input := strings.Replace(string(doc), `"value":1,"available":true`, pair, 1)
			if input == string(doc) {
				t.Fatal("stale test case")
			}
			r, err := report.ReadFile(savedFile(t, input))
			if (err == nil) != tc.valid {
				t.Fatalf("accepted = %v, want %v", err == nil, tc.valid)
			}
			if !tc.valid {
				return
			}
			var buf bytes.Buffer
			if err := r.WriteJSON(&buf); err != nil {
				t.Fatal(err)
			}
			var replay struct {
				Categories []struct {
					Metrics struct {
						Detection struct {
							Value json.Number `json:"value"`
						} `json:"detection_rate"`
					} `json:"metrics"`
				} `json:"categories"`
			}
			if err := json.Unmarshal(buf.Bytes(), &replay); err != nil || len(replay.Categories) != 1 || replay.Categories[0].Metrics.Detection.Value.String() != tc.value {
				t.Fatal("lost rate precision")
			}
		})
	}
}

func TestSavedJSONUsesTypedValues(t *testing.T) {
	raw, err := json.Marshal(currentReport())
	if err != nil {
		t.Fatal(err)
	}
	input := strings.NewReplacer(
		`"assessment_id":"saved"`, `"assessment_id":"\u0073aved","cleanup_failed":false`,
		`"blocked":1`, `"blocked":1,"partial":0`,
		`"exit_code":1`, `"exit_code":1,"version":""`,
		`"value":1`, `"value":0.99999999999999999`,
	).Replace(string(raw))
	saved, err := report.ReadFile(savedFile(t, input))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := saved.WriteJSON(&buf); err != nil {
		t.Fatal(err)
	}
	for _, part := range []string{`"assessment_id":"saved"`, `"cleanup_failed":false`, `"partial":0`, `"version":""`, `"value":0.99999999999999999`} {
		if !strings.Contains(buf.String(), part) {
			t.Errorf("missing typed field %s", part)
		}
	}
}

func TestReadFileUnknownEvidenceLine(t *testing.T) {
	result := testResult()
	finding := &result.Scenarios[0].GateRuns[0].Result.Findings[0]
	finding.Line = -1
	var data strings.Builder
	if err := report.WriteJSON(&data, report.Build(result, "test", 0)); err != nil {
		t.Fatal(err)
	}
	r, err := report.ReadFile(savedFile(t, data.String()))
	if err != nil {
		t.Fatal(err)
	}
	got := r.Scenarios[0].Evidence
	if len(got) != 1 || got[0].Line != 0 || got[0].GateName != "lint" || finding.Line != -1 {
		t.Fatalf("evidence = %+v, original line = %d", got, finding.Line)
	}
}

func TestReadFileRejectsContradictoryThreshold(t *testing.T) {
	data, err := os.ReadFile("testdata/saved/v2-completed.json")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, from, to string }{
		{"confirmed reason only", `"confirmed": true`, `"confirmed": false`},
		{"confirmed flag only", `"reason": "confirmed"`, `"reason": "below"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			input := strings.Replace(string(data), tc.from, tc.to, 1)
			if input == string(data) || !json.Valid([]byte(input)) {
				t.Fatal("stale test case")
			}
			if _, err := report.ReadFile(savedFile(t, input)); err == nil {
				t.Fatal("accepted contradictory threshold")
			}
		})
	}
}

func TestHTMLFormatMetadata(t *testing.T) {
	for _, tc := range []struct {
		file, previous, format string
		valid                  bool
	}{
		{"v2-completed", "terminal", "html", true},
		{"v2-completed", "terminal", "other", false},
		{"v1", "json", "html", false},
	} {
		t.Run(tc.file+"-"+tc.format, func(t *testing.T) {
			data, err := os.ReadFile("testdata/saved/" + tc.file + ".json")
			if err != nil {
				t.Fatal(err)
			}
			input := strings.Replace(string(data), `"format": "`+tc.previous+`"`, `"format": "`+tc.format+`"`, 1)
			saved, err := report.ReadFile(savedFile(t, input))
			if (err == nil) != tc.valid || tc.valid && saved.Selection.Format != tc.format {
				t.Fatalf("format %q: %v", saved.Selection.Format, err)
			}
		})
	}
}

type shortHTMLWriter struct{}

func (shortHTMLWriter) Write(p []byte) (int, error) { return len(p) - 1, nil }

func TestWriteHTML(t *testing.T) {
	r := currentReport()
	r.Selection.Format = "html"
	r.Project.Name = "</script><script>alert(1)</script>\u2028&"
	var doc, payload bytes.Buffer
	if err := report.WriteJSON(&payload, r); err != nil {
		t.Fatal(err)
	}
	if err := report.WriteHTML(&doc, r); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(doc.String(), `<script type="application/json" id="report">`+payload.String()+"</script>") || strings.Contains(doc.String(), "<script>alert(1)") {
		t.Fatal("expected inert, unchanged public JSON")
	}
	if err := report.WriteHTML(shortHTMLWriter{}, r); err != io.ErrShortWrite {
		t.Fatalf("short write: %v", err)
	}
}
