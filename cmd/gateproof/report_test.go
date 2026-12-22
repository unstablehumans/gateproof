package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func TestSavedReportCommand(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "results")
	if err := os.WriteFile(input, []byte(`{"schema_version":22,"secret":"PRIVATE"}`), 0600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"report", input}, {"report", dir}, {"report", input, "--format=xml"}, {"report", input, "--format="}, {"report", input + "-missing"}} {
		requireText(t, runCLI(t, 2, append(args, "--locale=ru")...), "отчёт")
	}
}

func TestViewBaselineFailureOffline(t *testing.T) {
	project := t.TempDir()
	for file, contents := range map[string]string{
		"go.mod": "module example.org/project\n\ngo 1.24\n",
		".gateproof.yaml": `version: 1
locale: ru
report: {format: json}
selection: {profile: custom, include: {ids: [LEAK-002]}}
gates:
  - {name: check, executable: go, args: [version], adapter: text, timeout: 10s, findings: stdout, success: {exit_codes: [1]}, blocking: {exit_codes: [0]}}
`} {
		if err := os.WriteFile(filepath.Join(project, file), []byte(contents), 0600); err != nil {
			t.Fatal(err)
		}
	}
	var raw, diag strings.Builder
	if code := execute([]string{"scan", project}, nil, &raw, &diag); code != 3 {
		t.Fatalf("%d: %s", code, diag.String())
	}
	if !json.Valid([]byte(raw.String())) {
		t.Fatal("contaminated JSON")
	}
	path := filepath.Join(t.TempDir(), "saved.json")
	if err := os.WriteFile(path, []byte(raw.String()), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", "")
	t.Chdir(t.TempDir())
	requireText(t, runCLI(t, 0, "report", path), "Оценка", "BASELINE_FAILED", "LEAK-002")
	requireText(t, runCLI(t, 0, "report", path, "--locale=en"), "Assessment", "BASELINE_FAILED", "LEAK-002")
	if got := runCLI(t, 0, "report", path, "--format=json", "--locale=en"); got != raw.String() {
		t.Fatal("JSON replay changed stored results")
	}
}

func TestReplayExplicitZeroFields(t *testing.T) {
	data, err := os.ReadFile("../../internal/report/testdata/saved/v2-completed.json")
	if err != nil {
		t.Fatal(err)
	}
	const usage = `"resource_usage":{
		"memory":{"coverage":"unavailable"},
		"disk":{"coverage":"sampled","peak_bytes":0,"peak_breakdown":{
			"acquisition_bytes":0,"snapshot_bytes":0,"workspace_bytes":0,"dependency_cache_bytes":0,
			"build_cache_bytes":0,"temporary_bytes":0,"other_bytes":0
		}}
	}`
	input := strings.NewReplacer(
		`"schema_version": 2`, `"schema_version": 2, "cleanup_failed":false,`+usage,
		`"exit_code": 1`, `"exit_code": 1, "timed_out":false`,
		`"defect_present": true`, `"defect_present": true, "issues":[]`,
		`"weak hash"`, `"<example>\u001b[0m\n"`,
	).Replace(string(data))
	requireText(t, input, `"cleanup_failed":false`, `"timed_out":false`, `"issues":[]`, "<example>")
	output := runCLI(t, 0, "report", replayFile(t, []byte(input)), "--format=json")
	if strings.ContainsAny(output, "<\x1b\n") {
		t.Fatal("unescaped report output")
	}
	parse := func(text string) any {
		var doc any
		decoder := json.NewDecoder(strings.NewReader(text))
		decoder.UseNumber()
		if err := decoder.Decode(&doc); err != nil {
			t.Fatal(err)
		}
		return doc
	}
	if !reflect.DeepEqual(parse(input), parse(output)) {
		t.Fatal("report dropped explicitly supplied JSON fields")
	}
}

func TestReplayMissingBlockedEvidence(t *testing.T) {
	data, err := os.ReadFile("../../internal/report/testdata/saved/v2-completed.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(data, &doc); err != nil {
		t.Fatal(err)
	}
	row := doc["scenarios"].([]any)[0].(map[string]any)
	row["evidence"] = []any{}
	bad, err := json.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	runCLI(t, 2, "report", replayFile(t, bad), "--format=json")
}

func replayFile(t *testing.T, data []byte) string {
	t.Helper()
	dir, err := os.OpenRoot(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = dir.Close() }()
	if err := dir.WriteFile("saved.json", data, 0600); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(dir.Name(), "saved.json")
}

func TestReplayLegacyLocaleFallback(t *testing.T) {
	data, err := os.ReadFile("../../internal/report/testdata/saved/v1.json")
	if err != nil {
		t.Fatal(err)
	}
	input := strings.Replace(string(data), `"locale": "ru"`, `"locale": "de"`, 1)
	file := replayFile(t, []byte(input))
	requireText(t, runCLI(t, 0, "report", file), "Assessment", "Old description", "DETECTED")
	requireText(t, runCLI(t, 0, "report", file, "--locale=en"), "Assessment", "Old description", "DETECTED")
}
