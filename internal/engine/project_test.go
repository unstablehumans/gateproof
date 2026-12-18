package engine_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/testlang"
	"github.com/unstablehumans/gateproof/internal/source"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

type textAdapter struct{}

func (textAdapter) Name() string                                              { return "text" }
func (textAdapter) Parse(gates.Gate, string, string) ([]gates.Finding, error) { return nil, nil }

const definition = `{name: repo, executable: tool, adapter: text, timeout: 1m, findings: both, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}`
const document = "version: 1\nlocale: ru\ngates: [" + definition + "]\n"

func projectPorts(t *testing.T, doc string) (engine.Ports, *recorder, *fakeWorkspaceManager) {
	t.Helper()
	p, r, _, _, wm := testPorts(t)
	var err error
	p.Languages, err = language.NewRegistry(testlang.Module{})
	if err != nil {
		t.Fatal(err)
	}
	p.Adapters, err = gates.NewRegistry(textAdapter{})
	if err != nil {
		t.Fatal(err)
	}
	p.Catalog, err = catalog.New("1", []catalog.Scenario{testScenario("SECRET-001")})
	if err != nil {
		t.Fatal(err)
	}
	p.Source = fakeSource{files: map[string][]byte{config.DefaultFile: []byte(doc), "project/testlang.project": []byte("demo"), "other/testlang.project": []byte("other")}}
	return p, r, wm
}

func TestProjectBindsGates(t *testing.T) {
	doc := document + "targets:\n  - {id: first, path: project, language: testlang, gates: [" +
		strings.Replace(definition, "repo", "unit", 1) + "]}\n  - {id: second, path: other, language: testlang, gates: [" +
		strings.Replace(definition, "repo", "other", 1) + "]}\n"
	p, _, wm := projectPorts(t, doc)
	p.Detector = fakeDetector{targets: []language.Target{
		{ID: "demo", Language: "testlang", Path: "project", Metadata: map[string]string{"name": "demo"}},
		{ID: "other", Language: "testlang", Path: "other"},
	}}
	got := engine.Run(t.Context(), engine.Assessment{TargetID: "first", Project: &engine.Project{Limits: config.Limits{OutputBytes: 15}}}, p)
	if got.State != domain.StateCompleted ||
		got.Target.ID != "first" ||
		got.Target.Metadata["name"] != "demo" ||
		got.Target.Metadata["testlang"] != "synthetic" ||
		got.Settings.Locale != "ru" ||
		got.Revision != "fixture" {
		t.Fatal(got)
	}
	if len(got.Baseline) != 2 ||
		got.Baseline[0].Gate.Name != "repo" ||
		got.Baseline[0].Gate.Scope != "." ||
		got.Baseline[1].Gate.Name != "unit" ||
		got.Baseline[1].Gate.Scope != "project" ||
		got.Baseline[1].Gate.OutputBytes != 15 {
		t.Fatal(got.Baseline)
	}
	if len(wm.created) != len(wm.released) {
		t.Fatal("workspace leak")
	}
}

