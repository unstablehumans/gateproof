//go:build darwin || linux

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/source"
	disk "github.com/unstablehumans/gateproof/internal/storage"
)

// Exercise the real child in ordinary race CI without enabling the
// integration-only Git transport. Rebind the fixture to a sealed local tree.
func TestRunnerResourceUsage(t *testing.T) {
	checkout := t.TempDir()
	for name, body := range map[string]string{"go.mod": "module example.test/sample\n\ngo 1.24\n", "sample.go": "package sample\n"} {
		if err := os.WriteFile(filepath.Join(checkout, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	gate, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	b, _ := fixture(t, func(ctx context.Context, job backend.Job, publish func(backend.Update)) (*backend.Result, error) {
		ctx = source.WithParent(disk.WithBudget(ctx, job.Budget), job.Parent())
		snap, err := (source.Local{Dir: checkout, Policy: source.Policy{Include: func(string) bool { return true }}}).Capture(ctx)
		if err != nil {
			return nil, err
		}
		defer func() {
			if err := snap.Close(); err != nil {
				t.Error(err)
			}
		}()
		job.Snapshot = snap
		job.Commands[0].Path = gate
		job.Explicit = strings.Replace(document, "adapter: go-test", "adapter: text", 1)
		job.Binding, err = source.Binding(ctx, snap, job.Scope, job.Explicit)
		if err != nil {
			return nil, err
		}
		if err = reviewFixture(ctx, checkout, &job); err != nil {
			return nil, err
		}
		return runner(goPath)(ctx, job, publish)
	})
	b.call("POST", "session", nil, 201)
	req := b.launchInput()
	path := "assessments/" + req["assessment_id"].(string)
	b.call("POST", "assessments", req, 202)
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		status := b.call("GET", path, nil, 200)
		if status["state"] == "BASELINE_FAILED" {
			break
		}
		if status["report"] != "pending" || time.Now().After(deadline) {
			t.Fatal(status)
		}
	}
	checkUsageReport(t, b, path)
	b.storageCount(0)
}

func TestMain(m *testing.M) {
	// Only the synthetic gate receives these exact arguments.
	if reflect.DeepEqual(os.Args[1:], []string{"test", "-json", "./..."}) {
		time.Sleep(time.Second)
		os.Exit(1)
	}
	if len(os.Args) > 1 && (os.Args[1] == "runner" || os.Args[1] == "guard") {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func checkUsageReport(t *testing.T, b *browser, path string) {
	t.Helper()
	snapshot, ok := b.call("GET", path+"?activity=1&resources=1", nil, 200)["resource_usage"].(map[string]any)
	if !ok {
		t.Fatal("missing snapshot")
	}
	delete(snapshot, "revision")
	doc := b.call("GET", path+"/report", nil, 200)
	disk := doc["resource_usage"].(object)["disk"].(object)
	checkComposition(t, disk, "peak")
	delete(disk, "peak_breakdown")
	if !reflect.DeepEqual(snapshot, doc["resource_usage"]) || snapshot["memory"].(map[string]any)["coverage"] != "partial" || snapshot["disk"].(map[string]any)["peak_bytes"] == nil {
		t.Fatal("inconsistent usage", snapshot, doc["resource_usage"])
	}
	t.Log("retained", snapshot)
}

// Native-only fixtures bypass HTTP admission. Bind the synthetic checkout
// using the same resolver and approved commands before handing it to the child.
func reviewFixture(ctx context.Context, dir string, j *backend.Job) error {
	a, err := app.New()
	if err != nil {
		return err
	}
	cfg, err := config.Read(strings.NewReader(j.Explicit))
	if err != nil {
		return err
	}
	cfg = cfg.Effective(config.Limits{}.RepositoryCeilings(), "")
	if j.Selection != nil {
		cfg.Selection = *j.Selection
	}
	scenarios, err := cfg.Validate(a.Languages(), a.Catalog(), a.Adapters())
	if err != nil {
		return err
	}
	ids := make([]string, len(scenarios))
	for i, sc := range scenarios {
		ids[i] = sc.ID
	}
	w, err := language.OpenWorkspace(dir)
	if err != nil {
		return err
	}
	detected, err := a.EnginePorts(nil, nil, nil, engine.Publisher{}).Detector.Detect(ctx, w)
	if err != nil {
		return err
	}
	r, err := engine.ResolveTarget(ctx, w, a.Languages(), &cfg, detected, j.Target, j.TargetPath)
	if err != nil {
		return err
	}
	defs, err := r.BindGates(&cfg, w, a.Adapters())
	if err != nil {
		return err
	}
	j.Operation, err = j.ExecutionDigest(r, defs, &cfg, ids, a.Catalog().Version())
	return err
}

func TestConcurrentResourceOwnership(t *testing.T) {
	var started atomic.Int32
	small, _ := workerFixture(t, func(ctx context.Context, j backend.Job, _ func(backend.Update)) (*backend.Result, error) {
		size := 1 << 20
		if started.Add(1) == 2 {
			size *= 4
		}
		if err := os.WriteFile(filepath.Join(j.Parent(), "private"), make([]byte, size), 0600); err != nil {
			t.Error(err)
			return nil, err
		}
		<-ctx.Done()
		return nil, ctx.Err()
	}, time.Minute, remote, nil, 2)
	large := &browser{t: t, h: small.h}
	launch := func(b *browser) string {
		b.call("POST", "session", nil, 201)
		req := b.launchInput()
		b.call("POST", "assessments", req, 202)
		b.call("POST", "assessments", req, 200)
		return "assessments/" + req["assessment_id"].(string)
	}
	first := launch(small)
	for deadline := time.Now().Add(time.Second); started.Load() == 0; {
		if time.Now().After(deadline) {
			t.Fatal("not dispatched")
		}
		time.Sleep(time.Millisecond)
	}
	second := launch(large)
	const q = "?activity=1&resources=1"
	large.call("GET", first+q, nil, 404)
	small.call("GET", second+q, nil, 404)
	peak := func(b *browser, path string) float64 {
		u := b.call("GET", path+q, nil, 200)["resource_usage"].(object)
		if u["memory"].(object)["coverage"] != "unavailable" {
			t.Fatal("charged server", u)
		}
		disk := u["disk"].(object)
		if disk["current_bytes"] != nil {
			checkComposition(t, disk, "current")
			if disk["current_breakdown"].(object)["other_bytes"] != disk["current_bytes"] {
				t.Fatal(disk)
			}
		}
		value, _ := u["disk"].(object)["peak_bytes"].(float64)
		return value
	}
	for deadline := time.Now().Add(5 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		a, b := peak(small, first), peak(large, second)
		if a >= 1<<20 && a < 2<<20 && b >= 4<<20 && b < 5<<20 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal(a, b)
		}
	}
	for b, path := range map[*browser]string{small: first, large: second} {
		b.call("POST", path+"/cancel", nil, 202)
		b.wait(path, "CANCELLED")
	}
	small.storageCount(0)
}

func checkComposition(t *testing.T, d object, kind string) {
	t.Helper()
	b, ok := d[kind+"_breakdown"].(object)
	if !ok || len(b) != 7 {
		t.Fatal("missing breakdown", d)
	}
	var sum float64
	for _, n := range b {
		sum += n.(float64)
	}
	if sum != d[kind+"_bytes"] {
		t.Fatal(d)
	}
}
