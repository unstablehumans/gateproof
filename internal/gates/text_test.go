package gates_test

import (
	"testing"

	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestTextAdapterName(t *testing.T) {
	if name := (gates.TextAdapter{}).Name(); name != "text" {
		t.Fatalf("Name() = %q, want %q", name, "text")
	}
}

func TestTextAdapterResolvesFindingPathsAgainstScope(t *testing.T) {
	adapter := gates.TextAdapter{}

	tests := []struct {
		name      string
		scope     string
		reported  string
		wantFile  string
	}{
		{name: "root scope keeps the reported path", scope: ".", reported: "defect.go", wantFile: "defect.go"},
		{
			name:     "nested scope joins the reported path",
			scope:    "services/api",
			reported: "internal/defect.go",
			wantFile: "services/api/internal/defect.go",
		},
		{
			name:     "empty scope behaves like the root",
			reported: "defect.go",
			wantFile: "defect.go",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gate := gates.Gate{Name: "lint", Executable: "/approved/tool", Scope: tt.scope}
			findings, err := adapter.Parse(gate, tt.reported+":3:1: unreachable code\n", "")
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if len(findings) != 1 || findings[0].File != tt.wantFile {
				t.Fatalf("Parse() findings = %+v, want file %q", findings, tt.wantFile)
			}
		})
	}
}

func TestTextAdapterParsesDiagnosticLines(t *testing.T) {
	const executable = "/approved/golangci-lint"
	adapter := gates.TextAdapter{}
	gate := gates.Gate{Name: "lint", Executable: executable}

	tests := []struct {
		name         string
		stdout       string
		stderr       string
		wantFindings []gates.Finding
		wantErr      bool
	}{
		{
			name:   "diagnostic with trailing rule marker",
			stdout: "internal/crypto/weak_hash.go:12:9: G401: weak cryptographic primitive (gosec)\n",
			wantFindings: []gates.Finding{{
				File:    "internal/crypto/weak_hash.go",
				Line:    12,
				Rule:    "gosec",
				Message: "G401: weak cryptographic primitive",
				Source:  executable,
			}},
		},
		{
			name:   "diagnostic without rule marker",
			stdout: "defect.go:3:1: unreachable code\n",
			wantFindings: []gates.Finding{{
				File:    "defect.go",
				Line:    3,
				Message: "unreachable code",
				Source:  executable,
			}},
		},
		{
			name:   "several diagnostics mixed with chatter",
			stdout: "2 issues found\na.go:1:2: first issue (errcheck)\nscan complete\nb/c.go:40:7: second issue\n",
			wantFindings: []gates.Finding{
				{File: "a.go", Line: 1, Rule: "errcheck", Message: "first issue", Source: executable},
				{File: "b/c.go", Line: 40, Message: "second issue", Source: executable},
			},
		},
		{
			name:   "stderr channel parsed after stdout",
			stdout: "a.go:1:2: from stdout\n",
			stderr: "b.go:2:3: from stderr (govet)\n",
			wantFindings: []gates.Finding{
				{File: "a.go", Line: 1, Message: "from stdout", Source: executable},
				{File: "b.go", Line: 2, Rule: "govet", Message: "from stderr", Source: executable},
			},
		},
		{
			name:    "malformed location-like line errors",
			stdout:  "a.go:1:2: good\n def.go:12:9:\n",
			wantErr: true,
		},
		{
			name:         "summary chatter without a location ignored",
			stdout:       "0 issues.\nAll checks passed!\n",
			wantFindings: []gates.Finding{},
		},
		{
			name:         "empty input yields zero findings",
			wantFindings: []gates.Finding{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings, err := adapter.Parse(gate, tt.stdout, tt.stderr)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("Parse() error = nil, want an explicit adapter error")
				}
				if findings != nil {
					t.Fatalf("Parse() findings = %v, want nil on error", findings)
				}
				return
			}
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