func TestPreparationFailure(t *testing.T) {
	for _, name := range []string{
		"unknown",
		"zero",
		"ambiguous",
		"duplicate ID",
		"unsupported",
		"unmatched",
		"empty gates",
		"empty catalog",
		"adapter",
		"missing scope",
		"file scope",
		"toolchain",
		"dependencies",
	} {
		t.Run(name, func(t *testing.T) {
			doc := document
			switch name {
			case "empty gates":
				doc = config.Template()
			case "adapter":
				doc = strings.Replace(doc, "adapter: text", "adapter: bad", 1)
			case "unsupported":
				doc += "targets: [{id: foo, language: bad, path: project}]"
			case "unmatched":
				doc += "targets: [{id: foo, language: testlang, path: other}]"
			case "missing scope":
				doc = strings.Replace(doc, "adapter:", "scope: absent, adapter:", 1)
			case "file scope":
				doc = strings.Replace(doc, "adapter:", "scope: project/testlang.project, adapter:", 1)
			}
			p, r, wm := projectPorts(t, doc)
			req := engine.Assessment{Project: &engine.Project{}}
			switch name {
			case "unknown":
				req.TargetID = "unknown"
			case "zero":
				p.Detector = fakeDetector{}
			case "ambiguous", "duplicate ID":
				id := "second"
				if name == "duplicate ID" {
					id = "demo"
					req.TargetID = id
				}
				p.Detector = fakeDetector{targets: []language.Target{
					{ID: "demo", Language: "testlang", Path: "project"},
					{ID: id, Language: "testlang", Path: "other"},
				}}
			case "empty catalog":
				p.Catalog, _ = catalog.New("0", nil)
			case "toolchain":
				p.Languages, _ = language.NewRegistry(failingModule{})
			case "dependencies":
				p.Languages, _ = language.NewRegistry(unresolvingModule{})
			}
			got := engine.Run(t.Context(), req, p)
			if got.State != domain.StateFailed ||
				got.Err == nil ||
				r.firstIndex("gate:") != -1 ||
				r.firstIndex("mutate:") != -1 ||
				len(wm.created) != len(wm.released) {
				t.Fatal(got, r.events)
			}
		})
	}
}

type failingModule struct{ testlang.Module }

func (failingModule) PrepareToolchain(context.Context, *language.Workspace, language.Target) (language.Toolchain, error) {
	return language.Toolchain{}, errors.New("tools absent")
}

func (failingModule) PrepareDependencies(context.Context, *language.Workspace, language.Target) error {
	return nil
}

// recordingModule notes the preparation operations it serves so tests can
// assert their order relative to the first gate.
type recordingModule struct {
	testlang.Module
	r *recorder
}

func (m recordingModule) PrepareToolchain(ctx context.Context, w *language.Workspace, t language.Target) (language.Toolchain, error) {
	m.r.add("toolchain:")
	return m.Module.PrepareToolchain(ctx, w, t)
}

func (m recordingModule) PrepareDependencies(ctx context.Context, w *language.Workspace, t language.Target) error {
	m.r.add("prepare-dependencies:")
	return m.Module.PrepareDependencies(ctx, w, t)
}

func TestPreparationResolvesDependenciesOnceBeforeGates(t *testing.T) {
	for _, tc := range []struct {
		name  string
		limit int
	}{{"sequential", 0}, {"parallel", 3}} {
		t.Run(tc.name, func(t *testing.T) {
			p, r, _ := projectPorts(t, document)
			var err error
			if p.Languages, err = language.NewRegistry(recordingModule{r: r}); err != nil {
				t.Fatal(err)
			}
			p.Catalog, err = catalog.New("1", []catalog.Scenario{testScenario("S-1"), testScenario("S-2"), testScenario("S-3"), testScenario("S-4"), testScenario("S-5")})
			if err != nil {
				t.Fatal(err)
			}
			p.ScenarioConcurrency = tc.limit
			got := engine.Run(t.Context(), engine.Assessment{Project: &engine.Project{}}, p)
			if got.State != domain.StateCompleted || len(got.Scenarios) != 5 {
				t.Fatalf("state = %v with %d scenarios (err: %v)", got.State, len(got.Scenarios), got.Err)
			}
			preparations := 0
			for _, event := range r.events {
				if strings.HasPrefix(event, "prepare-dependencies:") {
					preparations++
				}
			}
			toolchainAt, prepareAt, gateAt := r.firstIndex("toolchain:"), r.firstIndex("prepare-dependencies:"), r.firstIndex("gate:")
			if preparations != 1 || toolchainAt < 0 || prepareAt < 0 || gateAt < 0 || toolchainAt > prepareAt || prepareAt > gateAt {
				t.Fatalf("dependency preparation ran %d times; events: %v", preparations, r.events)
			}
		})
	}
}

var errDependencies = errors.New("dependencies unavailable")

