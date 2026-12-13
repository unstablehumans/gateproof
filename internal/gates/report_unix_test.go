//go:build darwin || linux

package gates_test

import (
	"math"
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestNewReportIdentity(t *testing.T) {
	for _, kind := range []string{"hardlink", "fifo", "symlink", "regular"} {
		t.Run(kind, func(t *testing.T) {
			w := testWorkspace(t)
			outside := filepath.Join(t.TempDir(), "data")
			if err := os.WriteFile(outside, []byte("synthetic"), 0600); err != nil {
				t.Fatal(err)
			}
			dest := filepath.Join(w.Root(), "report")
			ex := &recordingExecutor{run: func(execution.Request) execution.Outcome {
				var err error
				switch kind {
				case "hardlink":
					err = os.Link(outside, dest)
				case "fifo":
					err = syscall.Mkfifo(dest, 0600)
				case "symlink":
					err = os.Symlink(outside, dest)
				default:
					err = os.WriteFile(dest, []byte("fresh"), 0600)
				}
				if err != nil {
					t.Fatal(err)
				}
				return execution.Outcome{}
			}}
			a := &recordingAdapter{}
			registry, _ := gates.NewRegistry(a)
			g := testGate(".")
			g.OutputBytes = math.MaxInt64
			g.Findings = gates.FindingsSource{File: "report"}
			result, err := (gates.Runner{Executor: ex, Adapters: registry}).RunGate(t.Context(), g, w)
			if err != nil || result.Completed() != (kind == "regular") || (kind != "regular" && a.stdout != "") {
				t.Fatalf("report: %v %v", err, result.Err)
			}
		})
	}
}
