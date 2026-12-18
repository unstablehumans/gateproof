//go:build integration

package golang_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
)

// The two tests below run the real local Go toolchain with a cold build
// cache per invocation; they are integration-grade by cost, not by setup.

func TestHostGoCaches(t *testing.T) {
	t.Run("environment passthrough", func(t *testing.T) {
		t.Setenv("GOMODCACHE", "/custom/mod")
		t.Setenv("GOCACHE", "/custom/build")
		mod, build, err := golang.HostGoCaches()
		if err != nil || mod != "/custom/mod" || build != "/custom/build" {
			t.Fatalf("HostGoCaches() = %q, %q, %v", mod, build, err)
		}
	})
	t.Run("standard defaults", func(t *testing.T) {
		t.Setenv("GOMODCACHE", "")
		t.Setenv("GOCACHE", "")
		t.Setenv("GOPATH", "")
		t.Setenv("HOME", "/custom/home")
		if runtime.GOOS == "linux" {
			t.Setenv("XDG_CACHE_HOME", "/custom/xdg")
		}
		mod, build, err := golang.HostGoCaches()
		if err != nil {
			t.Fatal(err)
		}
		if wantMod := "/custom/home/go/pkg/mod"; mod != wantMod {
			t.Errorf("module cache = %q, want %q", mod, wantMod)
		}
		wantBuild := "/custom/xdg/go-build"
		if runtime.GOOS != "linux" {
			wantBuild = "/custom/home/Library/Caches/go-build"
		}
		if build != wantBuild {
			t.Errorf("build cache = %q, want %q", build, wantBuild)
		}
	})
	t.Run("GOPATH derives the module cache", func(t *testing.T) {
		t.Setenv("GOMODCACHE", "")
		t.Setenv("GOPATH", "/custom/gopath:/other")
		mod, _, err := golang.HostGoCaches()
		if err != nil || mod != "/custom/gopath/pkg/mod" {
			t.Fatalf("HostGoCaches() module cache = %q, %v", mod, err)
		}
	})
}

