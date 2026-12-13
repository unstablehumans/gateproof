package gates_test

import (
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestGolangCILintAdapterName(t *testing.T) {
	if name := (gates.GolangCILintAdapter{}).Name(); name != "golangci-lint" {
		t.Fatalf("Name() = %q, want %q", name, "golangci-lint")
	}
}

// TestGolangCILintAdapterParsesPinnedFixture normalizes the real captured
// golangci-lint output: the JSON document is followed by the tool's human
// summary, which is chatter the adapter must tolerate.
func TestGolangCILintAdapterParsesPinnedFixture(t *testing.T) {
	const executable = "/approved/golangci-lint"
	stdout := loadFixture(t, "golangci-lint-2.16.0-issues.json")
	gate := gates.Gate{Name: "lint", Executable: executable, Scope: "."}

	findings, err := gates.GolangCILintAdapter{}.Parse(gate, stdout, "")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	want := []gates.Finding{
		{
			File:     "crypto/weak.go",
			Line:     3,
			Rule:     "gosec",
			Message:  "G501: Blocklisted import crypto/md5: weak cryptographic primitive",
			Severity: domain.SeverityMedium,
			Source:   executable,
		},
		{
			File:     "crypto/weak.go",
			Line:     7,
			Rule:     "gosec",
			Message:  "G401: Use of weak cryptographic primitive",
			Severity: domain.SeverityMedium,
			Source:   executable,
		},
	}
	if len(findings) != len(want) {
		t.Fatalf("Parse() findings = %+v, want %+v", findings, want)
	}
	for i, expected := range want {
		if findings[i] != expected {
			t.Errorf("finding[%d] = %+v, want %+v", i, findings[i], expected)
		}
	}
}

func TestGolangCILintAdapterCleanReport(t *testing.T) {
	stdout := loadFixture(t, "golangci-lint-2.16.0-clean.json")
	gate := gates.Gate{Name: "lint", Executable: "/approved/golangci-lint", Scope: "."}

	findings, err := gates.GolangCILintAdapter{}.Parse(gate, stdout, "")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(findings) != 0 {
		t.Fatalf("Parse() findings = %+v, want zero findings", findings)
	}
}

func TestGolangCILintAdapterParsesIssueDocuments(t *testing.T) {
	const executable = "/approved/golangci-lint"
	adapter := gates.GolangCILintAdapter{}

	tests := []struct {
		name         string
		scope        string
		stdout       string
		stderr       string
		wantFindings []gates.Finding
		wantErr      string
	}{
		{
			name:  "issue normalized against the root scope",
			scope: ".",
			stdout: `{"Issues":[{"FromLinter":"gosec","Text":"G501: weak crypto",` +
				`"Severity":"medium","Pos":{"Filename":"crypto/weak.go","Line":4}}]}`,
			wantFindings: []gates.Finding{{
				File:     "crypto/weak.go",
				Line:     4,
				Rule:     "gosec",
				Message:  "G501: weak crypto",
				Severity: domain.SeverityMedium,
				Source:   executable,
			}},
		},
		{
			name:  "relative issue path joins a nested scope",
			scope: "services/api",
			stdout: `{"Issues":[{"FromLinter":"errcheck","Text":"unchecked error",` +
				`"Pos":{"Filename":"internal/handlers.go","Line":12}}]}`,
			wantFindings: []gates.Finding{{
				File:    "services/api/internal/handlers.go",
				Line:    12,
				Rule:    "errcheck",
				Message: "unchecked error",
				Source:  executable,
			}},
		},
		{
			name: "absolute issue path passes through",
			stdout: `{"Issues":[{"FromLinter":"govet","Text":"shift count",` +
				`"Pos":{"Filename":"/workspace/x/a.go","Line":1}}]}`,
			wantFindings: []gates.Finding{{
				File:    "/workspace/x/a.go",
				Line:    1,
				Rule:    "govet",
				Message: "shift count",
				Source:  executable,
			}},
		},
		{
			name: "unknown report fields are tolerated",
			stdout: `{"Issues":[{"FromLinter":"staticcheck","Text":"SA1000",` +
				`"Pos":{"Filename":"a.go","Line":2},"ExpectNoLint":false,` +
				`"SourceLines":["x"],"NewField":[1]}],"Report":{"Linters":[]},"Extra":true}`,
			wantFindings: []gates.Finding{{
				File:    "a.go",
				Line:    2,
				Rule:    "staticcheck",
				Message: "SA1000",
				Source:  executable,
			}},
		},
		{
			name: "severity variants map",
			stdout: `{"Issues":[` +
				`{"FromLinter":"a","Text":"first","Severity":"HIGH","Pos":{"Filename":"a.go","Line":1}},` +
				`{"FromLinter":"b","Text":"second","Severity":"severe","Pos":{"Filename":"a.go","Line":2}},` +
				`{"FromLinter":"c","Text":"third","Pos":{"Filename":"a.go","Line":3}}]}`,
			wantFindings: []gates.Finding{
				{File: "a.go", Line: 1, Rule: "a", Message: "first", Severity: domain.SeverityHigh, Source: executable},
				{File: "a.go", Line: 2, Rule: "b", Message: "second", Source: executable},
				{File: "a.go", Line: 3, Rule: "c", Message: "third", Source: executable},
			},
		},
		{
			name:         "empty issue list is a clean report",
			stdout:       `{"Issues":[]}`,
			wantFindings: []gates.Finding{},
		},
		{
			name: "stderr report is parsed when stdout has no document",
			stderr: `{"Issues":[{"FromLinter":"gosec","Text":"G201",` +
				`"Severity":"low","Pos":{"Filename":"q.go","Line":9}}]}`,
			wantFindings: []gates.Finding{{
				File:     "q.go",
				Line:     9,
				Rule:     "gosec",
				Message:  "G201",
				Severity: domain.SeverityLow,
				Source:   executable,
			}},
		},
		{
			name:    "plain text output is an explicit error",
			stdout:  "internal/a.go:1:2: first issue\n",
			wantErr: "no JSON document",
		},
		{
			name:    "empty input is an explicit error",
			wantErr: "no JSON document",
		},
		{
			name:    "JSON array is the wrong report shape",
			stdout:  `[{"FromLinter":"gosec"}]`,
			wantErr: "invalid",
		},
		{
			name:    "report without the Issues field is invalid",
			stdout:  `{"Report":{"Linters":[]}}`,
			wantErr: "no Issues field",
		},
		{
			name:    "null Issues is invalid",
			stdout:  `{"Issues":null}`,
			wantErr: "no Issues field",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gate := gates.Gate{Name: "lint", Executable: executable, Scope: tt.scope}
			findings, err := adapter.Parse(gate, tt.stdout, tt.stderr)
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("Parse() error = nil, want %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Parse() error = %q, want it to contain %q", err, tt.wantErr)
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
