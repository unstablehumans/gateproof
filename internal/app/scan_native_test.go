//go:build darwin || linux

package app_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/source"
)

// TestScanHelperProcess is the controlled gate binary the scan test
// approves: a clean run fails the baseline deliberately, and a workspace
// containing the sensitive .env store proves a selection leak.
func TestScanHelperProcess(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	if _, err := os.Stat(".env"); err == nil {
		os.Exit(91) // selection leak: the sensitive store reached the workspace
	}
	os.Exit(1) // deliberate baseline failure keeps the scan fast
}

func TestScanRunsNativelyAndCleansUp(t *testing.T) {
	application, err := app.New()
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	dir := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"go.mod": "module scanfixture\n\ngo 1.24\n",
		"lib.go": "package scanfixture\n",
		".gateproof.yaml": "version: 1\ngates:\n" +
			"  - {name: gate, executable: " + bin + ", args: ['-test.run=^TestScanHelperProcess$', '--', 'fail'], " +
			"adapter: text, timeout: 30s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	warnings := []string{}
	parent := t.TempDir()
	provider := source.Local{Dir: dir, Policy: source.Policy{Include: func(string) bool { return true }}}
	result := application.Scan(t.Context(), app.ScanOptions{
		Path:   dir,
		Parent: parent,
		Source: provider,
		Warn: func(message string) error {
			warnings = append(warnings, message)
			return nil
		},
	}, engine.Publisher{})

	if result.State != domain.StateBaselineFailed {
		t.Fatalf("state = %v (err: %v), want BASELINE_FAILED", result.State, result.Err)
	}
	// Exit 91 means the sensitive .env store reached the workspace: the
	// deliberate baseline failure exits 1.
	if len(result.Baseline) != 1 || result.Baseline[0].Result.ExitCode != 1 {
		t.Fatalf("baseline = %+v, want one gate exiting 1 (91 would be a selection leak)", result.Baseline)
	}
	if len(warnings) != 1 {
		t.Fatalf("warnings = %d, want exactly one before the first command", len(warnings))
	}
	entries, err := os.ReadDir(parent)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 0 {
		t.Fatalf("parent still holds %d entries after the run", len(entries))
	}
}
