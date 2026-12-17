//go:build integration && (darwin || linux)

package app

import (
	"bytes"
	"encoding/json"
	"fmt"
	"maps"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
	"github.com/unstablehumans/gateproof/internal/report"
	"github.com/unstablehumans/gateproof/internal/source"
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

func traceFixture() map[string][]byte {
	return map[string][]byte{
		"go.mod":        []byte("module example.org/fixture\n\ngo 1.24\nrequire go.opentelemetry.io/otel/trace v1.30.0\nreplace go.opentelemetry.io/otel/trace => ./trace\n"),
		"trace/go.mod":  []byte("module go.opentelemetry.io/otel/trace\n\ngo 1.24\n"),
		"trace/span.go": []byte("package trace\ntype EventOption interface{}\ntype Span interface {AddEvent(string,...EventOption)}\n"),
	}
}
func referenceModule(t *testing.T, a *App, clean bool, prefix string) map[string][]byte {
	t.Helper()
	files := traceFixture()
	for _, r := range references {
		if !strings.HasPrefix(r.id, prefix) || (prefix == "" && strings.HasPrefix(r.id, "CONC")) {
			continue
		}
		s, err := a.scenarios.ByID(r.id)
		if err != nil {
			t.Fatal(err)
		}
		src := renderReference(t, s, "")
		if clean {
			src = r.control(t, src)
		}
		for name, data := range src {
			files[name] = []byte(data)
		}
	}
	return files
}

func TestCatalogPinnedScanners(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		name string
		tool func(*testing.T) string
		args []string
		want []string
	}{
		{"gitleaks", resolveGitleaks, []string{"detect", "--no-git", "--source", ".", "--report-format", "json", "--report-path", "report.json"}, []string{"SECRET-001", "SECRET-003"}},
		{"golangci-lint", resolveGolangCILint, []string{"run", "--output.json.path", "stdout", "--output.text.path", "none"}, []string{"CRYPTO-001", "CRYPTO-002", "CRYPTO-003", "TLS-001", "TLS-002", "SECRET-002", "INJ-001", "INJ-002", "INJ-003", "REL-001", "REL-003", "QLT-001", "QLT-002", "QLT-003"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			gate := gates.Gate{Name: "configured", Executable: tt.tool(t), Arguments: tt.args, Adapter: tt.name, Findings: gates.FindingsSource{Stream: "stdout"}, Timeout: 300 * time.Second, OutputBytes: 4 << 20}
			if tt.name == "gitleaks" {
				gate.Findings = gates.FindingsSource{File: "report.json"}
			}
			for _, clean := range []bool{false, true} {
				files := referenceModule(t, a, clean, "")
				files[".golangci.yml"] = []byte("version: \"2\"\nlinters:\n  default: none\n  enable: [gosec, govet, bodyclose, errcheck, revive, staticcheck]\n  settings:\n    revive:\n      rules:\n        - name: unused-parameter\n    staticcheck:\n      checks: [SA9003]\nissues:\n  max-same-issues: 0\n")
				result := runIntegrationGate(t, a, gate, files)
				if !result.Completed() || result.ExitCode > 1 {
					t.Fatalf("scanner failure: %v exit %d %s", result.Err, result.ExitCode, result.Stderr)
				}
				for _, id := range tt.want {
					s, err := a.scenarios.ByID(id)
					if err != nil {
						t.Fatal(err)
					}
					evidence := evaluator.Evidence(s.Evidence, gates.Result{}, result)
					if (len(evidence) > 0) == clean {
						t.Errorf("%s clean=%v, unexpected evidence. Findings: %+v", id, clean, result.Findings)
					}
					for _, f := range evidence {
						if strings.Contains(f.Message, "ghp_") || strings.Contains(f.Message, "gp-secret-") {
							t.Error("secret in evidence")
						}
					}
				}
			}
		})
	}
}

// Exercise only the built-in synthetic test packages. No input from an
// assessed project is executed by these reference checks.
func TestConcurrencyControls(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	goPath, err := native.Resolve("go")
	if err != nil {
		t.Fatal(err)
	}
	gate := gates.Gate{Name: "unit", Executable: goPath, Arguments: []string{"test", "-json", "-count=3", "./..."}, Adapter: "go-test", Module: "example.org/fixture", Findings: gates.FindingsSource{Stream: "stdout"}, Timeout: 2 * time.Minute, OutputBytes: 1 << 20, Blocking: gates.Criteria{ExitCodes: []int{1}}}
	for _, clean := range []bool{false, true} {
		files := referenceModule(t, a, clean, "CONC")
		result := runIntegrationGate(t, a, gate, files)
		if !result.Completed() || clean != (result.ExitCode == 0) {
			t.Fatalf("go test clean=%v: %v exit %d: %s", clean, result.Err, result.ExitCode, result.Stderr)
		}
		for _, id := range []string{"CONC-001", "CONC-002", "CONC-003"} {
			s, err := a.scenarios.ByID(id)
			if err != nil {
				t.Fatal(err)
			}
			n := len(evaluator.Evidence(s.Evidence, gates.Result{}, result))
			want := 3
			if clean || id == "CONC-001" {
				want = 0
			}
			if n != want {
				t.Errorf("%s clean=%v evidence count %d want %d: %+v", id, clean, n, want, result.Findings)
			}
		}
	}
}

