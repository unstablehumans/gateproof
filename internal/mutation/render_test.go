package mutation_test

import (
	"flag"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/mutation"
)

var update = flag.Bool("update", false, "rewrite golden files")

func templateFiles() []catalog.FileSpec {
	return []catalog.FileSpec{
		{
			Path: "{{.TargetPath}}/weak_hash.go",
			Content: `// {{.ScenarioID}}: injected defect
package crypto

var apiKey = "{{.Secrets.APIKey}}"
`,
		},
		{
			Path: "{{.TargetPath}}/weak_hash_test.go",
			Content: `// {{.ScenarioID}}: injected defect test
package crypto

func TestWeakHashDetected() {}
`,
		},
	}
}

func templateData() mutation.Data {
	return mutation.Data{
		ScenarioID: "SECRET-001",
		Language:   domain.LanguageID("go"),
		TargetPath: "internal/crypto",
		Secrets:    map[string]string{"APIKey": "gp-secret-001-token"}, //nolint:gosec // G101: synthetic marker value, not a real credential
	}
}

func TestRenderIsDeterministic(t *testing.T) {
	first, err := mutation.Render(templateFiles(), templateData())
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	second, err := mutation.Render(templateFiles(), templateData())
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if len(first) != len(second) {
		t.Fatalf("rendered %d and %d operations, want equal counts", len(first), len(second))
	}
	for i := range first {
		if first[i].Path != second[i].Path {
			t.Errorf("operation %d path = %q, want %q", i, second[i].Path, first[i].Path)
		}
		if first[i].Content != second[i].Content {
			t.Errorf("operation %d (%s) content differs between renders", i, first[i].Path)
		}
	}
}

func TestRenderGoldenFiles(t *testing.T) {
	operations, err := mutation.Render(templateFiles(), templateData())
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	goldenDir := filepath.Join("testdata", "golden")

	if *update {
		for _, op := range operations {
			golden := filepath.Join(goldenDir, filepath.FromSlash(op.Path))
			if err := os.MkdirAll(filepath.Dir(golden), 0o750); err != nil {
				t.Fatalf("mkdir golden: %v", err)
			}
			if err := os.WriteFile(golden, []byte(op.Content), 0o600); err != nil {
				t.Fatalf("write golden: %v", err)
			}
		}
		return
	}

	expected := goldenFileSet(t, goldenDir)
	actual := make([]string, 0, len(operations))
	for _, op := range operations {
		actual = append(actual, op.Path)
	}
	sortedExpected := slices.Clone(expected)
	slices.Sort(sortedExpected)
	sortedActual := slices.Clone(actual)
	slices.Sort(sortedActual)
	if !slices.Equal(sortedExpected, sortedActual) {
		t.Errorf("rendered file set %v does not match golden file set %v", sortedActual, sortedExpected)
	}

	expectedSet := map[string]struct{}{}
	for _, path := range expected {
		expectedSet[path] = struct{}{}
	}
	for _, op := range operations {
		golden, err := os.ReadFile(filepath.Join(goldenDir, filepath.FromSlash(op.Path))) //nolint:gosec // G304: golden fixture path inside testdata
		if err != nil {
			t.Fatalf("read golden %q: %v", op.Path, err)
		}
		if string(golden) != op.Content {
			t.Errorf("rendered %q differs from golden file", op.Path)
		}
		delete(expectedSet, op.Path)
	}
	if len(expectedSet) > 0 {
		for path := range expectedSet {
			t.Errorf("golden file %q has no rendered operation", path)
		}
	}
}

func TestRenderTwiceIntoIdenticalWorkspaces(t *testing.T) {
	workspaceA := newWorkspace(t)
	workspaceB := newWorkspace(t)

	first, err := mutation.Render(templateFiles(), templateData())
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	second, err := mutation.Render(templateFiles(), templateData())
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if err := mutation.Apply(workspaceA, first); err != nil {
		t.Fatalf("Apply to first workspace failed: %v", err)
	}
	if err := mutation.Apply(workspaceB, second); err != nil {
		t.Fatalf("Apply to second workspace failed: %v", err)
	}

	filesA := workspaceFiles(t, workspaceA)
	filesB := workspaceFiles(t, workspaceB)

	if len(filesA) != len(filesB) {
		t.Fatalf("workspaces hold %d and %d files, want equal counts", len(filesA), len(filesB))
	}
	for path, contentA := range filesA {
		contentB, ok := filesB[path]
		if !ok {
			t.Errorf("file %q missing in second workspace", path)
			continue
		}
		if contentA != contentB {
			t.Errorf("file %q content differs between workspaces", path)
		}
	}
}

func TestRenderRejectsInvalidTemplate(t *testing.T) {
	files := []catalog.FileSpec{
		{Path: "broken.go", Content: "{{ .Unclosed"},
	}

	_, err := mutation.Render(files, templateData())
	if err == nil {
		t.Fatal("Render accepted an invalid template, want error")
	}
}

func goldenFileSet(t *testing.T, goldenDir string) []string {
	t.Helper()

	paths := []string{}
	err := filepath.WalkDir(goldenDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		rel, relErr := filepath.Rel(goldenDir, path)
		if relErr != nil {
			return relErr
		}
		paths = append(paths, filepath.ToSlash(rel))
		return nil
	})
	if err != nil {
		t.Fatalf("walk golden dir: %v", err)
	}
	return paths
}

func workspaceFiles(t *testing.T, workspace *language.Workspace) map[string]string {
	t.Helper()

	files := map[string]string{}
	err := fs.WalkDir(workspace.FS(), ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		content, err := fs.ReadFile(workspace.FS(), path)
		if err != nil {
			return err
		}
		files[path] = string(content)
		return nil
	})
	if err != nil {
		t.Fatalf("walk workspace: %v", err)
	}
	return files
}
