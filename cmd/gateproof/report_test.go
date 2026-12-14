package main

import (
	"encoding/json"
	"os"
	"path/filepath"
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
