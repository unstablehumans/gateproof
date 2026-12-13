package architecture

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// architectureDocPath is the developer architecture overview relative to
// the module root.
const architectureDocPath = "docs/developer/architecture.md"

// documentedPackagePattern matches backtick-quoted module-relative
// package paths inside the document.
var documentedPackagePattern = regexp.MustCompile("`((?:cmd|internal)/[a-z0-9/]+)`")

// TestArchitectureDocMatchesRepositoryLayout keeps the package map in the
// developer architecture overview true to the repository: every package
// directory with Go files is documented, and every documented path
// exists.
func TestArchitectureDocMatchesRepositoryLayout(t *testing.T) {
	doc, err := os.ReadFile(filepath.Join("../..", architectureDocPath))
	if err != nil {
		t.Fatalf("read %s: %v", architectureDocPath, err)
	}
	document := string(doc)

	documented := map[string]bool{}
	for _, match := range documentedPackagePattern.FindAllStringSubmatch(document, -1) {
		path := match[1]
		documented[path] = true
		if _, statErr := os.Stat(filepath.Join("../..", path)); statErr != nil { //nolint:gosec // G703: path is regex-validated to match ^(cmd|internal)/ and joined to the module root
			t.Errorf("documented package %q does not exist in the repository", path)
		}
	}

	actual := goPackageDirectories(t)
	for _, path := range actual {
		if !documented[path] {
			t.Errorf("package %s is not documented in %s", path, architectureDocPath)
		}
	}
}

// goPackageDirectories walks the module and returns the slash-separated
// paths of directories containing Go source files.
func goPackageDirectories(t *testing.T) []string {
	t.Helper()

	var packages []string
	err := filepath.WalkDir("../..", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", ".agents", "docs", "openspec", "testdata":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		dir := strings.TrimPrefix(filepath.ToSlash(filepath.Dir(path)), "../../")
		if dir != "." && !contains(packages, dir) {
			packages = append(packages, dir)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk module: %v", err)
	}
	return packages
}

func contains(paths []string, path string) bool {
	for _, candidate := range paths {
		if candidate == path {
			return true
		}
	}
	return false
}
