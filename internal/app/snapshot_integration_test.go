//go:build integration && (darwin || linux)

package app

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/source"
)

// Executed only by the synthetic, trusted fixture in TestEditingGates.
func TestSnapshotEditor(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" || os.Args[3] != "edit" {
		return
	}
	if b, err := os.ReadFile("fixture.go"); err != nil || string(b) != "package fixture\n" {
		os.Exit(2)
	}
	if err := os.WriteFile("fixture.go", []byte("edited"), 0600); err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}

func TestEditingGates(t *testing.T) {
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	files := traceFixture()
	files["fixture.go"] = []byte("package fixture\n")
	doc := "version: 1\ntargets: [{id: app, language: go, path: .}]\nselection: {profile: extended}\ngates:\n"
	for _, name := range []string{"first", "second"} {
		doc += fmt.Sprintf("  - {name: %s, executable: %q, args: ['-test.run=^TestSnapshotEditor$', '--', edit], adapter: text, timeout: 1m, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n", name, bin)
	}
	files[".gateproof.yaml"] = []byte(doc)
	for name, b := range files {
		p := filepath.Join(dir, name)
		if err = os.MkdirAll(filepath.Dir(p), 0700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(p, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("GOCACHE", t.TempDir())
	t.Setenv("GOMODCACHE", t.TempDir())
	var serial []string
	for _, workers := range []int{0, 4} {
		parent := t.TempDir()
		result := a.Scan(t.Context(), ScanOptions{Target: "app", Source: source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}, Parent: parent, ScenarioConcurrency: workers, Warn: func(string) error { return nil }}, engine.Publisher{})
		assertEmpty(t, parent)
		if result.State != domain.StateCompleted || len(result.Baseline) != 2 || len(result.Scenarios) != 24 {
			t.Fatalf("%v %v %v", result.State, result.Err, result.Baseline)
		}
		var ids []string
		for _, run := range result.Scenarios {
			ids = append(ids, run.Scenario.ID)
			if run.Validation == nil || !run.Validation.DefectPresent || len(run.GateRuns) != 2 || run.Verdict != evaluator.VerdictMissed {
				t.Fatalf("%s %v %v", run.Scenario.ID, run.Verdict, run.Err)
			}
		}
		if workers == 0 {
			serial = ids
		} else if !slices.Equal(serial, ids) {
			t.Fatal(ids)
		}
		if b, e := os.ReadFile(filepath.Join(dir, "fixture.go")); e != nil || string(b) != "package fixture\n" {
			t.Fatal("original changed")
		}
	}
}