type unresolvingModule struct{ testlang.Module }

func (unresolvingModule) PrepareDependencies(context.Context, *language.Workspace, language.Target) error {
	return errDependencies
}

func TestPreparationDependencyFailure(t *testing.T) {
	p, r, wm := projectPorts(t, document)
	var err error
	if p.Languages, err = language.NewRegistry(unresolvingModule{}); err != nil {
		t.Fatal(err)
	}
	got := engine.Run(t.Context(), engine.Assessment{Project: &engine.Project{}}, p)
	if got.State != domain.StateFailed || !errors.Is(got.Err, errDependencies) ||
		!strings.Contains(got.Err.Error(), "prepare dependencies") ||
		len(got.Baseline) != 0 || len(got.Scenarios) != 0 ||
		r.firstIndex("gate:") != -1 || r.firstIndex("mutate:") != -1 ||
		len(wm.released) != len(wm.created) {
		t.Fatalf("state = %v err = %v, baseline %d, scenarios %d; events: %v", got.State, got.Err, len(got.Baseline), len(got.Scenarios), r.events)
	}
}

func TestExplicitPrecedenceBeforeCapture(t *testing.T) {
	p, _, _ := projectPorts(t, "bad")
	file := filepath.Join(t.TempDir(), "explicit.yaml")
	if err := os.WriteFile(file, []byte(document), 0600); err != nil {
		t.Fatal(err)
	}
	a := engine.Assessment{Project: &engine.Project{ConfigFile: file}}
	if got := engine.Run(t.Context(), a, p); got.State != domain.StateCompleted {
		t.Fatal(got)
	}
	s := &countingSource{}
	p.Source = s
	if err := os.WriteFile(file, []byte("version: 99"), 0600); err != nil {
		t.Fatal(err)
	}
	if got := engine.Run(t.Context(), a, p); got.State != domain.StateFailed || s.calls != 0 {
		t.Fatal(got, s.calls)
	}
}

type stoppedSource struct{ cause error }

func (s stoppedSource) Capture(context.Context) (domain.Snapshot, error) {
	return domain.Snapshot{}, s.cause
}

type stoppingDetector struct {
	cancel context.CancelCauseFunc
	cause  error
}

func (s stoppingDetector) Detect(context.Context, *language.Workspace) ([]language.Target, error) {
	s.cancel(s.cause)
	return nil, s.cause
}

type stoppingModule struct {
	testlang.Module
	cancel context.CancelCauseFunc
	cause  error
}

func (s stoppingModule) PrepareDependencies(context.Context, *language.Workspace, language.Target) error {
	s.cancel(s.cause)
	return s.cause
}

func TestPreparationInterrupt(t *testing.T) {
	for _, cause := range []error{context.Canceled, context.DeadlineExceeded} {
		for _, stage := range []string{"capture", "detect", "dependencies"} {
			t.Run(stage+cause.Error(), func(t *testing.T) {
				ctx, cancel := context.WithCancelCause(t.Context())
				defer cancel(nil)
				p, r, wm := projectPorts(t, document)
				var err error
				switch stage {
				case "capture":
					p.Source = stoppedSource{cause}
				case "detect":
					p.Detector = stoppingDetector{cancel, cause}
				case "dependencies":
					if p.Languages, err = language.NewRegistry(stoppingModule{cancel: cancel, cause: cause}); err != nil {
						t.Fatal(err)
					}
				}
				got := engine.Run(ctx, engine.Assessment{Project: &engine.Project{}}, p)
				want := domain.StateCancelled
				if cause == context.DeadlineExceeded {
					want = domain.StateTimeout
				}
				if got.State != want ||
					!errors.Is(got.Err, cause) ||
					r.firstIndex("gate:") != -1 ||
					len(wm.released) != len(wm.created) {
					t.Fatal(got, r.events)
				}
			})
		}
	}
}

type linkedWorkspace struct{ *fakeWorkspaceManager }

