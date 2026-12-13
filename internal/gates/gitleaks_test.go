package gates_test

import (
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestGitleaksAdapterName(t *testing.T) {
	if name := (gates.GitleaksAdapter{}).Name(); name != "gitleaks" {
		t.Fatalf("Name() = %q, want %q", name, "gitleaks")
	}
}

// TestGitleaksAdapterNormalizesPinnedReport normalizes the real captured
// gitleaks report. The fixture was captured without --redact, so it
// carries the matched secret material the adapter must drop.
func TestGitleaksAdapterNormalizesPinnedReport(t *testing.T) {
	const executable = "/approved/gitleaks"
	report := loadFixture(t, "gitleaks-8.30.1-report.json")
	gate := gates.Gate{Name: "leaks", Executable: executable, Scope: "."}

	findings, err := gates.GitleaksAdapter{}.Parse(gate, report, "")
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(findings) != 2 {
		t.Fatalf("Parse() findings = %+v, want the two fixture leaks", findings)
	}
	for _, finding := range findings {
		if finding.File != ".env" {
			t.Errorf("finding file = %q, want %q", finding.File, ".env")
		}
		if finding.Line != 2 {
			t.Errorf("finding line = %d, want 2", finding.Line)
		}
		if finding.Source != executable {
			t.Errorf("finding source = %q, want %q", finding.Source, executable)
		}
		switch finding.Rule {
		case "github-pat", "generic-api-key":
		default:
			t.Errorf("finding rule = %q, want a fixture rule id", finding.Rule)
		}
		if finding.Message == "" {
			t.Errorf("finding message is empty, want the rule description")
		}
		assertNoSecretMaterial(t, finding)
	}
}

// assertNoSecretMaterial fails when a finding or an error carries the
// fixture's matched secret values.
func assertNoSecretMaterial(t *testing.T, finding gates.Finding) {
	t.Helper()
	for _, field := range []string{finding.File, finding.Rule, finding.Message, finding.Source} {
		if strings.Contains(field, "ghp_0123456789") {
			t.Errorf("finding carries secret material: %+v", finding)
		}
		if strings.Contains(field, "GITHUB_TOKEN=") {
			t.Errorf("finding carries matched material: %+v", finding)
		}
	}
}

func TestGitleaksAdapterParsesLeakReports(t *testing.T) {
	const executable = "/approved/gitleaks"
	adapter := gates.GitleaksAdapter{}
	report := `[{"RuleID":"github-pat","Description":"GitHub Personal Access Token",` +
		`"StartLine":2,"EndLine":2,"StartColumn":15,"EndColumn":54,` +
		`"Match":"ghp_leaked","Secret":"ghp_leaked","File":".env",` +
		`"SymlinkFile":"","Commit":"","Entropy":4.7,"Author":"","Email":"",` +
		`"Date":"","Message":"","Tags":[],"Fingerprint":".env:github-pat:2"}]`

	tests := []struct {
		name         string
		scope        string
		stdout       string
		wantFindings []gates.Finding
		wantErr      string
	}{
		{
			name:   "leak normalized against the root scope",
			scope:  ".",
			stdout: report,
			wantFindings: []gates.Finding{{
				File:    ".env",
				Line:    2,
				Rule:    "github-pat",
				Message: "GitHub Personal Access Token",
				Source:  executable,
			}},
		},
		{
			name:  "relative leak path joins a nested scope",
			scope: "services/api",
			stdout: `[{"RuleID":"generic-api-key","Description":"Generic API Key",` +
				`"StartLine":7,"File":"config/app.env"}]`,
			wantFindings: []gates.Finding{{
				File:    "services/api/config/app.env",
				Line:    7,
				Rule:    "generic-api-key",
				Message: "Generic API Key",
				Source:  executable,
			}},
		},
		{
			name: "absolute leak path passes through",
			stdout: `[{"RuleID":"github-pat","Description":"token",` +
				`"StartLine":3,"File":"/workspace/x/.env"}]`,
			wantFindings: []gates.Finding{{
				File:    "/workspace/x/.env",
				Line:    3,
				Rule:    "github-pat",
				Message: "token",
				Source:  executable,
			}},
		},
		{
			name:         "empty leak list is a clean report",
			stdout:       "[]",
			wantFindings: []gates.Finding{},
		},
		{
			name:    "plain text is an explicit error without echoing content",
			stdout:  "scanning...\nleak detected ghp_plainsecret\n",
			wantErr: "no JSON document",
		},
		{
			name:    "object report is the wrong shape",
			stdout:  `{"RuleID":"github-pat","File":".env"}`,
			wantErr: "invalid",
		},
		{
			name:    "null report is invalid",
			stdout:  "null",
			wantErr: "invalid",
		},
		{
			name:    "wrong element type is invalid",
			stdout:  `[{"RuleID":5,"File":".env","StartLine":1}]`,
			wantErr: "invalid",
		},
		{
			name:    "empty input is an explicit error",
			wantErr: "no JSON document",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gate := gates.Gate{Name: "leaks", Executable: executable, Scope: tt.scope}
			findings, err := adapter.Parse(gate, tt.stdout, "")
			if tt.wantErr != "" {
				if err == nil {
					t.Fatalf("Parse() error = nil, want %q", tt.wantErr)
				}
				if !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("Parse() error = %q, want it to contain %q", err, tt.wantErr)
				}
				if strings.Contains(err.Error(), "ghp_plainsecret") {
					t.Fatalf("Parse() error echoes raw content: %q", err)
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
				assertNoSecretMaterial(t, findings[i])
			}
		})
	}
}
