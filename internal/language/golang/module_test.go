package golang_test

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/contract"
	"github.com/unstablehumans/gateproof/internal/language/golang"
)

type tools struct {
	issues []language.ValidationIssue
	err    error
}

func (s tools) Version(context.Context, *language.Workspace, language.Target) (string, error) {
	return "go1.26.0", s.err
}

func (s tools) Check(context.Context, *language.Workspace, language.Target) ([]language.ValidationIssue, error) {
	return s.issues, s.err
}

func (s tools) Download(context.Context, *language.Workspace, language.Target) error {
	return s.err
}

// recordingTools counts dependency downloads; everything else behaves like
// the default test tools.
type recordingTools struct {
	tools
	download func() error
}

func (r recordingTools) Download(context.Context, *language.Workspace, language.Target) error {
	return r.download()
}

const manifest = "module example.org/service\n\ngo 1.24\ntoolchain go1.25.0\nrequire example.org/lib v1.0.0\n"

func workspace(t *testing.T, files map[string]string) *language.Workspace {
	t.Helper()
	w, err := language.OpenWorkspace(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for f, s := range files {
		if err := w.WriteFile(f, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return w
}

func TestGoPrepareDependencies(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": manifest})
	if err := (golang.Module{}).PrepareDependencies(t.Context(), w, language.Target{}); !errors.Is(err, golang.ErrUnavailable) {
		t.Fatalf("PrepareDependencies() without tools = %v, want ErrUnavailable", err)
	}
	calls := 0
	m := golang.Module{Tools: recordingTools{download: func() error { calls++; return nil }}}
	if err := m.PrepareDependencies(t.Context(), w, language.Target{Path: "sub"}); err != nil || calls != 1 {
		t.Fatalf("PrepareDependencies() = %v, downloads = %d, want one delegated download", err, calls)
	}
}

func TestGoContract(t *testing.T) {
	contract.Run(t, golang.Module{Tools: tools{}}, fstest.MapFS{"go.mod": {Data: []byte(manifest)}})
}

// TestDetectSkipsHiddenDirectories pins the go-tool convention: hidden
// directories are not project source, so example manifests inside tooling
// caches (like `.agents/`) never become candidate targets.
func TestDetectSkipsHiddenDirectories(t *testing.T) {
	dir := t.TempDir()
	for _, name := range []string{
		"go.mod",
		"main.go",
		".agents/skills/golang-cli/assets/examples/go.mod",
		".agents/skills/golang-cli/assets/examples/main.go",
	} {
		full := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(full), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte("module example.org/x\n\ngo 1.24\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	workspace, err := language.OpenWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}

	targets, err := golang.Module{}.DetectProjects(t.Context(), workspace)
	if err != nil {
		t.Fatal(err)
	}
	if len(targets) != 1 || targets[0].Path != "" || targets[0].ID != "go:." {
		t.Fatalf("targets = %+v, want only the root module", targets)
	}
}

func TestDetectProjects(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": manifest, "service/go.mod": manifest, "vendor/lib/go.mod": "bad", ".git/go.mod": "bad"})
	if err := os.Symlink(t.TempDir(), filepath.Join(w.Root(), "link")); err != nil {
		t.Fatal(err)
	}
	m := golang.Module{}
	got, err := m.DetectProjects(t.Context(), w)
	if err != nil ||
		len(got) != 2 ||
		got[0].ID != "go:." ||
		got[0].Path != "" ||
		got[1].ID != "go:service" ||
		got[1].Path != "service" {
		t.Fatal(got, err)
	}
	if got[0].Metadata["module"] != "example.org/service" ||
		got[0].Metadata["go"] != "1.24" ||
		got[0].Metadata["toolchain"] != "go1.25.0" {
		t.Fatal(got[0])
	}
	if empty, err := m.DetectProjects(t.Context(), workspace(t, nil)); err != nil || len(empty) != 0 {
		t.Fatal(empty, err)
	}
	for _, data := range []string{"go 1.24\n", "something gp-synthetic"} {
		_, err = m.DetectProjects(t.Context(), workspace(t, map[string]string{"nested/go.mod": data}))
		if err == nil || !strings.Contains(err.Error(), "nested/go.mod") || strings.Contains(err.Error(), "gp-synthetic") {
			t.Fatal(err)
		}
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err = m.DetectProjects(ctx, w); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestGoFacts(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": manifest})
	m := golang.Module{}
	targets, err := m.DetectProjects(t.Context(), w)
	if err != nil || len(targets) != 1 {
		t.Fatal(err)
	}
	target := targets[0]
	if _, err = m.PrepareToolchain(t.Context(), w, target); !errors.Is(err, golang.ErrUnavailable) {
		t.Fatal(err)
	}
	m.Tools = tools{}
	tc, err := m.PrepareToolchain(t.Context(), w, target)
	if err != nil || tc.Metadata["version"] != "go1.26.0" {
		t.Fatal(tc, err)
	}
	condition := func(f language.Facts) (bool, string) {
		if f.Metadata["version"] != "go1.26.0" ||
			f.Metadata["dependency:example.org/lib"] != "v1.0.0" ||
			f.Metadata["toolchain"] != "go1.25.0" {
			t.Fatal(f.Metadata)
		}
		if _, err := fs.ReadFile(f.Files, "go.mod"); err != nil {
			t.Fatal(err)
		}
		return false, "dependency-missing"
	}
	result, err := m.EvaluateApplicability(t.Context(), w, target, condition)
	if err != nil || result.Applicable || result.Reason != "dependency-missing" {
		t.Fatal(result, err)
	}
	m.Tools = tools{err: context.Canceled}
	if _, err := m.PrepareToolchain(t.Context(), w, target); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestGoMutation(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": manifest, "file.go": "package test", "injected/added.go": "package test"})
	m := golang.Module{Tools: tools{issues: []language.ValidationIssue{{File: "injected/added.go"}, {File: "file.go", InMutationFiles: true}, {Message: "unknown"}}}}
	mut := language.Mutation{Files: []string{"injected/added.go"}, DefectCheck: func(fs.FS) error { return nil }}
	target := language.Target{Language: "go"}
	r, err := m.ValidateMutation(t.Context(), w, target, mut)
	if err != nil || !r.DefectPresent || len(r.UnrelatedIssues()) != 2 || !r.Issues[0].InMutationFiles {
		t.Fatal(r, err)
	}
	m.Tools = tools{issues: []language.ValidationIssue{{File: "../bad"}}}
	if _, err = m.ValidateMutation(t.Context(), w, target, mut); !errors.Is(err, language.ErrEscapesWorkspace) {
		t.Fatal(err)
	}
	m.Tools = tools{err: context.Canceled}
	if _, err = m.ValidateMutation(t.Context(), w, target, mut); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

func TestGoScenarioValidation(t *testing.T) {
	const base = "svc/internal/sample/"
	const source = base + "sample.go"
	for _, tt := range []struct {
		name, extra string
		diagnostics []language.ValidationIssue
		invalid     bool
	}{
		{"isolated auxiliary test", "", nil, false},
		{"added file diagnostic", "", []language.ValidationIssue{{File: source}}, true},
		{"sibling source", base + "other.go", nil, true},
		{"sibling test", base + "other_test.go", nil, true},
		{"nested module", "svc/internal/go.mod", nil, true},
		{"module at injection", base + "go.mod", nil, true},
		{"unrelated root", "go.mod", nil, false},
		{"unrelated sibling", "svc/internal/other/go.mod", nil, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			files := map[string]string{"svc/go.mod": manifest, source: "package sample", base + "sample_test.go": "package sample"}
			if tt.extra != "" {
				files[tt.extra] = "package sample"
			}
			m := golang.Module{Tools: tools{issues: tt.diagnostics}}
			r, err := m.ValidateMutation(t.Context(), workspace(t, files), language.Target{Path: "svc"}, language.Mutation{
				Files: []string{source, base + "sample_test.go"}, DefectCheck: func(fs.FS) error { return nil },
			})
			if err != nil || !r.DefectPresent || (evaluator.ValidationVerdict(r) == evaluator.VerdictInvalid) != tt.invalid {
				t.Fatalf("validation = %+v, %v, want invalid=%t", r, err, tt.invalid)
			}
			if tt.diagnostics != nil && (len(r.Issues) != 1 || !r.Issues[0].InMutationFiles) {
				t.Fatalf("lost diagnostic membership: %+v", r)
			}
		})
	}
}

func TestGoRejectsMissingMutationBeforeCompilation(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": manifest})
	m := golang.Module{Tools: tools{err: errors.New("must not compile unverified bytes")}}
	result, err := m.ValidateMutation(t.Context(), w, language.Target{}, language.Mutation{
		Files: []string{"missing/file.go"}, DefectCheck: func(fs.FS) error { return fs.ErrNotExist },
	})
	if err != nil || result.DefectPresent || evaluator.ValidationVerdict(result) != evaluator.VerdictInvalid {
		t.Fatal(result, err)
	}
}

func TestGoRejectsIgnoredPackages(t *testing.T) {
	for _, tt := range []struct {
		root, pattern string
		invalid       bool
	}{
		{"", "./internal/gateproof", true},
		{"svc", "gateproof", true},
		{"svc", "./internal/gateproof/probe", true},
		{"svc", "./", true},
		{"svc", `"./internal//gateproof"`, false},
		{"svc", "./gateproof", false},
		{"svc", "./internal/gate", false},
		{"svc", "internal/other", false},
	} {
		t.Run(tt.root+"-"+tt.pattern, func(t *testing.T) {
			file := filepath.Join(tt.root, "internal/gateproof/probe/source.go")
			w := workspace(t, map[string]string{
				filepath.Join(tt.root, "go.mod"): manifest + "\nignore " + tt.pattern + "\n",
				file:                             "package probe",
			})
			m := golang.Module{Tools: tools{}}
			result, err := m.ValidateMutation(t.Context(), w, language.Target{Path: tt.root}, language.Mutation{
				Files: []string{file}, DefectCheck: func(fs.FS) error { return nil },
			})
			if err != nil || !result.DefectPresent || result.Invalid != tt.invalid {
				t.Fatalf("validation = %+v, %v, want invalid=%t", result, err, tt.invalid)
			}
		})
	}
}

func TestServicePlacement(t *testing.T) {
	const file = "tools/cmd/api/probe/x.go"
	target := language.Target{Path: "tools/cmd/api", Metadata: map[string]string{"project_root": "tools"}}
	for _, tc := range []struct{ name, extra, pattern, want string }{
		{"owner ignore", "", "./cmd/api/probe", "tools/go.mod"},
		{"different package", "", "./probe", ""},
		{"boundary", "tools/cmd/go.mod", "", "tools/cmd/go.mod"},
		{"conflict", "tools/cmd/api/probe/existing.go", "", "tools/cmd/api/probe/existing.go"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			files := map[string]string{"tools/go.mod": manifest, file: "package probe"}
			if tc.extra != "" {
				files[tc.extra] = "package probe"
			}
			if tc.pattern != "" {
				files["tools/go.mod"] += "ignore " + tc.pattern + "\n"
			}
			m := golang.Module{Tools: tools{}}
			result, err := m.ValidateMutation(t.Context(), workspace(t, files), target, language.Mutation{Files: []string{file}, DefectCheck: func(fs.FS) error { return nil }})
			if err != nil || result.Invalid != (tc.want != "") || tc.want != "" && (len(result.Issues) != 1 || result.Issues[0].File != tc.want) {
				t.Fatalf("placement = %+v, %v", result, err)
			}
		})
	}
}
