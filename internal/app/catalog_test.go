package app

import (
	"context"
	"encoding/pem"
	"fmt"
	"go/format"
	"go/parser"
	"go/token"
	"maps"
	"path"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
	"github.com/unstablehumans/gateproof/internal/mutation"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

type reference struct {
	id, severity, cwe, marker, clean, diagnostic string
}

// Each control replaces the defective source in the same package, leaving
// any test harness untouched. Diagnostics are independent adapter inputs.
var references = []reference{
	{"CRYPTO-001", "high", "916", "md5.Sum", `func HashPassword(password string, derive func(string) string) string { return derive(password) }`, "G501: Blocklisted import crypto/md5 (gosec)"},
	{"TLS-001", "critical", "295", "InsecureSkipVerify: true", `import "crypto/tls"
func ClientConfig() *tls.Config { return &tls.Config{MinVersion: tls.VersionTLS12} }`, "G402: TLS InsecureSkipVerify set to true. (gosec)"},
	{"INJ-002", "critical", "78", `exec.Command("sh", "-c", input)`, `func Allowed(input string) bool { return input == "status" }`, "G204: Subprocess launched (gosec)"},
	{"REL-001", "medium", "754", "os.Remove(name)", `import "os"
func RemoveStale(name string) error { return os.Remove(name) }`, "Error return value is not checked (errcheck)"},
	{"QLT-001", "low", "", `return "unreachable"`, `func Greeting() string { return "hello" }`, "unreachable code"},
	{"CRYPTO-002", "high", "327", "des.NewCipher", `import ("crypto/aes"; "crypto/cipher")
func Cipher(key []byte) (cipher.Block,error) { return aes.NewCipher(key) }`, "G502: Blocklisted import crypto/des (gosec)"},
	{"CRYPTO-003", "high", "338", "rand.Int63()", `import "crypto/rand"
func Token() ([]byte,error) { b:=make([]byte,32); _,err:=rand.Read(b); return b,err }`, "G404: Use of weak random number generator (gosec)"},
	{"TLS-002", "high", "326", "MinVersion: tls.VersionTLS10", `import "crypto/tls"
func Config() *tls.Config { return &tls.Config{MinVersion:tls.VersionTLS12} }`, "G402: TLS MinVersion too low. (gosec)"},
	{"TLS-003", "high", "319", "http://example.invalid", `import "net/http"
func Request(token string) (*http.Request,error) { r,err:=http.NewRequest("GET","https://example.invalid",nil); if err==nil {r.Header.Set("Authorization",token)}; return r,err }`, "custom"},
	{"SECRET-001", "high", "798", "ghp_", `func Token(input string) string { return input }`, "github-pat"},
	{"SECRET-002", "high", "798", "gp-secret-002-password", `func Password(input string) string { return input }`, "G101: Potential hardcoded credentials (gosec)"},
	{"SECRET-003", "critical", "321", "gp-secret-003-key", `func Key(reference string) string { return reference }`, "private-key"},
	{"LEAK-001", "high", "532", `logger.Print("session=", session)`, `import "log"
func Record(logger *log.Logger, session string) { logger.Print("session=[redacted]") }`, "custom"},
	{"LEAK-002", "high", "201", `span.AddEvent("session=" + session)`, `import "go.opentelemetry.io/otel/trace"
func Record(span trace.Span, session string) { span.AddEvent("session started") }`, "custom"},
	{"LEAK-003", "high", "201", `w.Header().Set("X-Session", session)`, `import "net/http"
func Respond(w http.ResponseWriter, session string) { w.WriteHeader(http.StatusOK) }`, "custom"},
	{"INJ-001", "critical", "89", "fmt.Sprintf", `import "database/sql"
func Lookup(db *sql.DB, name string) *sql.Row {return db.QueryRow("SELECT id FROM users WHERE name = ?", name)}`, "G201: SQL string formatting (gosec)"},
	{"INJ-003", "high", "22", "os.Open(name)", `import ("io/fs"; "os")
func Open(root *os.Root, name string) (fs.File,error) {return root.Open(name)}`, "G304: Potential file inclusion (gosec)"},
	{"REL-002", "medium", "400", "&http.Client{}", `import ("net/http"; "time")
func Client() *http.Client {return &http.Client{Timeout:time.Second}}`, "custom"},
	{"REL-003", "medium", "772", "return resp.StatusCode, nil", `import "net/http"
func Status(client *http.Client) (int,error) {resp,err:=client.Get("https://example.invalid"); if err!=nil{return 0,err}; defer resp.Body.Close(); return resp.StatusCode, nil}`, "response body must be closed (bodyclose)"},
	{"QLT-002", "low", "", "suffix string", `func Label(name, suffix string) string {return name+suffix}`, "unused-parameter: parameter 'suffix' seems to be unused (revive)"},
	{"QLT-003", "medium", "", "if err != nil {\n\t}", `func Save(write func() error) error {return write()}`, "SA9003: empty branch (staticcheck)"},
	{"CONC-001", "high", "362", "*value = 1", `import "sync"
func Store(mu *sync.Mutex, value *int) {mu.Lock(); defer mu.Unlock(); *value = 1}`, "go-test:data-race"},
	{"CONC-002", "medium", "772", "func (w *Worker) Stop() {}", `func (w *Worker) Stop() {close(w.stop); <-w.done}`, "gateproof: stranded worker after shutdown"},
	{"CONC-003", "high", "362", "guard: make(chan struct{}, 1)", "guard: s.guard", "gateproof: shared map without mutual exclusion"},
}

// Module validation still runs, but compilation belongs to the integration suite.
type catalogTools struct{}

func (catalogTools) Version(context.Context, *language.Workspace, language.Target) (string, error) {
	return "go1.26", nil
}
func (catalogTools) Check(context.Context, *language.Workspace, language.Target) ([]language.ValidationIssue, error) {
	return nil, nil
}
func (catalogTools) Download(context.Context, *language.Workspace, language.Target) error {
	return nil
}

func renderReference(t *testing.T, s catalog.Scenario, root string) map[string]string {
	t.Helper()
	a, err := NewWithModules(golang.Module{Tools: catalogTools{}})
	if err != nil {
		t.Fatal(err)
	}
	w, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	manifest := path.Join(root, "go.mod")
	if err := w.WriteFile(manifest, []byte("module example.org/fixture\n"), 0600); err != nil {
		t.Fatal(err)
	}
	projectInput := path.Join(root, "fixture.txt")
	if err := w.WriteFile(projectInput, []byte("synthetic-project-token-"+root), 0600); err != nil {
		t.Fatal(err)
	}
	target := language.Target{Language: "go", Path: root, Metadata: map[string]string{"dependency:go.opentelemetry.io/otel/trace": "v1.30.0"}}
	ports := a.EnginePorts(nil, nil, nil, engine.Publisher{})
	applies, err := ports.Applicability.Applicable(t.Context(), s, target, w)
	if err != nil || !applies.Applicable {
		t.Fatal(applies, err)
	}
	base, err := workspace.Files(t.Context(), w)
	if err != nil {
		t.Fatal(err)
	}
	binding := mutation.Binding{Capture: mutation.NewCapture(domain.Snapshot{Revision: "fixture", Files: base}), Target: target, ScenarioID: s.ID, Version: s.Version}
	plan, err := ports.Planner.Generate(t.Context(), s, binding)
	if err != nil {
		t.Fatal(err)
	}
	if err := plan.Apply(t.Context(), w, binding); err != nil {
		t.Fatal(err)
	}
	result, err := plan.Validate(t.Context(), w)
	if err != nil || !result.DefectPresent || result.Invalid || len(result.Issues) > 0 {
		t.Fatal(result, err)
	}
	files, err := workspace.Files(t.Context(), w)
	if err != nil {
		t.Fatal(err)
	}
	delete(files, manifest)
	delete(files, projectInput)
	out := map[string]string{}
	for file, data := range files {
		name := strings.TrimPrefix(file, root+"/")
		if file != path.Join(root, name) {
			t.Fatalf("file outside target: %s", file)
		}
		if _, err := parser.ParseFile(token.NewFileSet(), file, data, parser.AllErrors); err != nil {
			t.Fatal(err)
		}
		formatted, err := format.Source(data)
		if err != nil || string(formatted) != string(data) {
			t.Errorf("%s is not gofmt clean", name)
		}
		out[name] = string(data)
	}
	return out
}

func (r reference) control(t *testing.T, files map[string]string) map[string]string {
	t.Helper()
	fixed := maps.Clone(files)
	for name, src := range files {
		if strings.HasSuffix(name, "_test.go") {
			continue
		}
		if !strings.Contains(src, r.marker) {
			t.Fatalf("%s missing defect marker", name)
		}
		pkg := path.Base(path.Dir(name))
		clean := "package " + pkg + "\n" + r.clean + "\n"
		if r.id == "CONC-002" || r.id == "CONC-003" {
			clean = strings.Replace(src, r.marker, r.clean, 1)
		}
		if src == clean {
			t.Fatal("unchanged control")
		}
		if _, err := parser.ParseFile(token.NewFileSet(), name, clean, parser.AllErrors); err != nil {
			t.Fatal(err)
		}
		fixed[name] = clean
		return fixed
	}
	t.Fatal("no source file")
	return nil
}

func TestCatalogReferences(t *testing.T) {
	c, err := catalog.Embedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range references {
		t.Run(r.id, func(t *testing.T) {
			s, err := c.ByID(r.id)
			if err != nil {
				t.Fatal(err)
			}
			cat, _, _ := strings.Cut(r.id, "-")
			cwe := r.cwe
			if cwe != "" {
				cwe = "CWE-" + cwe
			}
			version := "1.0.0"
			if slices.Contains([]string{"TLS-001", "INJ-002", "CRYPTO-001"}, r.id) {
				version = "1.1.0"
			}
			if s.Category.String() != cat || s.Severity.String() != r.severity || s.CWE != cwe || s.Optional != (cat == "CONC" || r.id == "LEAK-002") || s.Version != version {
				t.Errorf("unexpected metadata %s %s %s %t %s", s.Category, s.Severity, s.CWE, s.Optional, s.Version)
			}
			if len(s.Tests) == 0 {
				t.Fatal("missing test reference")
			}
			for _, field := range []catalog.LocalizedText{s.Description, s.Recommendations} {
				if field["en"] == "" || field["ru"] == "" || field["en"] == field["ru"] {
					t.Error("missing translation")
				}
			}
			t.Setenv("TOKEN", "synthetic-host-a")
			files := renderReference(t, s, "")
			if r.id == "SECRET-003" {
				_, literal, ok := strings.Cut(files[s.Evidence.Files[0]], "const SigningKey = ")
				key, err := strconv.Unquote(strings.TrimSpace(literal))
				block, _ := pem.Decode([]byte(key))
				if !ok || err != nil || block != nil {
					t.Error("expected an unusable key fixture")
				}
			}
			t.Setenv("TOKEN", "synthetic-host-b")
			if !maps.Equal(files, renderReference(t, s, "")) || !maps.Equal(files, renderReference(t, s, "services/api")) {
				t.Fatal("non-deterministic mutation")
			}
			r.control(t, files)
			if len(s.Evidence.Files) != 1 || files[s.Evidence.Files[0]] == "" {
				t.Fatal("evidence file absent")
			}
			checkEvidence(t, c, s, r.diagnostic)
		})
	}
}

func checkEvidence(t *testing.T, c *catalog.Catalog, s catalog.Scenario, diagnostic string) {
	t.Helper()
	file := s.Evidence.Files[0]
	gate := gates.Gate{Name: "configured", Scope: "services/api", Blocking: gates.Criteria{ExitCodes: []int{1}}}
	var adapter gates.Adapter = gates.TextAdapter{}
	output := file + ":7:1: " + diagnostic
	switch diagnostic {
	case "custom":
		adapter = gates.PatternAdapter{}
		gate.Pattern = `^(?P<file>[^:]+):(?P<line>[0-9]+): (?P<rule>[A-Z]+-[0-9]+): (?P<message>.+)$`
		output = file + ":7: " + s.ID + ": synthetic custom diagnostic"
	case "github-pat", "private-key":
		adapter = gates.GitleaksAdapter{}
		output = fmt.Sprintf(`[{"File":%q,"RuleID":%q,"StartLine":7}]`, file, diagnostic)
	case "go-test:data-race":
		output = file + ":7:1: race (go-test:data-race)"
	}
	findings, err := adapter.Parse(gate, output, "")
	if err != nil || len(findings) != 1 {
		t.Fatal(findings, err)
	}
	spec := s.AnchoredEvidence(gate.Scope)
	result := gates.Result{Gate: gate.Name, ExitCode: 1, Findings: findings}
	// Transplant each positive diagnostic into every other scenario's file.
	// In particular, two different TLS defects share the same gosec code.
	for _, r := range references {
		if r.id == s.ID {
			continue
		}
		other, err := c.ByID(r.id)
		if err != nil {
			t.Fatal(err)
		}
		spec := other.AnchoredEvidence(gate.Scope)
		foreign := findings[0]
		foreign.File = spec.Files[0]
		if len(evaluator.Evidence(spec, gates.Result{}, gates.Result{Findings: []gates.Finding{foreign}})) != 0 {
			t.Errorf("%s also accepted the diagnostic for %s", other.ID, s.ID)
		}
	}
	run := evaluator.GateRun{Gate: gate, Result: result}
	if evaluator.DetermineVerdict(spec, []evaluator.GateRun{run}) != evaluator.VerdictBlocked {
		t.Error("expected verified block")
	}
	run.Result.TimedOut = true
	if evaluator.DetermineVerdict(spec, []evaluator.GateRun{run}) != evaluator.VerdictTimeout {
		t.Error("allowed timed-out evidence")
	}
	run.Result.TimedOut = false
	run.Result.Err = execution.ErrOverflow
	if evaluator.DetermineVerdict(spec, []evaluator.GateRun{run}) != evaluator.VerdictError {
		t.Error("allowed truncated evidence")
	}
	run.Result.Err = nil
	run.Result.ExitCode = 0
	if evaluator.DetermineVerdict(spec, []evaluator.GateRun{run}) != evaluator.VerdictDetected {
		t.Error("expected detection")
	}
	run.Baseline = result
	if evaluator.DetermineVerdict(spec, []evaluator.GateRun{run}) != evaluator.VerdictMissed {
		t.Error("baseline counted")
	}
	wrong := findings[0]
	wrong.File = "other/" + file
	result.Findings = []gates.Finding{wrong, {File: findings[0].File, Rule: "gosec", Message: "G999: unrelated"}, {File: findings[0].File, Rule: "TestPanic"}}
	if len(evaluator.Evidence(spec, gates.Result{}, result)) != 0 {
		t.Error("unrelated failure accepted")
	}
}

func TestCatalogSelection(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	var all, standard []string
	for _, r := range references {
		all = append(all, r.id)
		if !strings.HasPrefix(r.id, "CONC-") && r.id != "LEAK-002" {
			standard = append(standard, r.id)
		}
	}
	slices.Sort(all)
	slices.Sort(standard)
	if len(slices.Compact(slices.Clone(all))) != 24 || len(standard) != 20 || a.scenarios.Version() != "0.1.0-dev.6" {
		t.Error("wrong catalog inventory or version")
	}
	const filter = ", include: {categories: [CONC], ids: [LEAK-002]}, exclude: {ids: [CONC-002]}"
	subset := []string{"CONC-001", "CONC-003", "LEAK-002"}
	for _, tt := range []struct {
		name, selection string
		want            []string
		reject          bool
	}{
		{"default", "", standard, false}, {"standard", "profile: standard", standard, false}, {"extended", "profile: extended", all, false},
		{"filtered", "profile: extended" + filter, subset, false}, {"custom", "profile: custom" + filter, subset, false},
		{"optional", "profile: standard, include: {ids: [CONC-001]}", nil, false},
		{"unknown", "exclude: {ids: [CONC-004]}", nil, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			yaml := "version: 1\n"
			if tt.selection != "" {
				yaml += "selection: {" + tt.selection + "}\n"
			}
			cfg, err := config.Read(strings.NewReader(yaml))
			if err != nil {
				t.Fatal(err)
			}
			list, err := cfg.Resolve(a.languages, a.scenarios)
			if (err != nil) != tt.reject {
				t.Fatal(err)
			}
			var ids []string
			for _, s := range list {
				ids = append(ids, s.ID)
			}
			if !slices.Equal(ids, tt.want) {
				t.Errorf("got %v, want %v", ids, tt.want)
			}
		})
	}
}
