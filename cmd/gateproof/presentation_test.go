package main

import (
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPresentationSelection(t *testing.T) {
	tty := func() int { return 80 }
	failed := func() int { return 0 }
	for _, tc := range []struct {
		name, term, ci, noColor string
		out, diag               terminalWidth
		width, activity         int
	}{
		{"interactive", "xterm", "", "", tty, tty, 80, 80},
		{"piped output", "xterm", "", "", nil, tty, 0, 0},
		{"piped diagnostics", "xterm", "", "", tty, nil, 80, 0},
		{"no terminal type", "", "", "", tty, tty, 0, 0},
		{"dumb", "dumb", "", "", tty, tty, 0, 0},
		{"CI", "xterm", "1", "", tty, tty, 0, 0},
		{"NO_COLOR", "xterm", "", "0", tty, tty, 0, 0},
		{"failed output probe", "xterm", "", "", failed, tty, 0, 0},
		{"failed diagnostics probe", "xterm", "", "", tty, failed, 80, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("TERM", tc.term)
			t.Setenv("CI", tc.ci)
			t.Setenv("NO_COLOR", tc.noColor)
			d := choosePresentation(tc.out, tc.diag)
			if d.output.columns() != tc.width || d.activity.columns() != tc.activity {
				t.Errorf("columns: stdout=%d stderr=%d", d.output.columns(), d.activity.columns())
			}
		})
	}
	if probeTerminal(io.Discard) != nil {
		t.Error("a generic writer is not a terminal")
	}
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = r.Close(); _ = w.Close() }()
	if probeTerminal(w) != nil {
		t.Error("pipe identified as a terminal")
	}
}

func TestPlainFlagAndMachineDocuments(t *testing.T) {
	for _, cmd := range []string{"scan", "report"} {
		requireText(t, runCLI(t, 0, cmd, "--help"), "--plain", "color")
		requireText(t, runCLI(t, 0, cmd, "--help", "--locale=ru"), "--plain", "цвет")
	}
	const file = "../../internal/report/testdata/saved/v2-completed.json"
	for _, format := range []string{"terminal", "json"} {
		args := []string{"report", file, "--format", format}
		plain := runCLI(t, 0, append(args, "--plain")...)
		if plain != runCLI(t, 0, args...) || strings.ContainsAny(plain, "\r\x1b") {
			t.Errorf("redirected %s changed", format)
		}
	}
}

func TestInteractiveCommands(t *testing.T) {
	width := func() int { return 80 }
	display := presentation{output: width, activity: width}
	const file = "../../internal/report/testdata/saved/v2-completed.json"
	for _, tc := range []struct {
		args   []string
		styled bool
	}{
		{[]string{"report", file}, true},
		{[]string{"report", file, "--plain"}, false},
		{[]string{"report", file, "--format=json"}, false},
		{[]string{"init"}, false},
	} {
		var out, diag strings.Builder
		code := display.execute(tc.args, nil, &out, &diag)
		if code != 0 || diag.Len() != 0 || strings.Contains(out.String(), "\x1b") != tc.styled {
			t.Errorf("%v: exit %d, styled=%t, stderr=%q", tc.args, code, strings.Contains(out.String(), "\x1b"), diag.String())
		}
		if !tc.styled && out.String() != runCLI(t, 0, tc.args...) {
			t.Errorf("%v changed plain or machine output", tc.args)
		}
	}
	if code := display.execute([]string{"report", file}, nil, failedWriter{}, io.Discard); code != 4 {
		t.Errorf("write failure exited %d", code)
	}
}

func TestInteractiveScan(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, filepath.Join(dir, "go.mod"), "module example.org/demo\n\ngo 1.24\n")
	writeConfig(t, filepath.Join(dir, ".gateproof.yaml"), `version: 1
locale: ru
report: {format: json}
selection: {profile: custom, include: {ids: [LEAK-002]}}
gates:
  - {name: check, executable: go, args: [version], adapter: text, timeout: 10s, findings: stdout, success: {exit_codes: [1]}, blocking: {exit_codes: [0]}}
`)
	width := func() int { return 80 }
	display := presentation{output: width, activity: width}
	for _, tc := range []struct {
		flags        []string
		styled, json bool
	}{
		{nil, false, true},
		{[]string{"--format=json"}, false, true},
		{[]string{"--format=terminal"}, true, false},
		{[]string{"--format=terminal", "--plain"}, false, false},
	} {
		var out, diag strings.Builder
		code := display.execute(append([]string{"scan", dir}, tc.flags...), nil, &out, &diag)
		if code != 3 || strings.Contains(out.String(), "\x1b") != tc.styled || json.Valid([]byte(out.String())) != tc.json {
			t.Errorf("%v: code %d, styled=%t, stderr=%q", tc.flags, code, strings.Contains(out.String(), "\x1b"), diag.String())
		}
		if strings.Count(diag.String(), "прокси") != 1 || !strings.Contains(diag.String(), "BASELINE_FAILED") {
			t.Errorf("lost warning or status %q", diag.String())
		}
		if !tc.styled && !tc.json && strings.ContainsAny(diag.String(), "\r\x1b") {
			t.Errorf("unexpected controls in plain scan: %q", diag.String())
		}
	}
}
