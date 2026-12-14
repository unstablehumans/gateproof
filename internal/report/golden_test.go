package report_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/report"
)

// These portable documents are examples for downstream consumers. Refresh with
// go test ./internal/report -run TestSchemaTwoDocuments -update after review.
func TestSchemaTwoDocuments(t *testing.T) {
	complete := testResult()
	complete.Inventory = []engine.Selected{{Scenario: complete.Scenarios[0].Scenario, Decision: &language.Applicability{Applicable: true}}}
	failed := testResult()
	failed.Inventory, failed.Scenarios = complete.Inventory, nil
	failed.State = domain.StateBaselineFailed
	failed.Baseline[0].Result.ExitCode = 1
	cancelled := complete
	cancelled.State, cancelled.Err = domain.StateCancelled, context.Canceled
	cancelled.Revision = "259f5236fb1ff0d6c86cb6b9c10a406544a8694f"
	pending := complete.Inventory[0]
	pending.Scenario.ID = "CRYPTO-002"
	cancelled.Inventory = []engine.Selected{complete.Inventory[0], pending}
	for _, tc := range []struct {
		name, kind string
		result     engine.Result
	}{
		{"completed", "local", complete},
		{"baseline", "local", failed},
		{"interrupted", "git", cancelled},
		{"preparation", "git", engine.Result{State: domain.StateFailed, Err: errors.New("private")}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := report.Build(tc.result, "assessment-1", time.Minute)
			r.Environment.OS, r.Environment.Arch = "linux", "amd64"
			r.Project.Kind, r.Project.Name = tc.kind, "demo"
			r.SetThreshold("79.95")
			var wire, pretty bytes.Buffer
			if err := report.WriteJSON(&wire, r); err != nil {
				t.Fatal(err)
			}
			if err := json.Indent(&pretty, wire.Bytes(), "", "  "); err != nil {
				t.Fatal(err)
			}
			pretty.WriteByte('\n')
			file := filepath.Join("testdata", "saved", "v2-"+tc.name+".json")
			if *update {
				if err := os.WriteFile(file, pretty.Bytes(), 0600); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(filepath.Clean(file))
			if err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(want, pretty.Bytes()) {
				t.Errorf("public schema differs from %s", file)
			}
			got, err := report.ReadFile(file)
			if err != nil || !reflect.DeepEqual(got.Report, r) {
				t.Fatalf("saved report did not round-trip: %v", err)
			}
		})
	}
}
