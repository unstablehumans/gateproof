//go:build integration && (darwin || linux)

package main

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/report"
	"github.com/unstablehumans/gateproof/internal/source"
	"github.com/unstablehumans/gateproof/internal/usage"
)

type pinnedCLIProject struct {
	server   *httptest.Server
	revision string
}

func (p pinnedCLIProject) Open(ctx context.Context) (domain.Session, error) {
	return source.OpenFixture(ctx, p.server, source.Repository{URL: source.FixtureURL}, p.revision)
}

// Reuse the runner test's TLS Git server so both clients assess exactly the same revision.
func checkCLIScan(t *testing.T, ts *httptest.Server, ref, dir string, web object) {
	t.Helper()
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	var preview app.ScanPreview
	ctx, scope := usage.Begin(t.Context(), true)
	defer scope.Stop()
	got := a.Scan(ctx, app.ScanOptions{Source: pinnedCLIProject{ts, ref}, TargetPath: dir, Parent: t.TempDir(),
		Preview: func(p app.ScanPreview) error { preview = p; return nil }, Warn: func(string) error { return nil }}, engine.Publisher{})
	if got.Err != nil || got.State != domain.StateCompleted || got.Revision != ref || preview.Manifest != "go.mod" {
		t.Fatal(got.Err, got.State, got.Revision, preview)
	}
	scope.Stop()
	if peaks := scope.Peaks(); peaks.Memory.PeakBytes == nil || peaks.Disk.PeakBytes == nil || peaks.Disk.PeakBreakdown == nil || !peaks.Valid() || peaks.Disk.PeakBreakdown.DependencyCacheBytes != 0 || peaks.Disk.PeakBreakdown.BuildCacheBytes != 0 {
		t.Fatal("missing Git scan measurements", peaks)
	}
	data, err := json.Marshal(web)
	if err != nil {
		t.Fatal(err)
	}
	var saved report.Report
	if err := json.Unmarshal(data, &saved); err != nil {
		t.Fatal(err)
	}
	cli := report.Build(got, saved.AssessmentID, 0)
	if saved.Project.Revision != ref || saved.State != cli.State || !reflect.DeepEqual(cli.Target, saved.Target) || !reflect.DeepEqual(cli.Selection.Gates, saved.Selection.Gates) || len(cli.Baseline) != len(saved.Baseline) || len(cli.Scenarios) != len(saved.Scenarios) {
		t.Fatalf("CLI and Web differ at %s: %v / %v", ref, cli.Target, saved.Target)
	}
	for i, g := range cli.Baseline {
		if g.Name != saved.Baseline[i].Name || !g.Successful || !saved.Baseline[i].Successful {
			t.Fatal(g, saved.Baseline[i])
		}
	}
	for i, s := range cli.Scenarios {
		if s.ID != saved.Scenarios[i].ID || s.Verdict != saved.Scenarios[i].Verdict {
			t.Fatal(s, saved.Scenarios[i])
		}
	}
	t.Logf("CLI and Web agree at %s on %v", ref, preview)
}