func (l linkedWorkspace) Allocate(ctx context.Context, snap domain.Snapshot) (*language.Workspace, error) {
	w, err := l.fakeWorkspaceManager.Allocate(ctx, snap)
	if err != nil {
		return nil, err
	}
	if err = os.Symlink("../other", filepath.Join(w.Root(), "project", "link")); err != nil {
		l.t.Fatal(err)
	}
	return w, nil
}

func TestRejectSiblingSymlinkScope(t *testing.T) {
	doc := "version: 1\ntargets: [{id: foo, language: testlang, path: project, gates: [" + strings.Replace(definition, "adapter:", "scope: link, adapter:", 1) + "]}]"
	p, r, wm := projectPorts(t, doc)
	p.Workspaces = linkedWorkspace{wm}
	got := engine.Run(t.Context(), engine.Assessment{Project: &engine.Project{}}, p)
	if got.State != domain.StateFailed || r.firstIndex("gate:") != -1 || len(wm.released) != 1 {
		t.Fatal(got, r.events)
	}
}

type deadlineSource struct{ t *testing.T }

func (s deadlineSource) Capture(ctx context.Context) (domain.Snapshot, error) {
	if _, ok := ctx.Deadline(); !ok {
		s.t.Fatal("trusted or explicit timeout missing during capture")
	}
	return domain.Snapshot{}, context.DeadlineExceeded
}

func TestDeadlineDuringCapture(t *testing.T) {
	for _, name := range []string{"caller ceiling", "explicit config"} {
		t.Run(name, func(t *testing.T) {
			p, _, _ := projectPorts(t, document)
			p.Source = deadlineSource{t}
			project := &engine.Project{}
			if name == "caller ceiling" {
				project.Limits.Timeout = time.Minute
			} else {
				file := filepath.Join(t.TempDir(), "request.yaml")
				if err := os.WriteFile(file, []byte(document), 0600); err != nil {
					t.Fatal(err)
				}
				project.ConfigFile = file
			}
			got := engine.Run(t.Context(), engine.Assessment{Project: project}, p)
			if got.State != domain.StateTimeout {
				t.Fatal(got)
			}
		})
	}
}

func TestRepositoryLimitCeilings(t *testing.T) {
	const oversized = "limits: {timeout: 9000h, output_bytes: 999999999}\n"
	for _, tc := range []struct {
		name          string
		yaml          string
		ceiling, want config.Limits
	}{
		{"no caller limits", oversized, config.Limits{}, config.Limits{Timeout: 15 * time.Minute, OutputBytes: 1 << 20}},
		{"stricter timeout", oversized, config.Limits{Timeout: time.Minute}, config.Limits{Timeout: time.Minute, OutputBytes: 1 << 20}},
		{"raised output only", oversized, config.Limits{OutputBytes: 2 << 20}, config.Limits{Timeout: 15 * time.Minute, OutputBytes: 2 << 20}},
		{"raised timeout", oversized, config.Limits{Timeout: time.Hour, OutputBytes: 1024}, config.Limits{Timeout: time.Hour, OutputBytes: 1024}},
		{"smaller request", "limits: {timeout: 30s, output_bytes: 500}\n", config.Limits{}, config.Limits{Timeout: 30 * time.Second, OutputBytes: 500}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, _, _ := projectPorts(t, document+tc.yaml)
			a := engine.Assessment{Project: &engine.Project{Limits: tc.ceiling}}
			got := engine.Run(t.Context(), a, p)
			if got.State != domain.StateCompleted || got.Settings == nil || len(got.Baseline) != 1 {
				t.Fatalf("preparation failed: %v", got.Err)
			}
			if got.Settings.Limits != tc.want || got.Baseline[0].Gate.OutputBytes != tc.want.OutputBytes {
				t.Errorf("effective limits %+v, gate bytes %d, want %+v", got.Settings.Limits, got.Baseline[0].Gate.OutputBytes, tc.want)
			}
		})
	}
}

