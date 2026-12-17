//go:build integration

package source

import (
	"context"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
)

type integrationTools struct{}

func (integrationTools) Version(context.Context, *language.Workspace, language.Target) (string, error) {
	return "go1.26.0", nil
}

func (integrationTools) Check(context.Context, *language.Workspace, language.Target) ([]language.ValidationIssue, error) {
	return nil, nil
}

func (integrationTools) Download(context.Context, *language.Workspace, language.Target) error {
	return nil
}

type recordingPorts struct {
	t      *testing.T
	calls  []gates.Gate
	active int
}

func (r *recordingPorts) Allocate(ctx context.Context, snapshot domain.Snapshot) (*language.Workspace, error) {
	w, err := language.OpenWorkspace(r.t.TempDir())
	if err != nil {
		return nil, err
	}
	if err = snapshot.Walk(ctx, func(name string, _ int64, r io.Reader) error {
		b, e := io.ReadAll(r)
		if e != nil {
			return e
		}
		return w.WriteFile(name, b, 0600)
	}); err != nil {
		return nil, err
	}
	r.active++
	return w, nil
}

func (r *recordingPorts) Release(context.Context, *language.Workspace) error { r.active--; return nil }
func (r *recordingPorts) RunGate(_ context.Context, g gates.Gate, w *language.Workspace) (gates.Result, error) {
	content, err := fs.ReadFile(w.FS(), "go.mod")
	if err != nil || string(content) != "module example.org/project\n" {
		r.t.Fatal("revision drift")
	}
	r.calls = append(r.calls, g)
	return gates.NewResult(g.Name, 0, "", "", time.Second, nil), nil
}

func (*recordingPorts) Name() string                                              { return "go-test" }
func (*recordingPorts) Parse(gates.Gate, string, string) ([]gates.Finding, error) { return nil, nil }

// patternRecordingAdapter serves the pattern adapter name for the
// developer configuration sample, whose custom-scan gate uses it.
type patternRecordingAdapter struct{}

func (patternRecordingAdapter) Name() string { return "pattern" }
func (patternRecordingAdapter) Parse(gates.Gate, string, string) ([]gates.Finding, error) {
	return nil, nil
}

type changingLocal struct {
	Local
	t *testing.T
}

type changingSession struct {
	domain.Session
	changingLocal
}

func (l changingLocal) Open(ctx context.Context) (domain.Session, error) {
	s, e := l.Local.Open(ctx)
	return changingSession{s, l}, e
}
func (l changingSession) Capture(ctx context.Context, scope domain.Scope) (domain.Snapshot, error) {
	snap, err := l.Session.Capture(ctx, scope)
	if err == nil {
		for _, file := range []string{"go.mod", ".gateproof.yaml"} {
			if e := os.WriteFile(filepath.Join(l.Dir, file), []byte("changed"), 0600); e != nil {
				l.t.Fatal(e)
			}
		}
	}
	return snap, err
}

