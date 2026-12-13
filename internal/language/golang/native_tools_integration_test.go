//go:build integration

package golang_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
)

// The two tests below run the real local Go toolchain with a cold build
// cache per invocation; they are integration-grade by cost, not by setup.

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
