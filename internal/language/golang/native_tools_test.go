package golang_test

import (
	"context"
	"errors"

	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
	copies "github.com/unstablehumans/gateproof/internal/workspace"
)

type executorFunc func(context.Context, execution.Request) execution.Outcome

func (f executorFunc) Run(ctx context.Context, req execution.Request) execution.Outcome {
	return f(ctx, req)
}

func TestNativeToolsVersion(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/p\n\ngo 1.24\ntoolchain go1.25.0\n"})
	target := language.Target{Path: "", Metadata: map[string]string{"go": "1.24", "toolchain": "go1.25.0"}}
	tests := []struct {
		name string
		out  execution.Outcome
		want string
		bad  bool
	}{
		{name: "compatible", out: execution.Outcome{Stdout: "go version go1.26.2 darwin/arm64\n"}, want: "go1.26.2"},
		{name: "too old", out: execution.Outcome{Stdout: "go version go1.23.9 linux/amd64\n"}, bad: true},
		{name: "malformed", out: execution.Outcome{Stdout: "tool says hello"}, bad: true},
		{name: "missing", out: execution.Outcome{Err: execution.ErrStart}, bad: true},
		{name: "timeout", out: execution.Outcome{Err: execution.ErrTimeout}, bad: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := 0
			p := golang.NativeTools{Executor: executorFunc(func(_ context.Context, req execution.Request) execution.Outcome {
				called++
				if req.Program != "go" || strings.Join(req.Arguments, " ") != "version" || req.Scope != "." || !req.Internal {
					t.Fatalf("unexpected invocation: %+v", req)
				}
				if req.Env["GOTOOLCHAIN"] != "local" || req.Env["GOENV"] != "off" || req.Env["GOWORK"] != "off" || req.Env["GOPROXY"] != "off" || req.Env["GOSUMDB"] != "off" {
					t.Fatalf("unsafe Go environment: %#v", req.Env)
				}
				return tt.out
			})}
			got, err := p.Version(t.Context(), w, target)
			if (err != nil) != tt.bad || got != tt.want || called != 1 {
				t.Fatalf("Version() = %q, %v; calls=%d", got, err, called)
			}
		})
	}
}

func TestNativeToolsVersionPreservesExecutionErrors(t *testing.T) {
	w := workspace(t, map[string]string{"go.mod": "module example.org/p\n\ngo 1.24\n"})
	want := errors.Join(execution.ErrTimeout, errors.New("fixture"))
	p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
		return execution.Outcome{Err: want}
	})}
	_, err := p.Version(t.Context(), w, language.Target{Metadata: map[string]string{"go": "1.24"}})
	if !errors.Is(err, execution.ErrTimeout) {
		t.Fatal(err)
	}
}

func TestNativeToolsCompilesTestsWithoutRunningOrWritingArtifacts(t *testing.T) {
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "test-ran")
	w := workspace(t, map[string]string{
		"go.mod":      "module example.org/fixture\n\ngo 1.24\n",
		"lib.go":      "package fixture\nfunc Value() int { return 1 }\n",
		"lib_test.go": "package fixture\nimport (\"os\"; \"testing\")\nfunc TestBody(t *testing.T) { if err := os.WriteFile(" + strconv.Quote(marker) + ", []byte(\"ran\"), 0600); err != nil { t.Fatal(err) } }\n",
	})
	before := workspaceFiles(t, w.Root())
	p := golang.NativeTools{Executor: localGoExecutor(t, root)}
	if issues, err := p.Check(t.Context(), w, language.Target{}); err != nil || len(issues) != 0 {
		t.Fatalf("Check() = %#v, %v", issues, err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("test body ran, marker stat error = %v", err)
	}
	after := workspaceFiles(t, w.Root())
	if strings.Join(before, "\n") != strings.Join(after, "\n") {
		t.Fatalf("workspace artifacts changed: before %v after %v", before, after)
	}
}

func localGoExecutor(t *testing.T, privateRoot string) execution.Executor {
	t.Helper()
	manager, err := copies.New(privateRoot, "")
	if err != nil {
		t.Fatal(err)
	}
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	policy := native.Policy{Trusted: true, Warn: func(string) error { return nil }}
	for _, vendor := range []bool{false, true} {
		policy.Commands = append(policy.Commands, native.Command{Program: "go", Path: goPath, Arguments: golang.CheckArgs(vendor), Internal: true})
	}
	t.Cleanup(func() {
		entries, err := os.ReadDir(privateRoot)
		if err != nil || len(entries) != 0 {
			t.Errorf("temporary files remain: %v %v", entries, err)
		}
	})
	return &native.Executor{Policy: policy, Translator: tr, Scratch: privateRoot, Workspaces: manager, Timeout: 2 * time.Minute, OutputBytes: 1 << 20}
}