func TestExplicitFileUsesCallerCeilings(t *testing.T) {
	file := filepath.Join(t.TempDir(), "request.yaml")
	data := document + "limits: {timeout: 30m, output_bytes: 4194304}\n"
	if err := os.WriteFile(file, []byte(data), 0600); err != nil {
		t.Fatal(err)
	}
	p, _, _ := projectPorts(t, document)
	project := &engine.Project{ConfigFile: file, Limits: config.Limits{OutputBytes: 2 << 20}}
	got := engine.Run(t.Context(), engine.Assessment{Project: project}, p)
	want := config.Limits{Timeout: 30 * time.Minute, OutputBytes: 2 << 20}
	if got.State != domain.StateCompleted || got.Settings == nil || got.Settings.Limits != want {
		t.Fatalf("settings = %+v, error = %v, want limits %+v", got.Settings, got.Err, want)
	}
}

func TestInvalidStaticSettingsBeforeCapture(t *testing.T) {
	for _, doc := range []string{strings.Replace(document, "ru", "zz", 1), strings.Replace(document, "text", "unknown", 1), document + "selection: {exclude: {ids: [SECRET-001]}}\n"} {
		p, _, _ := projectPorts(t, doc)
		src := new(countingSource)
		p.Source = src
		file := filepath.Join(t.TempDir(), "config")
		if err := os.WriteFile(file, []byte(doc), 0600); err != nil {
			t.Fatal(err)
		}
		got := engine.Run(t.Context(), engine.Assessment{Project: &engine.Project{ConfigFile: file}}, p)
		var d *config.Diagnostic
		if !errors.As(got.Err, &d) || src.calls != 0 {
			t.Errorf("validation too late: %v, captures=%d", got.Err, src.calls)
		}
	}
}

type cancellingCheck struct{ cancel context.CancelFunc }

func (c cancellingCheck) Applicable(context.Context, catalog.Scenario, language.Target, *language.Workspace) (language.Applicability, error) {
	c.cancel()
	return language.Applicability{}, context.Canceled
}

func TestApplicabilityInterruptBeforeBaseline(t *testing.T) {
	p, r, _ := projectPorts(t, document)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	p.Applicability = cancellingCheck{cancel}
	got := engine.Run(ctx, engine.Assessment{Project: &engine.Project{}}, p)
	if got.State != domain.StateCancelled || r.firstIndex("gate:") != -1 || len(got.Scenarios) != 0 {
		t.Errorf("gate ran before applicability: %v", r.events)
	}
}

func TestPreserveExplicitSettingsOnCaptureFailure(t *testing.T) {
	p, _, _ := projectPorts(t, "ignored")
	p.Source = stoppedSource{errors.New("source error")}
	file := filepath.Join(t.TempDir(), "config")
	if err := os.WriteFile(file, []byte(document+"report: {format: json}\n"), 0600); err != nil {
		t.Fatal(err)
	}
	got := engine.Run(t.Context(), engine.Assessment{Project: &engine.Project{ConfigFile: file}}, p)
	if got.State != domain.StateFailed || got.Settings == nil || got.Settings.Locale != "ru" || got.Settings.Format != "json" || len(got.Inventory) != 1 || got.Inventory[0].Decision != nil {
		t.Errorf("lost prepared facts after failed capture: %+v", got)
	}
}

type failingSession struct {
	domain.Prepared
	captured, closed bool
}

func (s *failingSession) Open(context.Context) (domain.Session, error) { return s, nil }
func (s *failingSession) Capture(ctx context.Context, scope domain.Scope) (domain.Snapshot, error) {
	s.captured = true
	return s.Prepared.Capture(ctx, scope)
}
func (s *failingSession) Close() error { s.closed = true; return errors.New("release failed") }
func TestInvalidDefaultClosesBeforeCapture(t *testing.T) {
	p, _, _ := projectPorts(t, "bad")
	s := &failingSession{}
	p.Source = s
	result := engine.Run(t.Context(), engine.Assessment{Project: &engine.Project{}}, p)
	if !s.closed || s.captured || result.Err == nil || !strings.Contains(result.Err.Error(), "release failed") {
		t.Fatal(s, result.Err)
	}
}