func TestProjectSourcesThroughComposition(t *testing.T) {
	example, err := os.ReadFile("../../docs/developer/configuration.yaml")
	if err != nil {
		t.Fatal(err)
	}
	doc := []byte(strings.Replace(string(example), "services/api", ".", 1) + "\nsource: {include: [go.mod]}\n")
	root := t.TempDir()
	for file, data := range map[string][]byte{"go.mod": []byte("module example.org/project\n"), ".gateproof.yaml": doc} {
		if err := os.WriteFile(filepath.Join(root, file), data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	application, err := app.NewWithModules(golang.Module{Tools: integrationTools{}})
	if err != nil {
		t.Fatal(err)
	}
	g, sha, _, _ := remoteFixture(t, "go.mod")
	l := changingLocal{Local{Dir: root, Policy: g.Policy}, t}
	var previous engine.Result
	for i, provider := range []engine.SourceProvider{l, g} {
		rec := &recordingPorts{t: t}
		p := application.EnginePorts(provider, rec, rec, engine.Publisher{})
		p.Adapters, err = gates.NewRegistry(rec, patternRecordingAdapter{})
		if err != nil {
			t.Fatal(err)
		}
		p.Catalog, err = catalog.New("1", []catalog.Scenario{{
			ID:          "CRYPTO-001",
			Version:     "1",
			Category:    domain.CategoryCrypto,
			Severity:    domain.SeverityHigh,
			Description: catalog.LocalizedText{"en": "example"},
			Implementations: []catalog.Implementation{{
				Language: "go",
				Files: []catalog.FileSpec{{Path: "added.go",
					Content: "package example"}},
				Applicability: func(language.Facts) (bool, string) { return true, "" },
			}},
			Evidence:        catalog.EvidenceSpec{Files: []string{"added.go"}},
			Recommendations: catalog.LocalizedText{"en": "example"},
			Tests:           []string{"example"},
		}})
		if err != nil {
			t.Fatal(err)
		}
		project := &engine.Project{}
		if i == 1 {
			dir, err := os.OpenRoot(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = dir.Close() }()
			project.ConfigFile = filepath.Join(dir.Name(), "explicit.yaml")
			if err := dir.WriteFile("explicit.yaml", doc, 0600); err != nil {
				t.Fatal(err)
			}
		}
		got := engine.Run(t.Context(), engine.Assessment{Project: project}, p)
		// The sample declares a repository custom-scan gate and the
		// target unit gate; both run on the baseline and the scenario.
		if got.State != domain.StateCompleted ||
			rec.active != 0 ||
			len(rec.calls) != 4 ||
			rec.calls[0].Scope != "." ||
			got.Target.ID != "api" ||
			got.Target.Metadata["version"] != "go1.26.0" {
			t.Fatal(got, rec)
		}
		if i == 1 && (got.Revision != sha ||
			previous.Revision == sha ||
			!reflect.DeepEqual(got.Settings, previous.Settings) ||
			!reflect.DeepEqual(got.Target, previous.Target)) {
			t.Fatal("different effective inputs")
		}
		previous = got
	}
}

// Exercise smart HTTPS and production composition together without contacting
// a remote host. Only the transport is substituted, using a complete Git pack.
func TestRemoteNativeScan(t *testing.T) {
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(t.TempDir(), "explicit.yaml")
	const doc = `version: 1
selection: {profile: custom, include: {ids: [LEAK-002]}}
gates:
  - {name: check, executable: go, args: [version], adapter: text, timeout: 10s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}
`
	if err = os.WriteFile(file, []byte(doc), 0600); err != nil {
		t.Fatal(err)
	}
	for _, ref := range []string{"", "main", "v1", "commit", "dup", "missing"} {
		t.Run("ref-"+ref, func(t *testing.T) {
			remote, sha, refs, pack := remoteFixture(t, "go.mod")
			remote.Ref = ref
			if ref == "commit" {
				remote.Ref = sha
			}
			warnings := 0
			parent := t.TempDir()
			got := a.Scan(t.Context(), app.ScanOptions{ConfigFile: file, Source: remote, Parent: parent, Warn: func(string) error { warnings++; return nil }}, engine.Publisher{})
			if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
				t.Errorf("workspace remains: %v %v", entries, err)
			}
			if ref == "dup" || ref == "missing" {
				if got.State != domain.StateFailed || warnings != 0 || got.Revision != "" {
					t.Fatal("unexpected fallback or command")
				}
				return
			}
			if !refs.closed || !pack.closed || got.State != domain.StateCompleted || got.Revision != sha || warnings != 1 || len(got.Baseline) != 1 || len(got.Scenarios) != 1 || got.Scenarios[0].Reason != "missing_otel_trace" {
				t.Errorf("%v rev %s warning count %d: %v", got.State, got.Revision, warnings, got.Err)
			}
		})
	}
}
