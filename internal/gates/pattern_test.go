package gates_test

import (
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestPatternAdapterName(t *testing.T) {
	if name := (gates.PatternAdapter{}).Name(); name != "pattern" {
		t.Fatalf("Name() = %q, want %q", name, "pattern")
	}
}

func TestPatternAdapterParsesMatchingLines(t *testing.T) {
	const executable = "/approved/custom-tool"
	adapter := gates.PatternAdapter{}
	pattern := `(?P<file>[^:]+):(?P<line>[0-9]+): (?P<rule>[A-Z]+[0-9]+): (?P<message>.*)`

	tests := []struct {
		name         string
		scope        string
		stdout       string
		stderr       string
		wantFindings []gates.Finding
	}{
		{
			name:   "matching line becomes a finding",
			scope:  ".",
			stdout: "crypto/weak.go:12: G401: weak cryptographic primitive\n",
			wantFindings: []gates.Finding{{
				File:    "crypto/weak.go",
				Line:    12,
				Rule:    "G401",
				Message: "weak cryptographic primitive",
				Source:  executable,
			}},
		},
		{
			name:   "file resolves against the gate scope",
			scope:  "services/api",
			stdout: "internal/handlers.go:3: SQL001: unsafe query\n",
			wantFindings: []gates.Finding{{
				File:    "services/api/internal/handlers.go",
				Line:    3,
				Rule:    "SQL001",
				Message: "unsafe query",
				Source:  executable,
			}},
		},
		{
			name:   "absolute file passes through",
			scope:  ".",
			stdout: "/workspace/x/a.go:1: SQL001: unsafe query\n",
			wantFindings: []gates.Finding{{
				File:    "/workspace/x/a.go",
				Line:    1,
				Rule:    "SQL001",
				Message: "unsafe query",
				Source:  executable,
			}},
		},
		{
			name:         "non-matching chatter is ignored",
			scope:        ".",
			stdout:       "scanning 342 files...\n1 issue found\nscan complete\n",
			wantFindings: []gates.Finding{},
		},
		{
			name:         "clean output yields zero findings",
			scope:        ".",
			stdout:       "no issues found\n",
			wantFindings: []gates.Finding{},
		},
		{
			name:         "empty output yields zero findings",
			scope:        ".",
			wantFindings: []gates.Finding{},
		},
		{
			name:   "stderr channel is parsed after stdout",
			scope:  ".",
			stdout: "a.go:1: SQL001: from stdout\n",
			stderr: "b.go:2: SQL002: from stderr\n",
			wantFindings: []gates.Finding{
				{File: "a.go", Line: 1, Rule: "SQL001", Message: "from stdout", Source: executable},
				{File: "b.go", Line: 2, Rule: "SQL002", Message: "from stderr", Source: executable},
			},
		},
		{
			name:   "pattern without optional groups captures location and message",
			scope:  ".",
			stdout: "config.go:5: hardcoded token\n",
			wantFindings: []gates.Finding{{
				File:    "config.go",
				Line:    5,
				Message: "hardcoded token",
				Source:  executable,
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			declared := pattern
			if tt.name == "pattern without optional groups captures location and message" {
				declared = `(?P<file>[^:]+):(?P<line>[0-9]+): (?P<message>.*)`
			}
			gate := gates.Gate{Name: "scan", Executable: executable, Scope: tt.scope, Pattern: declared}
			findings, err := adapter.Parse(gate, tt.stdout, tt.stderr)
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if len(findings) != len(tt.wantFindings) {
				t.Fatalf("Parse() findings = %+v, want %+v", findings, tt.wantFindings)
			}
			for i, want := range tt.wantFindings {
				if findings[i] != want {
					t.Errorf("finding[%d] = %+v, want %+v", i, findings[i], want)
				}
			}
		})
	}
}

func TestPatternAdapterRejectsUnusableGates(t *testing.T) {
	adapter := gates.PatternAdapter{}

	tests := []struct {
		name    string
		gate    gates.Gate
		wantErr string
	}{
		{
			name:    "gate without a pattern is an explicit error",
			gate:    gates.Gate{Name: "scan", Executable: "/approved/tool", Adapter: "pattern"},
			wantErr: "declares no pattern",
		},
		{
			name:    "uncompilable pattern is an explicit error",
			gate:    gates.Gate{Name: "scan", Executable: "/approved/tool", Pattern: "[unclosed("},
			wantErr: "does not compile",
		},
		{
			name:    "matched line group that is not a number is an error",
			gate:    gates.Gate{Name: "scan", Executable: "/approved/tool", Pattern: `(?P<file>[^:]+):(?P<line>[a-z]+): (?P<message>.*)`},
			wantErr: "not a number",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := "a.go:first: boom\n"
			if tt.gate.Pattern == "" {
				stdout = "a.go:1: boom\n"
			}
			findings, err := adapter.Parse(tt.gate, stdout, "")
			if err == nil {
				t.Fatalf("Parse() error = nil, want %q", tt.wantErr)
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("Parse() error = %q, want it to contain %q", err, tt.wantErr)
			}
			if findings != nil {
				t.Fatalf("Parse() findings = %v, want nil on error", findings)
			}
		})
	}
}
