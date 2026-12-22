package report_test

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/report"
)

const observed = `"resource_usage":{"memory":{"coverage":"sampled","peak_bytes":0},"disk":{"coverage":"partial","peak_bytes":9007199254740991}}`

func TestObservedRoundTrip(t *testing.T) {
	t.Parallel()
	data, err := json.Marshal(currentReport())
	if err != nil {
		t.Fatal(err)
	}
	input := strings.Replace(string(data), "{", "{"+observed+",", 1)
	saved, err := report.ReadFile(savedFile(t, input))
	if err != nil {
		t.Fatal(err)
	}
	var out, html bytes.Buffer
	if err := saved.WriteJSON(&out); err != nil {
		t.Fatal(err)
	}
	if err := report.WriteHTML(&html, saved.Report); err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(html.Bytes(), out.Bytes()) {
		t.Fatal("offline JSON differs from saved output")
	}
	for _, want := range []string{`"peak_bytes":0`, `"peak_bytes":9007199254740991`, `"coverage":"partial"`, `"coverage":"sampled"`} {
		if !strings.Contains(out.String(), want) {
			t.Errorf("missing %s", want)
		}
	}
}

func TestInvalidObservation(t *testing.T) {
	t.Parallel()
	data, err := json.Marshal(currentReport())
	if err != nil {
		t.Fatal(err)
	}
	legacy, err := os.ReadFile("testdata/saved/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := report.ReadFile(savedFile(t, strings.Replace(string(legacy), "{", "{"+observed+",", 1))); err == nil {
		t.Fatal("accepted schema 1 extension")
	}
	for name, invalid := range map[string]string{
		"negative": "-1", "fraction": "0.5", "unsafe": "9007199254740992", "null": "null", "string": `"1"`, "duplicate": `0,"peak_bytes":5`, "extra": `0,"current_bytes":5`,
	} {
		t.Run(name, func(t *testing.T) {
			usage := strings.Replace(observed, `"peak_bytes":0`, `"peak_bytes":`+invalid, 1)
			if _, err := report.ReadFile(savedFile(t, strings.Replace(string(data), "{", "{"+usage+",", 1))); err == nil {
				t.Fatal("invalid observation accepted")
			}
		})
	}
	for name, usage := range map[string]string{
		"missing":          `"resource_usage":{"memory":{"coverage":"unavailable"}}`,
		"mismatch":         strings.Replace(observed, "partial", "unavailable", 1),
		"absent peak":      strings.Replace(observed, `,"peak_bytes":0`, "", 1),
		"unknown coverage": strings.Replace(observed, "sampled", "exact", 1),
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := report.ReadFile(savedFile(t, strings.Replace(string(data), "{", "{"+usage+",", 1))); err == nil {
				t.Fatal("invalid observation accepted")
			}
		})
	}
}

const breakdown = `{"acquisition_bytes":0,"snapshot_bytes":1,"workspace_bytes":2,"dependency_cache_bytes":3,"build_cache_bytes":4,"temporary_bytes":5,"other_bytes":6}`

const detail = `"peak_breakdown":` + breakdown

func TestSavedDiskComposition(t *testing.T) {
	t.Parallel()
	data, err := json.Marshal(currentReport())
	if err != nil {
		t.Fatal(err)
	}
	withDetails := strings.Replace(observed, "9007199254740991", "21,"+detail, 1)
	input := strings.Replace(string(data), "{", "{"+withDetails+",", 1)
	saved, err := report.ReadFile(savedFile(t, input))
	if err != nil {
		t.Fatal(err)
	}
	var out, html bytes.Buffer
	if err := saved.WriteJSON(&out); err != nil {
		t.Fatal(err)
	}
	if err := report.WriteHTML(&html, saved.Report); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), detail) || !bytes.Contains(html.Bytes(), out.Bytes()) {
		t.Fatal("peak composition changed across saved JSON and portable HTML")
	}
}

func TestRejectMalformedComposition(t *testing.T) {
	t.Parallel()
	data, err := json.Marshal(currentReport())
	if err != nil {
		t.Fatal(err)
	}
	valid := strings.Replace(observed, "9007199254740991", "21,"+detail, 1)
	for name, replace := range map[string][2]string{
		"missing zero":     {`"acquisition_bytes":0,`, ""},
		"null zero":        {`"acquisition_bytes":0`, `"acquisition_bytes":null`},
		"null object":      {breakdown, "null"},
		"duplicate key":    {`"snapshot_bytes":1`, `"snapshot_bytes":1,"snapshot_bytes":1`},
		"duplicate object": {detail, detail + "," + detail},
		"unknown":          {`"other_bytes":6`, `"other_bytes":6,"unknown":0`},
		"fraction":         {`"other_bytes":6`, `"other_bytes":6.1`},
		"unsafe":           {`"other_bytes":6`, `"other_bytes":9007199254740992`},
		"negative":         {`"other_bytes":6`, `"other_bytes":-1`},
		"current":          {"peak_breakdown", "current_breakdown"},
		"mismatch":         {`"peak_bytes":21`, `"peak_bytes":20`},
		"absent peak":      {`"coverage":"partial","peak_bytes":21`, `"coverage":"unavailable"`},
		"memory":           {`"memory":{"coverage":"sampled","peak_bytes":0},"disk"`, `"disk":{"coverage":"sampled","peak_bytes":0},"memory"`},
	} {
		t.Run(name, func(t *testing.T) {
			fields := strings.Replace(valid, replace[0], replace[1], 1)
			input := strings.Replace(string(data), "{", "{"+fields+",", 1)
			if _, err := report.ReadFile(savedFile(t, input)); err == nil {
				t.Fatal("malformed breakdown accepted")
			}
		})
	}
}
