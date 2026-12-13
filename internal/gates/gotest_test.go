package gates_test

import (
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestGoTestAdapterName(t *testing.T) {
	if name := (gates.GoTestAdapter{}).Name(); name != "go-test" {
		t.Fatalf("Name() = %q, want %q", name, "go-test")
	}
}

// eventsOf joins test2json event objects into one stream.
func eventsOf(events ...string) string {
	return strings.Join(events, "\n") + "\n"
}

func TestGoTestAdapterParsesPinnedStreams(t *testing.T) {
	const executable = "/approved/go"

	tests := []struct {
		name         string
		fixture      string
		module       string
		wantFindings []gates.Finding
	}{
		{
			name:    "failing subpackage resolves through the module path",
			fixture: "gotest-failing-subpackage.json",
			module:  "example.com/mod",
			wantFindings: []gates.Finding{{
				File:    "crypto/weak_test.go",
				Line:    7,
				Rule:    "TestWeak",
				Message: "expected a 16 byte digest, got 17 bytes",
				Source:  executable,
			}},
		},
		{
			name:    "failing subpackage falls back to scope joining",
			fixture: "gotest-failing-subpackage.json",
			wantFindings: []gates.Finding{{
				File:    "weak_test.go",
				Line:    7,
				Rule:    "TestWeak",
				Message: "expected a 16 byte digest, got 17 bytes",
				Source:  executable,
			}},
		},
		{
			name:    "package build failure keeps the module-relative path",
			fixture: "gotest-build-failure.json",
			module:  "example.com/mod",
			wantFindings: []gates.Finding{{
				File:    "broken/broken.go",
				Line:    4,
				Message: "undefined: undefinedSymbol",
				Source:  executable,
			}},
		},
		{
			name:         "clean pass yields zero findings",
			fixture:      "gotest-clean.json",
			module:       "example.com/mod",
			wantFindings: []gates.Finding{},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout := loadFixture(t, tt.fixture)
			gate := gates.Gate{Name: "unit", Executable: executable, Scope: ".", Module: tt.module}
			findings, err := gates.GoTestAdapter{}.Parse(gate, stdout, "")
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

// TestGoTestAdapterParsesRaceStreams normalizes the captured data-race
// streams: stack frames become findings of the failing test, absolute
// frames pass through unchanged and -trimpath frames resolve through the
// module path.
func TestGoTestAdapterParsesRaceStreams(t *testing.T) {
	const executable = "/approved/go"

	t.Run("absolute frames pass through", func(t *testing.T) {
		stdout := loadFixture(t, "gotest-race.json")
		gate := gates.Gate{Name: "unit", Executable: executable, Scope: ".", Module: "example.com/mod"}
		findings, err := gates.GoTestAdapter{}.Parse(gate, stdout, "")
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		assertContainsFinding(t, findings, gates.Finding{
			File:   "/tmp/opencode/fixtures/racemod/race_test.go",
			Line:   15,
			Rule:   "TestRace",
			Source: executable,
		})
		assertContainsFinding(t, findings, gates.Finding{
			File:   "/usr/local/go/src/testing/testing.go",
			Line:   1934,
			Rule:   "TestRace",
			Source: executable,
		})
		for _, finding := range findings {
			if finding.File == "" {
				t.Errorf("race finding without a location: %+v", finding)
			}
		}
	})

	t.Run("trimpath frames resolve through the module path", func(t *testing.T) {
		stdout := loadFixture(t, "gotest-race-trimpath.json")
		gate := gates.Gate{Name: "unit", Executable: executable, Scope: ".", Module: "example.com/mod"}
		findings, err := gates.GoTestAdapter{}.Parse(gate, stdout, "")
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		assertContainsFinding(t, findings, gates.Finding{
			File:   "race_test.go",
			Line:   15,
			Rule:   "TestRace",
			Source: executable,
		})
		for _, finding := range findings {
			if strings.Contains(finding.File, "example.com/mod") {
				t.Errorf("trimpath finding kept the module prefix: %+v", finding)
			}
		}
	})
}

func assertContainsFinding(t *testing.T, findings []gates.Finding, want gates.Finding) {
	t.Helper()
	for _, finding := range findings {
		if finding == want {
			return
		}
	}
	t.Fatalf("findings = %+v, want to contain %+v", findings, want)
}

func TestGoTestAdapterParsesEventStreams(t *testing.T) {
	const executable = "/approved/go"
	adapter := gates.GoTestAdapter{}

	failingSubpackage := eventsOf(
		`{"Action":"start","Package":"example.com/mod/crypto"}`,
		`{"Action":"run","Package":"example.com/mod/crypto","Test":"TestWeak"}`,
		`{"Action":"output","Package":"example.com/mod/crypto","Test":"TestWeak","Output":"=== RUN   TestWeak\n"}`,
		`{"Action":"output","Package":"example.com/mod/crypto","Test":"TestWeak","Output":"    weak_test.go:8: expected nil digest\n"}`,
		`{"Action":"fail","Package":"example.com/mod/crypto","Test":"TestWeak","Elapsed":0}`,
		`{"Action":"fail","Package":"example.com/mod/crypto","Elapsed":0}`,
	)

	tests := []struct {
		name         string
		gate         gates.Gate
		stdout       string
		stderr       string
		wantFindings []gates.Finding
		wantErr      string
	}{
		{
			name:   "failing subpackage test resolves with the module path",
			gate:   gates.Gate{Name: "unit", Executable: executable, Scope: ".", Module: "example.com/mod"},
			stdout: failingSubpackage,
			wantFindings: []gates.Finding{{
				File:    "crypto/weak_test.go",
				Line:    8,
				Rule:    "TestWeak",
				Message: "expected nil digest",
				Source:  executable,
			}},
		},
		{
			name:   "failing subpackage test falls back to the gate scope",
			gate:   gates.Gate{Name: "unit", Executable: executable, Scope: "crypto", Module: ""},
			stdout: failingSubpackage,
			wantFindings: []gates.Finding{{
				File:    "crypto/weak_test.go",
				Line:    8,
				Rule:    "TestWeak",
				Message: "expected nil digest",
				Source:  executable,
			}},
		},
		{
			name: "package-level compile diagnostic resolves against the package directory",
			gate: gates.Gate{Name: "unit", Executable: executable, Scope: ".", Module: "example.com/mod"},
			stdout: eventsOf(
				`{"Action":"start","Package":"example.com/mod/crypto"}`,
				`{"Action":"output","Package":"example.com/mod/crypto","Output":"weak.go:9:5: undefined: x\n"}`,
				`{"Action":"fail","Package":"example.com/mod/crypto","Elapsed":0}`,
			),
			wantFindings: []gates.Finding{{
				File:    "crypto/weak.go",
				Line:    9,
				Message: "undefined: x",
				Source:  executable,
			}},
		},
		{
			name: "package-relative location joins the gate scope",
			gate: gates.Gate{Name: "unit", Executable: executable, Scope: "services/api", Module: "example.com/mod"},
			stdout: eventsOf(
				`{"Action":"start","Package":"example.com/mod/crypto"}`,
				`{"Action":"output","Package":"example.com/mod/crypto","Output":"weak.go:9:5: undefined: x\n"}`,
				`{"Action":"fail","Package":"example.com/mod/crypto","Elapsed":0}`,
			),
			wantFindings: []gates.Finding{{
				File:    "services/api/crypto/weak.go",
				Line:    9,
				Message: "undefined: x",
				Source:  executable,
			}},
		},
		{
			name: "module-relative build diagnostic joins the gate scope",
			gate: gates.Gate{Name: "unit", Executable: executable, Scope: "services/api", Module: "example.com/mod"},
			stdout: eventsOf(
				`{"ImportPath":"example.com/mod/broken","Action":"build-output","Output":"broken/broken.go:4:9: undefined: undefinedSymbol\n"}`,
				`{"ImportPath":"example.com/mod/broken","Action":"build-fail"}`,
				`{"Action":"start","Package":"example.com/mod/broken"}`,
				`{"Action":"fail","Package":"example.com/mod/broken","Elapsed":0}`,
			),
			wantFindings: []gates.Finding{{
				File:    "services/api/broken/broken.go",
				Line:    4,
				Message: "undefined: undefinedSymbol",
				Source:  executable,
			}},
		},
		{
			name: "absolute diagnostic location passes through",
			gate: gates.Gate{Name: "unit", Executable: executable, Scope: ".", Module: "example.com/mod"},
			stdout: eventsOf(
				`{"Action":"start","Package":"example.com/mod"}`,
				`{"Action":"output","Package":"example.com/mod","Output":"/workspace/x/weak_test.go:3: boom\n"}`,
				`{"Action":"fail","Package":"example.com/mod","Elapsed":0}`,
			),
			wantFindings: []gates.Finding{{
				File:    "/workspace/x/weak_test.go",
				Line:    3,
				Message: "boom",
				Source:  executable,
			}},
		},
		{
			name: "package outside the module falls back to the gate scope",
			gate: gates.Gate{Name: "unit", Executable: executable, Scope: "vendor/other", Module: "example.com/mod"},
			stdout: eventsOf(
				`{"Action":"start","Package":"example.org/other"}`,
				`{"Action":"output","Package":"example.org/other","Output":"a.go:2:1: boom\n"}`,
				`{"Action":"fail","Package":"example.org/other","Elapsed":0}`,
			),
			wantFindings: []gates.Finding{{
				File:    "vendor/other/a.go",
				Line:    2,
				Message: "boom",
				Source:  executable,
			}},
		},
		{
			name: "passing test log lines are not findings",
			gate: gates.Gate{Name: "unit", Executable: executable, Scope: ".", Module: "example.com/mod"},
			stdout: eventsOf(
				`{"Action":"start","Package":"example.com/mod"}`,
				`{"Action":"run","Package":"example.com/mod","Test":"TestOK"}`,
				`{"Action":"output","Package":"example.com/mod","Test":"TestOK","Output":"    ok_test.go:5: progress log\n"}`,
				`{"Action":"pass","Package":"example.com/mod","Test":"TestOK","Elapsed":0}`,
				`{"Action":"pass","Package":"example.com/mod","Elapsed":0}`,
			),
			wantFindings: []gates.Finding{},
		},
		{
			name: "non-failing package output is not findings",
			gate: gates.Gate{Name: "unit", Executable: executable, Scope: ".", Module: "example.com/mod"},
			stdout: eventsOf(
				`{"Action":"start","Package":"example.com/mod"}`,
				`{"Action":"output","Package":"example.com/mod","Output":"weak_test.go:5: stray log\n"}`,
				`{"Action":"pass","Package":"example.com/mod","Elapsed":0}`,
			),
			wantFindings: []gates.Finding{},
		},
		{
			name: "subtest names attribute findings",
			gate: gates.Gate{Name: "unit", Executable: executable, Scope: ".", Module: "example.com/mod"},
			stdout: eventsOf(
				`{"Action":"start","Package":"example.com/mod/crypto"}`,
				`{"Action":"run","Package":"example.com/mod/crypto","Test":"TestWeak/sub"}`,
				`{"Action":"output","Package":"example.com/mod/crypto","Test":"TestWeak/sub","Output":"    weak_test.go:8: expected nil digest\n"}`,
				`{"Action":"fail","Package":"example.com/mod/crypto","Test":"TestWeak/sub","Elapsed":0}`,
				`{"Action":"fail","Package":"example.com/mod/crypto","Elapsed":0}`,
			),
			wantFindings: []gates.Finding{{
				File:    "crypto/weak_test.go",
				Line:    8,
				Rule:    "TestWeak/sub",
				Message: "expected nil digest",
				Source:  executable,
			}},
		},
		{
			name:    "plain go test output is an explicit error",
			gate:    gates.Gate{Name: "unit", Executable: executable, Scope: "."},
			stdout:  "ok  \texample.com/mod\t0.001s\n",
			wantErr: "not a test2json event",
		},
		{
			name:    "non-event JSON is an explicit error",
			gate:    gates.Gate{Name: "unit", Executable: executable, Scope: "."},
			stdout:  `{"foo":"bar"}`,
			wantErr: "not a test2json event",
		},
		{
			name:    "json array is not an event",
			gate:    gates.Gate{Name: "unit", Executable: executable, Scope: "."},
			stdout:  `[{"Action":"pass"}]`,
			wantErr: "not a test2json event",
		},
		{
			name:         "empty stream is a clean pass",
			gate:         gates.Gate{Name: "unit", Executable: executable, Scope: "."},
			stdout:       "\n",
			wantFindings: []gates.Finding{},
		},
		{
			name: "stderr stream is parsed after stdout",
			gate: gates.Gate{Name: "unit", Executable: executable, Scope: "."},
			stderr: eventsOf(
				`{"Action":"start","Package":"example.com/mod"}`,
				`{"Action":"output","Package":"example.com/mod","Output":"a_test.go:2:1: boom\n"}`,
				`{"Action":"fail","Package":"example.com/mod","Elapsed":0}`,
			),
			wantFindings: []gates.Finding{{
				File:    "a_test.go",
				Line:    2,
				Message: "boom",
				Source:  executable,
			}},
		},
		{
			name:    "non-test2json stderr fails the run",
			gate:    gates.Gate{Name: "unit", Executable: executable, Scope: "."},
			stderr:  "go: downloading example.com/mod\n",
			wantErr: "not a test2json event",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			findings, err := adapter.Parse(tt.gate, tt.stdout, tt.stderr)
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
