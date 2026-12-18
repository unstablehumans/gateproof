package engine_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
	"github.com/unstablehumans/gateproof/internal/language/testlang"
)

func TestDirectoryBinding(t *testing.T) {
	root := t.TempDir()
	for name, body := range map[string]string{
		"go.mod":                  "module root",
		"services/api/sub/x.go":   "",
		"tools/tool2/go.mod":      "module nested\nrequire example.org/lib v1.0.0\n",
		"tools/tool2/cmd/main.go": "",
		"tools/tool20/x":          "",
		"vendor/p/x":              "",
		".hidden/x":               "",
		"bad/go.mod/file":         "",
	} {
		file := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(file), 0700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(file, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("services", filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	w, err := language.OpenWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}
	m := golang.Module{}
	r, err := language.NewRegistry(m, testlang.Module{})
	if err != nil {
		t.Fatal(err)
	}
	det, err := m.DetectProjects(t.Context(), w)
	if err != nil || len(det) != 2 {
		t.Fatal(det, err)
	}
	for _, tc := range []struct {
		dir              string
		include, exclude []string
		owner            string
	}{
		{"services/api", nil, nil, "."}, {"services", []string{"go.mod", "services"}, nil, "."},
		{"services/api", []string{"go.mod", "services/api"}, nil, ""},
		{"tools/tool2/cmd", nil, []string{"tools/tool2/cmd/go.mod"}, ""},
		{"tools/tool2", nil, []string{"tools/go.mod"}, "tools/tool2"},
		{"tools/tool2/cmd", []string{"tools/tool2"}, nil, "tools/tool2"},
		{"tools/tool20", nil, nil, "."},
	} {
		c := &config.Config{Source: domain.Scope{Include: tc.include, Exclude: tc.exclude}, Targets: []config.Target{{ID: "api", Language: "go", Path: tc.dir}}}
		got, err := engine.Eligible(t.Context(), w, r, c, det)
		if tc.owner == "" {
			var d *config.Diagnostic
			if !errors.As(err, &d) || d.Field != "source" {
				t.Error(tc, err)
			}
			continue
		}
		if err != nil || got[0].ProjectRoot() != tc.owner || got[0].Path != tc.dir || got[0].ID != "api" {
			t.Fatal(tc, got, err)
		}
		if (tc.owner == "tools/tool2") != (got[0].Metadata["dependency:example.org/lib"] == "v1.0.0") {
			t.Fatal(got)
		}
		got[0].Metadata["module"] = "changed"
		if det[0].Metadata["module"] != "root" || det[1].Metadata["module"] != "nested" {
			t.Fatal("shared facts")
		}
	}
	c := &config.Config{Targets: []config.Target{{ID: "root", Language: "go", Path: "."}}}
	if _, err := engine.Eligible(t.Context(), w, r, c, append(det, det[0])); err == nil {
		t.Error("duplicate")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := engine.Eligible(ctx, w, r, c, det); !errors.Is(err, context.Canceled) {
		t.Error(err)
	}
	det = append(det, language.Target{Language: "testlang", Path: "services"})
	for _, dir := range []string{"vendor/p", ".hidden", "bad", "link/api", "missing", "go.mod", "../services", "services/api"} {
		lang := domain.LanguageID("go")
		if dir == "services/api" {
			lang = "testlang"
		}
		c.Targets = append(c.Targets[:1], config.Target{ID: "other", Language: lang, Path: dir})
		if _, err := engine.Eligible(t.Context(), w, r, c, det); err == nil {
			t.Error(dir)
		}
	}
}

func TestCaseAliasCannotBypassScope(t *testing.T) {
	w, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = w.WriteFile("tools/tool2/cmd/main.go", nil, 0600); err != nil {
		t.Fatal(err)
	}
	r, err := language.NewRegistry(golang.Module{})
	if err != nil {
		t.Fatal(err)
	}
	c := &config.Config{Source: domain.Scope{Exclude: []string{"tools/tool2/go.mod"}}, Targets: []config.Target{{ID: "tool", Language: "go", Path: "tools/Tool2/cmd"}}}
	if _, err = engine.Eligible(t.Context(), w, r, c, []language.Target{{Language: "go"}}); err == nil {
		t.Fatal("case alias bypassed source scope")
	}
}

func TestServiceGateScopes(t *testing.T) {
	w, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"cmd/input", "service1/cmd/input"} {
		if err := w.WriteFile(name, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	r, err := language.NewRegistry(golang.Module{})
	if err != nil {
		t.Fatal(err)
	}
	adapters, err := gates.NewRegistry(textAdapter{})
	if err != nil {
		t.Fatal(err)
	}
	gate := gates.Gate{Adapter: "text", Scope: "cmd", Arguments: []string{"vet", "./..."}}
	c := &config.Config{Gates: []gates.Gate{gate}, Targets: []config.Target{{ID: "api", Language: "go", Path: "service1", Gates: []gates.Gate{gate}}}}
	c.Gates[0].Name = "repo"
	c.Targets[0].Gates[0].Name = "service"
	if _, err := engine.Eligible(t.Context(), w, r, c, nil); err == nil {
		t.Fatal("missing owner")
	}
	resolved, err := engine.ResolveTarget(t.Context(), w, r, c, []language.Target{{Language: "go"}}, "api", "")
	if err != nil {
		t.Fatal(err)
	}
	bound, err := resolved.BindGates(c, w, adapters)
	if err != nil || len(bound) != 2 || bound[0].Scope != "cmd" || bound[1].Scope != "service1/cmd" || c.Targets[0].Gates[0].Scope != "cmd" {
		t.Fatal(bound, err)
	}
}

func TestPathSelection(t *testing.T) {
	root := t.TempDir()
	w, err := language.OpenWorkspace(root)
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range []string{"api/sub/x", "tool/cmd/x", "vendor/x", ".hidden/x", "bad/go.mod/file"} {
		if err := w.WriteFile(file, nil, 0600); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink("api", filepath.Join(root, "link")); err != nil {
		t.Fatal(err)
	}
	reg, err := language.NewRegistry(golang.Module{}, testlang.Module{})
	if err != nil {
		t.Fatal(err)
	}
	det := []language.Target{{ID: "go:.", Language: "go"}, {ID: "go:tool", Language: "go", Path: "tool"}}
	g := gates.Gate{Adapter: "text", Scope: ".", Name: "vet"}
	adapters, err := gates.NewRegistry(textAdapter{})
	if err != nil {
		t.Fatal(err)
	}
	c := &config.Config{Targets: []config.Target{{ID: "api", Language: "go", Path: "api", Gates: []gates.Gate{g}}}}
	resolve := func(dir string) (engine.Resolution, error) {
		return engine.ResolveTarget(t.Context(), w, reg, c, det, "", dir)
	}
	check := func(dir, id, manifest string) engine.Resolution {
		t.Helper()
		r, err := resolve(dir)
		if err != nil || r.Target.ID != id || r.Manifest != manifest {
			t.Fatalf("%s: %+v %v", dir, r, err)
		}
		return r
	}
	reject := func(dirs ...string) {
		t.Helper()
		for _, dir := range dirs {
			if r, err := resolve(dir); err == nil {
				t.Errorf("%s unexpectedly resolved %+v", dir, r)
			}
		}
	}
	named := check("api", "api", "go.mod")
	if !named.Declared {
		t.Fatal("missing declaration")
	}
	reject("api/sub", "tool", ".")
	c.AllowCustomTargets = new(true)
	check("api", "api", "go.mod")
	check("tool", "custom:go:tool", "tool/go.mod")
	check(".", "custom:go:.", "go.mod")
	check("tool/cmd", "custom:go:tool/cmd", "tool/go.mod")
	sub := check("api/sub", "custom:go:api/sub", "go.mod")
	if sub.Declared || len(sub.Eligible) != 1 {
		t.Fatal(sub)
	}
	if _, err := sub.BindGates(c, w, adapters); err == nil {
		t.Fatal("inherited named gates")
	}
	c.TargetGates = []gates.Gate{{Adapter: "text", Name: "common", Scope: "."}}
	c.Gates = []gates.Gate{{Adapter: "text", Name: "repo", Scope: "."}}
	bound, err := named.BindGates(c, w, adapters)
	if err != nil || len(bound) != 3 || bound[0].Scope != "." || bound[1].Name != "common" || bound[1].Scope != "api" || bound[2].Name != "vet" {
		t.Fatal(bound, err)
	}
	bound, err = sub.BindGates(c, w, adapters)
	if err != nil || len(bound) != 2 || bound[1].Scope != "api/sub" {
		t.Fatal(bound, err)
	}
	reject("link", "API", "vendor", ".hidden", "bad", "api/sub/x", "missing", "..", "/api", "./api", "api/", "api//sub", "C:/api")
	c.Targets[0].ID = sub.Target.ID
	reject("api/sub")
	c.Targets[0].ID = "api"
	c.Targets = append(c.Targets, config.Target{Language: "go", ID: "broken", Path: "missing"})
	reject("api", "api/sub")
	c.Targets = c.Targets[:1]
	det = append(det, language.Target{Language: "testlang", ID: "other", Path: "api/sub"})
	reject("api/sub")
	c.Source.Exclude = []string{"api/sub/go.mod"}
	var d *config.Diagnostic
	if _, err := resolve("api/sub"); !errors.As(err, &d) || d.Field != "source" {
		t.Fatal(err)
	}
	c.Source = domain.Scope{}
	c.Targets = nil
	c.AllowCustomTargets = new(false)
	check(".", "go:.", "go.mod")
	check("api/sub", "other", "")
	det = append(det, language.Target{Language: "go", ID: "third", Path: "api/sub"})
	reject("api/sub")
}

func TestRootPathIdentity(t *testing.T) {
	w, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	reg, err := language.NewRegistry(golang.Module{})
	if err != nil {
		t.Fatal(err)
	}
	adapters, err := gates.NewRegistry(textAdapter{})
	if err != nil {
		t.Fatal(err)
	}
	c := &config.Config{Targets: []config.Target{{ID: "named", Language: "go", Path: ".", Gates: []gates.Gate{{Name: "unit", Adapter: "text", Scope: "."}}}}}
	det := []language.Target{{ID: "go:.", Language: "go"}}
	for _, choice := range [][2]string{{"named", ""}, {"", "."}, {"", ""}} {
		r, err := engine.ResolveTarget(t.Context(), w, reg, c, det, choice[0], choice[1])
		if err != nil || r.Target.ID != "named" || r.Target.Path != "" || r.Manifest != "go.mod" {
			t.Errorf("%v: %+v %v", choice, r, err)
		}
		bound, err := r.BindGates(c, w, adapters)
		if err != nil || len(bound) != 1 || bound[0].Name != "unit" || bound[0].Scope != "." {
			t.Fatal(bound, err)
		}
	}
	_, err = engine.ResolveTarget(t.Context(), w, reg, c, det, "", "unknown")
	var denied *engine.PathError
	if !errors.As(err, &denied) || denied.Reason != "FORBIDDEN" {
		t.Errorf("restricted path probed: %v", err)
	}
}

type failingOwner struct {
	testlang.Module
	fail func() error
}

func (m failingOwner) ResolveDirectory(context.Context, *language.Workspace, string, map[string]language.Target, func(string) bool) (string, error) {
	return "", m.fail()
}

func TestOwnerErrorsPreventFallback(t *testing.T) {
	w, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = w.WriteFile("api/input", nil, 0600); err != nil {
		t.Fatal(err)
	}
	det := []language.Target{{Language: "go", ID: "go:."}, {Language: "testlang", ID: "other", Path: "other"}}
	for _, cause := range []error{os.ErrPermission, context.Canceled, language.ErrNoOwner} {
		ctx, cancel := context.WithCancel(t.Context())
		other := failingOwner{fail: func() error {
			if errors.Is(cause, context.Canceled) {
				cancel()
			}
			return cause
		}}
		reg, err := language.NewRegistry(golang.Module{}, other)
		if err != nil {
			cancel()
			t.Fatal(err)
		}
		got, err := engine.ResolveTarget(ctx, w, reg, &config.Config{}, det, "", "api")
		cancel()
		switch cause {
		case language.ErrNoOwner:
			if err != nil || got.Target.Language != "go" {
				t.Fatal(got, err)
			}
		case context.Canceled:
			if !errors.Is(err, cause) {
				t.Fatal(err)
			}
		default:
			if err == nil {
				t.Fatal("ignored I/O failure")
			}
		}
	}
}
