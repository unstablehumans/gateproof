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
	targets, err := engine.Eligible(t.Context(), w, r, c, []language.Target{{Language: "go"}})
	if err != nil {
		t.Fatal(err)
	}
	bound, err := engine.BindGates(c, targets[0], w, adapters)
	if err != nil || len(bound) != 2 || bound[0].Scope != "cmd" || bound[1].Scope != "service1/cmd" || c.Targets[0].Gates[0].Scope != "cmd" {
		t.Fatal(bound, err)
	}
}