func TestNativeToolsCompilesTestsWithoutRunningOrWritingArtifacts(t *testing.T) {
	root := t.TempDir()
	marker := filepath.Join(t.TempDir(), "test-ran")
	w, nativeExec := localGoExecutor(t, root, map[string]string{
		"go.mod":      "module example.org/fixture\n\ngo 1.24\n",
		"lib.go":      "package fixture\nfunc Value() int { return 1 }\n",
		"lib_test.go": "package fixture\nimport (\"os\"; \"testing\")\nfunc TestBody(t *testing.T) { if err := os.WriteFile(" + strconv.Quote(marker) + ", []byte(\"ran\"), 0600); err != nil { t.Fatal(err) } }\n",
	})
	before := workspaceFiles(t, w.Root())
	p := golang.NativeTools{Executor: nativeExec}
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

// countingExecutor forwards to a real executor and counts invocations.
type countingExecutor struct {
	execution.Executor
	calls int
}

func (c *countingExecutor) Run(ctx context.Context, r execution.Request) execution.Outcome {
	c.calls++
	return c.Executor.Run(ctx, r)
}

// offlineTools runs the real local Go toolchain with private caches and no
// network access.
func offlineTools(t *testing.T, executor execution.Executor) golang.NativeTools {
	t.Helper()
	return golang.NativeTools{Executor: executor, Proxy: "off", ModCache: t.TempDir(), BuildCache: t.TempDir()}
}

func TestNativeToolsDownloadResolvesWithoutExternalDependencies(t *testing.T) {
	w, nativeExec := localGoExecutor(t, t.TempDir(), map[string]string{"go.mod": "module example.org/fixture\n\ngo 1.24\n"})
	executor := &countingExecutor{Executor: nativeExec}
	if err := offlineTools(t, executor).Download(t.Context(), w, language.Target{}); err != nil || executor.calls != 1 {
		t.Fatalf("Download() = %v with %d go invocations, want one successful download", err, executor.calls)
	}
	if after := workspaceFiles(t, w.Root()); !slices.Equal(after, []string{"go.mod"}) {
		t.Fatalf("workspace changed: %v", after)
	}
}

func TestNativeToolsDownloadFailsOfflineWithoutRawOutput(t *testing.T) {
	w, nativeExec := localGoExecutor(t, t.TempDir(), map[string]string{"go.mod": "module example.org/fixture\n\ngo 1.24\n\nrequire example.org/missing v1.0.0\n"})
	err := offlineTools(t, nativeExec).Download(t.Context(), w, language.Target{})
	if err == nil || !strings.Contains(err.Error(), "dependency preparation failed") ||
		strings.Contains(err.Error(), "example.org/missing") || strings.Contains(err.Error(), "GOPROXY") {
		t.Fatalf("Download() = %v, want an explicit failure without raw output", err)
	}
}

func TestNativeToolsDownloadSkipsVendoredModule(t *testing.T) {
	w, nativeExec := localGoExecutor(t, t.TempDir(), map[string]string{
		"go.mod":             "module example.org/vendored\n\ngo 1.24\n\nrequire example.org/lib v1.0.0\n",
		"vendor/modules.txt": "# example.org/lib v1.0.0\n## explicit; go 1.24\nexample.org/lib\n",
	})
	executor := &countingExecutor{Executor: nativeExec}
	if err := offlineTools(t, executor).Download(t.Context(), w, language.Target{}); err != nil || executor.calls != 0 {
		t.Fatalf("Download() = %v with %d go invocations, want none for a vendored module", err, executor.calls)
	}
}

func TestNativeToolsCompilesEveryPackageTestSource(t *testing.T) {
	root := t.TempDir()
	w, nativeExec := localGoExecutor(t, root, map[string]string{
		"go.mod":                "module example.org/allpackages\n\ngo 1.24\n",
		"lib.go":                "package allpackages\n",
		"nested/nested.go":      "package nested\n",
		"nested/nested_test.go": "package nested\nimport \"testing\"\nfunc TestBroken(t *testing.T) { missingName() }\n",
	})
	p := golang.NativeTools{Executor: nativeExec}
	issues, err := p.Check(t.Context(), w, language.Target{})
	if err != nil {
		t.Fatal(err)
	}
	if len(issues) != 1 || issues[0].File != "nested/nested_test.go" {
		t.Fatalf("nested test diagnostics = %#v", issues)
	}
}

func TestServiceCompilation(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "ran")
	files := map[string]string{
		"go.mod":              "module example.org/root\ngo 1.24\n",
		"sibling/bad.go":      "package sibling\nvar _ = missing",
		"shared/lib.go":       "package shared\nconst X = 1",
		"api/pkg/use_test.go": "package pkg\nimport (\"testing\"; \"os\"; \"example.org/root/shared\")\nfunc TestUse(t *testing.T){ if shared.X==1 { os.WriteFile(" + strconv.Quote(marker) + ",nil,0600) }}",
	}
	target := language.Target{Path: "api", Metadata: map[string]string{"project_root": "."}}
	w, exec := localGoExecutor(t, t.TempDir(), files)
	p := offlineTools(t, exec)
	if issues, err := p.Check(t.Context(), w, target); err != nil || len(issues) != 0 {
		t.Fatalf("valid service: %v, %v", issues, err)
	}
	if _, err := os.Stat(marker); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("test marker: %v", err)
	}
	files["shared/lib.go"] = "package shared\nconst X = missing"
	w, p.Executor = localGoExecutor(t, t.TempDir(), files)
	if issues, err := p.Check(t.Context(), w, target); err != nil || len(issues) != 1 || issues[0].File != "shared/lib.go" {
		t.Fatalf("broken import: %v, %v", issues, err)
	}
}
