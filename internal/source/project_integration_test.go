//go:build integration

package source

import (
	"context"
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

type recordingPorts struct {
	t      *testing.T
	calls  []gates.Gate
	active int
}

func (r *recordingPorts) Create(_ context.Context, files map[string][]byte) (*language.Workspace, error) {
	w, err := language.OpenWorkspace(r.t.TempDir())
	if err != nil {
		return nil, err
	}
	for name, data := range files {
		if err := w.WriteFile(name, data, 0600); err != nil {
			return nil, err
		}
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

func (l changingLocal) Capture(ctx context.Context) (domain.Snapshot, error) {
	snap, err := l.Local.Capture(ctx)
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
	doc := []byte(strings.Replace(string(example), "services/api", ".", 1))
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
