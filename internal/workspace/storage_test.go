package workspace

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStorageBoundaries(t *testing.T) {
	parent := t.TempDir()
	project := filepath.Join(parent, "original")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	sibling := filepath.Join(parent, "original-cache")
	for _, name := range []string{"link", "broken"} {
		target := project
		if name == "broken" {
			target = filepath.Join(project, "missing")
		}
		if err := os.Symlink(target, filepath.Join(parent, name)); err != nil {
			t.Fatal(err)
		}
	}
	if CheckTempParent(project, parent) != nil || CheckCache(project, parent) == nil {
		t.Fatal("temporary parent and cache must be distinguished")
	}
	for _, path := range []string{project, filepath.Join(project, "future"), filepath.Join(parent, "link", "future"), filepath.Join(parent, "broken", "child"), "relative", sibling + "/../original"} {
		if CheckCache(project, path) == nil || CheckTempParent(project, path) == nil {
			t.Errorf("accepted %q", path)
		}
	}
	if CheckCache(project, sibling) != nil || CheckTempParent(project, sibling) != nil {
		t.Fatal("rejected external storage")
	}
	if _, err := os.Stat(sibling); !os.IsNotExist(err) {
		t.Fatal("created cache")
	}
	alt := filepath.Join(parent, "ORIGINAL")
	if _, err := os.Stat(alt); err == nil {
		if CheckCache(project, filepath.Join(alt, "future")) == nil {
			t.Fatal("case alias was accepted")
		}
		if _, err := New(filepath.Join(alt, "work"), project); err == nil {
			t.Fatal("allocated within original via case alias")
		}
	}
}

func TestPhysicalSourceBeforeCleaning(t *testing.T) {
	other, project := t.TempDir(), t.TempDir()
	child := filepath.Join(project, "child")
	if err := os.Mkdir(child, 0700); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(other, "link")
	if err := os.Symlink(child, link); err != nil {
		t.Fatal(err)
	}
	src := link + "/.."
	if CheckCache(src, filepath.Join(project, "new")) == nil || CheckTempParent(src, project) == nil {
		t.Error("allowed storage inside physical source")
	}
	if CheckCache(src, other) != nil {
		t.Error("unexpected overlap with lexical parent")
	}
}