func workspaceFiles(t *testing.T, root string) []string {
	t.Helper()
	var files []string
	err := filepath.WalkDir(root, func(name string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !d.IsDir() {
			rel, err := filepath.Rel(root, name)
			if err != nil {
				return err
			}
			files = append(files, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(files)
	return files
}

func TestNativeToolsUsesVendorTree(t *testing.T) {
	root := t.TempDir()
	w := workspace(t, map[string]string{
		"go.mod":                            "module example.org/vendorfixture\n\ngo 1.24\n\nrequire example.org/local v1.0.0\n",
		"lib.go":                            "package fixture\nimport \"example.org/local\"\nvar _ = local.Value\n",
		"vendor/modules.txt":                "# example.org/local v1.0.0\n## explicit; go 1.24\nexample.org/local\n",
		"vendor/example.org/local/local.go": "package local\nfunc Value() int { return 1 }\n",
	})
	p := golang.NativeTools{Executor: localGoExecutor(t, root)}
	if issues, err := p.Check(t.Context(), w, language.Target{}); err != nil || len(issues) != 0 {
		t.Fatalf("vendored Check() = %#v, %v", issues, err)
	}
}

func TestNativeToolsRejectsEscapingLocalReplacementBeforeExecution(t *testing.T) {
	w := workspace(t, map[string]string{
		"nested/go.mod": "module example.org/nested\n\ngo 1.24\n\nreplace example.org/local => ../../outside\n",
	})
	called := false
	p := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
		called = true
		return execution.Outcome{}
	})}
	_, err := p.Check(t.Context(), w, language.Target{Path: "nested"})
	if !errors.Is(err, language.ErrEscapesWorkspace) || called {
		t.Fatalf("Check() error = %v, executor called = %v", err, called)
	}
}

func TestNativeToolsMissingDependencyFailsOffline(t *testing.T) {
	root := t.TempDir()
	w := workspace(t, map[string]string{
		"go.mod": "module example.org/offline\n\ngo 1.24\n\nrequire example.org/unavailable v1.0.0\n",
		"lib.go": "package offline\nimport _ \"example.org/unavailable\"\n",
	})
	p := golang.NativeTools{Executor: localGoExecutor(t, root)}
	_, err := p.Check(t.Context(), w, language.Target{})
	if err == nil || !strings.Contains(err.Error(), "unclassified diagnostics") && !strings.Contains(err.Error(), "reliable diagnostics") {
		t.Fatalf("Check() error = %v", err)
	}
	if strings.Contains(err.Error(), "example.org/unavailable") {
		t.Fatalf("error leaked raw dependency output: %v", err)
	}
}

func TestNativeToolsCompilesEveryPackageTestSource(t *testing.T) {
	root := t.TempDir()
	w := workspace(t, map[string]string{
		"go.mod":                "module example.org/allpackages\n\ngo 1.24\n",
		"lib.go":                "package allpackages\n",
		"nested/nested.go":      "package nested\n",
		"nested/nested_test.go": "package nested\nimport \"testing\"\nfunc TestBroken(t *testing.T) { missingName() }\n",
	})
	p := golang.NativeTools{Executor: localGoExecutor(t, root)}
	issues, err := p.Check(t.Context(), w, language.Target{})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].File != "nested/nested_test.go" {
		t.Fatalf("nested test diagnostics = %#v", issues)
	}
}

func TestGoDependencyInputsFailClosed(t *testing.T) {
	for _, fixture := range []struct {
		name, manifest string
		badVendor      bool
	}{
		{"absolute", "replace example.org/local => /outside", false},
		{"empty replacement", "replace example.org/local => ./missing", false},
		{"file as vendor", "", true},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			files := map[string]string{"go.mod": "module example.org/mod\n\ngo 1.24\n" + fixture.manifest + "\n"}
			if fixture.badVendor {
				files["vendor"] = "file"
			}
			w := workspace(t, files)
			tool := golang.NativeTools{Executor: executorFunc(func(context.Context, execution.Request) execution.Outcome {
				t.Fatal("started compiler with unsafe inputs")
				return execution.Outcome{}
			})}
			if _, err := tool.Check(t.Context(), w, language.Target{}); err == nil {
				t.Fatal("accepted invalid inputs")
			}
		})
	}
}
