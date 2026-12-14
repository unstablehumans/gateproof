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
	cliPath    = modulePath + "/cmd/gateproof"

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

// TestImportBoundaries asserts the boundaries over the whole module:
//
//  1. only the native executor imports os/exec directly; composition may
//     reach it transitively through the executor;
//  2. only the composition root (internal/app) imports concrete language
//     modules;
//  3. core engine packages never reach process execution or concrete
//     modules even transitively. The cmd entrypoint is the one exempted
//     consumer: the binary depends on the composition root and therefore
//     on its transitive dependencies, but never on os/exec or a concrete
//     language module directly.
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
		if violated := boundaryViolated(pkg, concreteModules); violated {
			t.Errorf("import boundary violated in %s", pkg.ImportPath)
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
		path    string
		direct  bool
		core    bool
		wantErr bool
	}{
		{path: nativePath, direct: true},
		{path: appPath, core: true},
		{path: appPath, direct: true, wantErr: true},
		{path: cliPath, core: true},
		{path: modulePath + "/cmd/gpweb", core: true},
		{path: modulePath + "/cmd/gpweb", direct: true, wantErr: true},
		{path: modulePath + "/internal/backend", core: true, wantErr: true},
		{path: cliPath, direct: true, wantErr: true},
		{path: golangModulePath, core: true, wantErr: true},
		{path: testlangModulePath, direct: true, wantErr: true},
		{path: modulePath + "/internal/engine", core: true, wantErr: true},
		{path: modulePath + "/internal/gates", direct: true, wantErr: true},
	} {
		p := packageInfo{ImportPath: tc.path, Deps: []string{"os/exec"}}
		if tc.direct {
			p.Imports = p.Deps
		}
		if tc.core {
			p.Deps = append(p.Deps, golangModulePath)
		}
		if boundaryViolated(p, concreteModulePaths()) == !tc.wantErr {
			t.Errorf("boundary check for %s (direct=%v core=%v) = %v, want violation %v",
				tc.path, tc.direct, tc.core, !tc.wantErr, tc.wantErr)
		}
	}
}

// concreteModulePaths lists the concrete language module paths for the
// unit-level table test.
func concreteModulePaths() map[string]bool {
	return map[string]bool{golangModulePath: true, testlangModulePath: true}
}

// boundaryViolated mirrors one iteration of the whole-module boundary
// check for a single package.
func boundaryViolated(p packageInfo, concreteModules map[string]bool) bool {
	if p.ImportPath != nativePath && slices.Contains(p.Imports, "os/exec") {
		return true
	}
	for _, dep := range p.Imports {
		if concreteModules[dep] && p.ImportPath != appPath {
			return true
		}
	}
	if p.ImportPath == appPath || p.ImportPath == cliPath || p.ImportPath == modulePath+"/cmd/gpweb" || p.ImportPath == nativePath {
		return false
	}
	for _, dep := range p.Deps {
		if concreteModules[dep] {
			return true
		}
	}
	return slices.Contains(p.Deps, "os/exec")
}
