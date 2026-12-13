// Package architecture holds repository-level architecture enforcement
// tests: import boundaries between the core engine, the composition root
// and concrete language modules.
package architecture

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const (
	modulePath = "github.com/unstablehumans/gateproof"

	nativePath = modulePath + "/internal/execution/native"
	appPath    = modulePath + "/internal/app"

	golangModulePath   = modulePath + "/internal/language/golang"
	testlangModulePath = modulePath + "/internal/language/testlang"
)

// packageInfo is the subset of go list -json output the boundary check
// needs. Deps are the non-test transitive dependencies.
type packageInfo struct {
	ImportPath string
	Imports    []string
	Deps       []string
}

// TestImportBoundaries asserts two boundaries over the whole module:
//
//  1. no package except the composition root (internal/app) imports a
//     concrete language module (golang, testlang); and
//  2. only the native executor imports os/exec directly. Composition
//     may reach it transitively through the executor.
//
// The boundaries are enforced with go list -deps data, not convention.
func TestImportBoundaries(t *testing.T) {
	trackModuleSources(t)

	packages := listPackages(t)

	if len(packages) == 0 {
		t.Fatal("go list returned no packages")
	}

	concreteModules := map[string]bool{
		golangModulePath:   true,
		testlangModulePath: true,
	}

	for _, pkg := range packages {
		if !processImportsAllowed(pkg) {
			t.Errorf("process execution outside native boundary in %s", pkg.ImportPath)
		}
		for _, dep := range pkg.Deps {
			if concreteModules[dep] && pkg.ImportPath != appPath {
				t.Errorf(
					"package %s imports concrete language module %s; only %s may",
					pkg.ImportPath,
					dep,
					appPath,
				)
			}
		}
	}
}

// trackModuleSources opens every module source file. The test result
// cache tracks files the test opens, so any import change anywhere in
// the module invalidates the cached boundary result and re-runs the
// check; the go list subprocess alone is not enough for that.
func trackModuleSources(t *testing.T) {
	t.Helper()

	err := filepath.WalkDir("../..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".git" || d.Name() == ".agents" {
				return fs.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		file, openErr := os.Open(path) //nolint:gosec // G304: cache-tracking read of module source files
		if openErr != nil {
			return openErr
		}
		return file.Close()
	})
	if err != nil {
		t.Fatalf("track module sources: %v", err)
	}
}

// listPackages runs go list -json over every package of the module.
func listPackages(t *testing.T) []packageInfo {
	t.Helper()

	cmd := exec.CommandContext(t.Context(), "go", "list", "-json", modulePath+"/...")
	var output, cmdErr bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &cmdErr
	if err := cmd.Run(); err != nil {
		t.Fatalf("go list failed: %v: %s", err, cmdErr.String())
	}

	var packages []packageInfo
	decoder := json.NewDecoder(&output)
	for {
		var pkg packageInfo
		err := decoder.Decode(&pkg)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			t.Fatalf("decode go list output: %v", err)
		}
		if strings.HasPrefix(pkg.ImportPath, modulePath) {
			packages = append(packages, pkg)
		}
	}
	return packages
}

func TestProcessImportBoundary(t *testing.T) {
	for _, tc := range []struct {
		path            string
		direct, allowed bool
	}{
		{nativePath, true, true}, {appPath, false, true}, {appPath, true, false},
		{golangModulePath, false, false}, {testlangModulePath, true, false},
		{modulePath + "/internal/gates", true, false}, {modulePath + "/internal/engine", false, false},
	} {
		p := packageInfo{ImportPath: tc.path, Deps: []string{"os/exec"}}
		if tc.direct {
			p.Imports = p.Deps
		}
		if processImportsAllowed(p) != tc.allowed {
			t.Errorf("process imports for %s (direct=%v)", tc.path, tc.direct)
		}
	}
}

func processImportsAllowed(p packageInfo) bool {
	if p.ImportPath == nativePath {
		return true
	}
	return !slices.Contains(p.Imports, "os/exec") && (p.ImportPath == appPath || !slices.Contains(p.Deps, "os/exec"))
}