func (s stoppedSource) Open(ctx context.Context) (domain.Session, error) {
	snap, err := s.Capture(ctx)
	return domain.Prepared{Snapshot: snap}, err
}

func (s deadlineSource) Open(ctx context.Context) (domain.Session, error) {
	snap, err := s.Capture(ctx)
	return domain.Prepared{Snapshot: snap}, err
}

type scopedDetector struct{ testlang.Module }

func (d scopedDetector) Detect(ctx context.Context, w *language.Workspace) ([]language.Target, error) {
	return d.DetectProjects(ctx, w)
}

func TestScopedPreparationStopsBeforeAuthorization(t *testing.T) {
	for _, test := range []struct{ name, roots, extra string }{
		{"no targets", "support", ""},
		{"declared target missing", "project", "targets: [{id: first, language: testlang, path: project}, {id: second, language: testlang, path: other}]\n"},
		{"gate directory missing", "project", ""},
	} {
		t.Run(test.name, func(t *testing.T) {
			doc := document + "source: {include: [" + test.roots + "]}\n" + test.extra
			if test.name == "gate directory missing" {
				doc = strings.Replace(doc, "adapter:", "scope: support, adapter:", 1)
			}
			p, _, _ := projectPorts(t, doc)
			dir := t.TempDir()
			for name, value := range map[string]string{config.DefaultFile: doc, "project/testlang.project": "demo", "other/testlang.project": "other", "support/data": "file"} {
				file := filepath.Join(dir, name)
				if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(file, []byte(value), 0600); err != nil {
					t.Fatal(err)
				}
			}
			p.Source = source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}
			wm, err := workspace.New(t.TempDir(), dir)
			if err != nil {
				t.Fatal(err)
			}
			defer func() {
				if err := wm.Close(); err != nil {
					t.Error(err)
				}
			}()
			p.Workspaces = wm
			p.Detector = scopedDetector{}
			p.Authorize = func([]gates.Gate) error { t.Fatal("unexpected gate authorization"); return nil }
			result := engine.Run(t.Context(), engine.Assessment{Project: &engine.Project{}}, p)
			if result.State != domain.StateFailed || result.Revision == "" || result.Err == nil || len(result.Baseline) != 0 {
				t.Fatal(result)
			}
		})
	}
}

func TestThreeGateGroups(t *testing.T) {
	group := func(name string) string {
		return "[" + strings.Replace(definition, "repo", name+"1", 1) + "," + strings.Replace(definition, "repo", name+"2", 1) + "]"
	}
	doc := "version: 1\ngates: " + group("repo") + "\ntarget_gates: " + group("shared") + "\ntargets: [{id: api, language: testlang, path: project, gates: " + group("named") + "}]"
	p, _, _ := projectPorts(t, doc)
	p.Detector = fakeDetector{targets: []language.Target{{ID: "demo", Language: "testlang", Path: "project", Metadata: map[string]string{"name": "demo"}}}}
	got := engine.Run(t.Context(), engine.Assessment{TargetPath: "project", Project: &engine.Project{}}, p)
	want := []string{"repo1", "repo2", "shared1", "shared2", "named1", "named2"}
	if got.State != domain.StateCompleted || len(got.Baseline) != len(want) || len(got.Scenarios) != 1 || len(got.Scenarios[0].GateRuns) != len(want) {
		t.Fatal(got.State, got.Err, got.Scenarios)
	}
	for i, name := range want {
		b, s := got.Baseline[i].Gate, got.Scenarios[0].GateRuns[i].Gate
		scope := "."
		if i >= 2 {
			scope = "project"
		}
		if b.Name != name || s.Name != name || b.Scope != scope || s.Scope != scope {
			t.Fatal(i, b, s)
		}
	}
}