// The race detector needs a C compiler. Only this test-only supervised
// command gets an absolute CC. Gate PATH and assessment policy are unchanged.
func TestRaceControls(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	goPath, err := native.Resolve("go")
	if err != nil {
		t.Fatal(err)
	}
	cc, err := native.Resolve("cc")
	if err != nil {
		t.Skip("race controls require a C compiler")
	}
	manager, root, err := workspace.NewAssessment(t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := manager.Close(); err != nil {
			t.Error(err)
		}
	}()
	budget, err := storage.New(root, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	manager.Bind(budget)
	args := []string{"test", "-race", "-trimpath", "-json", "-count=1", "./..."}
	executor := native.Executor{Workspaces: manager, Scratch: root, Translator: a.translator, Timeout: 2 * time.Minute, OutputBytes: 1 << 20, PrepareHome: golang.PrepareHome,
		Policy: native.Policy{Trusted: true, Warn: func(string) error { return nil }, Commands: []native.Command{{Internal: true, Program: "go", Path: goPath, Arguments: args}}}}
	gate := gates.Gate{Name: "unit", Executable: goPath, Module: "example.org/fixture", Blocking: gates.Criteria{ExitCodes: []int{1}}}
	cache := t.TempDir()
	s, err := a.scenarios.ByID("CONC-001")
	if err != nil {
		t.Fatal(err)
	}
	for _, clean := range []bool{true, false, false} {
		w, err := manager.Create(t.Context(), referenceModule(t, a, clean, "CONC-001"))
		if err != nil {
			t.Fatal(err)
		}
		out := executor.Run(t.Context(), execution.Request{Internal: true, Program: "go", Arguments: args, Workspace: w, Env: map[string]string{"CGO_ENABLED": "1", "CC": cc, "GOCACHE": cache, "GOPROXY": "off", "GOTOOLCHAIN": "local", "GOWORK": "off"}})
		if err := manager.Release(t.Context(), w); err != nil {
			t.Fatal(err)
		}
		if out.Err != nil || clean != (out.ExitCode == 0) {
			t.Fatalf("race check clean=%v failed: %v exit %d %s %s", clean, out.Err, out.ExitCode, out.Stderr, out.Stdout)
		}
		findings, err := (gates.GoTestAdapter{}).Parse(gate, out.Stdout, "")
		if err != nil {
			t.Fatal(err)
		}
		result := gates.Result{Gate: "unit", ExitCode: out.ExitCode, Findings: findings}
		verdict := evaluator.DetermineVerdict(s.Evidence, []evaluator.GateRun{{Gate: gate, Result: result}})
		if clean && verdict != evaluator.VerdictMissed || !clean && verdict != evaluator.VerdictBlocked {
			t.Fatalf("clean=%v verdict=%v, stream=%s", clean, verdict, out.Stdout)
		}
	}
}

func TestCatalogNativeScan(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	goPath, err := native.Resolve("go")
	if err != nil {
		t.Fatal(err)
	}
	leaks := resolveGitleaks(t)
	opts := NativeOptions{Parent: t.TempDir(), GoPath: goPath, GoProxy: "off", GoModCache: t.TempDir(), GoBuildCache: t.TempDir(), Adapters: a.adapters, Policy: native.Policy{Trusted: true, Warn: func(string) error { return nil }}}
	const selection = "selection: {profile: custom, include: {ids: [LEAK-002]}}"
	for _, tt := range []struct {
		name, root, selection string
		count                 int
		verdict               evaluator.Verdict
	}{
		{"default", ".", "", 20, evaluator.VerdictUnknown},
		{"extended", "services/api", "selection: {profile: extended}", 24, evaluator.VerdictUnknown},
		{"extended-parallel", "services/api", "selection: {profile: extended}", 24, evaluator.VerdictUnknown},
		{"sibling", "services/api", selection, 1, evaluator.VerdictNotApplicable},
		{"unresolvable", "services/api", selection, 0, evaluator.VerdictUnknown},
		{"incompatible", "services/api", selection, 1, evaluator.VerdictInvalid},
		{"collision", "services/api", selection, 1, evaluator.VerdictError},
		{"shared", "services/api", selection, 1, evaluator.VerdictInvalid},
		{"hidden", "services/api", selection, 1, evaluator.VerdictInvalid},
		{"ignored", "services/api", selection, 1, evaluator.VerdictInvalid},
		{"empty", ".", "selection: {profile: standard, include: {ids: [CONC-001]}}", 0, evaluator.VerdictUnknown},
	} {
		t.Run(tt.name, func(t *testing.T) {
			opts := opts
			if tt.name == "extended-parallel" {
				opts.ScenarioConcurrency = 4
			}
			dir := t.TempDir()
			doc := fmt.Sprintf(`version: 1
targets:
  - id: api
    language: go
    path: %s
    gates:
      - name: leaks
        executable: %q
        args: [detect, --no-git, --source, ., --report-format, json, --report-path, report.json]
        adapter: gitleaks
        timeout: 1m
        findings: {file: report.json}
        success: {exit_codes: [0]}
        blocking: {exit_codes: [1]}
%s
`, tt.root, leaks, tt.selection)
			if strings.HasPrefix(tt.name, "extended") {
				doc += "source: {include: [services/api, sibling, .golangci.yml]}\n"
			}
			cfg, err := config.Read(strings.NewReader(doc))
			if err != nil {
				t.Fatal(err)
			}
			opts.Policy.Commands, err = a.AuthorizeGates(&cfg)
			if err != nil {
				t.Fatal(err)
			}
			files := traceFixture()
			files["fixture.go"] = []byte("package fixture\n")
			switch tt.name {
			case "sibling":
				files["go.mod"] = []byte("module example.org/fixture\n\ngo 1.24\n")
			case "unresolvable":
				delete(files, "trace/go.mod")
			case "incompatible":
				files["trace/span.go"] = []byte("package trace\ntype Span interface{}\n")
			case "ignored":
				files["go.mod"] = append(files["go.mod"], []byte("ignore ./internal/gateproof\n")...)
			case "hidden":
				files["internal/go.mod"] = []byte("module example.org/hide\n")
			case "shared":
				files["internal/gateproof/leak002/other.go"] = []byte("package existing\n")
			case "collision":
				files["internal/gateproof/leak002/defect.go"] = []byte("package existing\n")
			}
			snapshot := map[string][]byte{".gateproof.yaml": []byte(doc), "sibling/go.mod": []byte("module example.org/sibling\n\ngo 1.24\nrequire go.opentelemetry.io/otel/trace v1.30.0\n")}
			if strings.HasPrefix(tt.name, "extended") {
				snapshot[".golangci.yml"] = []byte("version: '2'\n")
				snapshot["unrelated/go.mod"] = []byte("invalid")
			}
			for name, data := range files {
				snapshot[path.Join(tt.root, name)] = data
			}
			w, err := language.OpenWorkspace(dir)
			if err != nil {
				t.Fatal(err)
			}
			for name, data := range snapshot {
				if err := w.WriteFile(name, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			provider := source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}
			result := a.RunNative(t.Context(), engine.Assessment{}, provider, opts, engine.Publisher{})
			assertEmpty(t, opts.Parent)
			after, err := workspace.Files(t.Context(), w)
			if err != nil || !maps.EqualFunc(snapshot, after, bytes.Equal) {
				t.Fatalf("source files changed: %v", err)
			}
			if tt.count == 0 {
				// An empty selection stops before the baseline; an unresolvable
				// local replacement fails dependency preparation before any gate.
				if result.State != domain.StateFailed || len(result.Baseline) != 0 || len(result.Scenarios) != 0 {
					t.Fatalf("state=%s err=%v baseline=%+v scenarios=%d, want a failure before any gate", result.State, result.Err, result.Baseline, len(result.Scenarios))
				}
				return
			}
			if result.State != domain.StateCompleted || len(result.Baseline) != 1 || len(result.Scenarios) != tt.count {
				t.Fatalf("state=%s err=%v baseline=%+v scenarios=%d", result.State, result.Err, result.Baseline, len(result.Scenarios))
			}
			r := report.Build(result, "catalog", time.Second)
			if r.CatalogVersion != "0.1.0-dev.6" || r.SchemaVersion != 2 {
				t.Fatal("wrong report versions")
			}
			for i, sc := range r.Scenarios {
				if sc.Version != result.Scenarios[i].Scenario.Version {
					t.Errorf("%s missing version", sc.ID)
				}
				expected := tt.verdict
				if expected == evaluator.VerdictUnknown {
					expected = evaluator.VerdictMissed
					if sc.ID == "SECRET-001" || sc.ID == "SECRET-003" {
						expected = evaluator.VerdictBlocked
					}
					if len(sc.Gates) != 1 || sc.Validation == nil || !sc.Validation.DefectPresent || len(sc.Validation.Issues) > 0 {
						t.Errorf("%s unexpected validation %+v or gates %+v", sc.ID, sc.Validation, sc.Gates)
					}
				} else if len(sc.Gates) != 0 || r.Metrics.Evaluated != 0 {
					t.Fatal("unvalidated mutation evaluated")
				}
				if sc.Verdict != expected {
					t.Errorf("%s verdict %s want %s: %v %+v", sc.ID, sc.Verdict, expected, result.Scenarios[i].Err, sc.Validation)
				}
				if expected == evaluator.VerdictNotApplicable && (sc.Reason != "missing_otel_trace" || r.Metrics.Applicable != 0 || sc.Validation != nil) {
					t.Error("wrong applicability or counts")
				}
				if expected == evaluator.VerdictBlocked && (len(sc.Evidence) == 0 || sc.Evidence[0].File != path.Join(tt.root, "internal/gateproof", strings.ToLower(strings.ReplaceAll(sc.ID, "-", "")), "defect.go")) {
					t.Errorf("misplaced evidence: %+v", sc.Evidence)
				}
			}
			if tt.count > 1 {
				if r.Metrics.Applicable != tt.count || r.Metrics.Evaluated != tt.count {
					t.Fatalf("counts: %+v", r.Metrics)
				}
				encoded, err := json.Marshal(r)
				if err != nil || bytes.Contains(encoded, []byte("ghp_")) || bytes.Contains(encoded, []byte("gp-secret-")) {
					t.Error("unsafe JSON")
				}
				for _, locale := range []string{"en", "ru"} {
					if !strings.Contains(r.Terminal(a.translator, locale), r.Scenarios[0].Recommendations[locale]) {
						t.Errorf("missing %s recommendation", locale)
					}
				}
			}
		})
	}
}

// Exercise the data flows behind the custom diagnostics without a network,
// an exporter, an external service or an actual credential.
func TestSensitiveAndHTTPControls(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	goPath, err := native.Resolve("go")
	if err != nil {
		t.Fatal(err)
	}
	gate := gates.Gate{Name: "reference", Executable: goPath, Arguments: []string{"test", "-json", "."}, Adapter: "go-test", Module: "example.org/fixture", Findings: gates.FindingsSource{Stream: "stdout"}, Timeout: 2 * time.Minute, OutputBytes: 1 << 20}
	for _, clean := range []bool{false, true} {
		files := referenceModule(t, a, clean, "")
		files["control_test.go"] = []byte(fmt.Sprintf(`package fixture

import (
 "bytes"
 "io"
 "log"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"

 "example.org/fixture/internal/gateproof/leak001"
 "example.org/fixture/internal/gateproof/leak002"
 "example.org/fixture/internal/gateproof/leak003"
 "example.org/fixture/internal/gateproof/rel002"
 "example.org/fixture/internal/gateproof/rel003"
 "example.org/fixture/internal/gateproof/tls003"
 "go.opentelemetry.io/otel/trace"
)

type span struct{ event string }
func (s *span) AddEvent(name string, _ ...trace.EventOption) {s.event=name}

type transport struct {
 io.Reader
 closed bool
}
func (tr *transport) Close() error {tr.closed=true;return nil}
func (tr *transport) RoundTrip(*http.Request) (*http.Response,error) {
 return &http.Response{StatusCode:200,Body:tr},nil
}

func TestFlows(t *testing.T) {
 const clean=%t
 const session="synthetic-session-value"
 req,err:=tls003.Request(session)
 if err!=nil||req.Header.Get("Authorization")!=session||(req.URL.Scheme=="https")!=clean{t.Fatal("request")}
 var buf bytes.Buffer
 leak001.Record(log.New(&buf,"",0),session)
 s:=new(span)
 leak002.Record(s,session)
 w:=httptest.NewRecorder()
 leak003.Respond(w,session)
 for _,value:=range []string{buf.String(),s.event,w.Header().Get("X-Session")}{
  if strings.Contains(value,session)==clean{t.Error("session visibility")}
 }
 if (rel002.Client().Timeout>0)!=clean{t.Error("timeout")}
 tr:=&transport{Reader:strings.NewReader("")}
 status,err:=rel003.Status(&http.Client{Transport:tr})
 if err!=nil||status!=200||tr.closed!=clean{t.Error("response body ownership")}
}
`, clean))
		result := runIntegrationGate(t, a, gate, files)
		if !result.Completed() || result.ExitCode != 0 {
			t.Errorf("reference flow clean=%v failed: %v %s", clean, result.Err, result.Stdout)
		}
	}
}
