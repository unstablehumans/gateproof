//go:build integration && (darwin || linux)

package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/source"
)

func TestLiveGateRecovery(t *testing.T) {
	repo := source.Repository{URL: source.FixtureURL}
	ts, commit := privateGit(t, repo)
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	gate := filepath.Join(t.TempDir(), "slow")
	if err := os.WriteFile(gate, []byte("#!/bin/sh\necho synthetic-private\nexec /bin/sleep 30\n"), 0500); err != nil {
		t.Fatal(err)
	}
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	api := backend.New(backend.Options{
		Origin: origin, Root: t.TempDir(), TTL: time.Minute, Workers: 1, Pending: 1,
		Repositories: []source.Repository{repo},
		Commands:     []backend.Command{{Program: "go", Path: gate, Arguments: []string{"test", "-json", "./..."}}},
		Translator:   a.Translator(), Ports: a.EnginePorts(nil, nil, nil, engine.Publisher{}),
		Open: func(ctx context.Context, r source.Repository, ref string) (domain.Session, error) {
			return source.OpenFixture(ctx, ts, r, ref)
		},
		Run: runner(goPath),
	})
	defer api.Close()
	b := &browser{t: t, h: api}
	b.call("POST", "session", nil, 201)
	input := object{"url": repo.URL, "revision": commit, "target_id": "go:.", "config": object{"source": "explicit", "yaml": strings.Replace(document, "adapter: go-test", "adapter: text", 1)}}
	review := b.call("POST", "config/validate", input, 200)
	req := object{"assessment_id": review["assessment_id"], "catalog_version": review["catalog_version"], "native_acknowledged": true, "setup": input}
	path := "assessments/" + review["assessment_id"].(string)
	const query = "?activity=1&resources=1"
	if b.call("POST", "assessments"+query, req, 202)["active_gates"] == nil {
		t.Fatal("missing extended launch")
	}
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(20 * time.Millisecond) {
		s := b.call("GET", path+query, nil, 200)
		if s["current_gate"] == "tests" {
			t.Log("live", s)
			break
		}
		if s["report"] != "pending" || time.Now().After(deadline) {
			t.Fatal(s)
		}
	}
	for _, q := range []string{"", "?activity=1", "?resources=1"} {
		if b.call("GET", path+q, nil, 200)["resource_usage"] != nil {
			t.Fatal("unexpected usage", q)
		}
	}
	live := b.call("GET", path+query, nil, 200)
	var next object
	for deadline := time.Now().Add(6 * time.Second); ; {
		time.Sleep(250 * time.Millisecond)
		next = b.call("GET", path+query, nil, 200)
		u := next["resource_usage"].(object)
		if u["revision"] != live["resource_usage"].(object)["revision"] && u["memory"].(object)["current_bytes"] != nil && u["disk"].(object)["current_bytes"] != nil || time.Now().After(deadline) {
			break
		}
	}
	u, ok := next["resource_usage"].(map[string]any)
	if !ok || next["sequence"] != live["sequence"] || u["revision"] == live["resource_usage"].(map[string]any)["revision"] {
		t.Fatal(next)
	}
	for _, k := range []string{"memory", "disk"} {
		metric := u[k].(map[string]any)
		if metric["current_bytes"] == nil || metric["current_bytes"].(float64) <= 0 || metric["peak_bytes"].(float64) < metric["current_bytes"].(float64) {
			t.Fatal(u)
		}
	}
	t.Log("observations", u)
	other := &browser{t: t, h: api}
	other.call("POST", "session", nil, 201)
	other.call("GET", path+query, nil, 404)
	other.call("GET", path+"/events?after=0&activity=1", nil, 404)
	legacy := b.call("POST", "assessments", req, 200)
	recovered := b.call("POST", "assessments"+query, req, 200)
	if legacy["active_gates"] != nil || legacy["current_gate"] != nil || legacy["sequence"] != recovered["sequence"] || recovered["current_gate"] != "tests" {
		t.Fatal(legacy, recovered)
	}
	if b.call("POST", path+"/cancel"+query, nil, 202)["current_gate"] != "tests" {
		t.Fatal("missing cancel snapshot")
	}
	final := b.wait(path+query, "CANCELLED")
	t.Log("terminal", final)
	snapshot := final["resource_usage"].(map[string]any)
	for _, k := range []string{"memory", "disk"} {
		m := snapshot[k].(map[string]any)
		if m["current_bytes"] != nil || m["peak_bytes"] == nil {
			t.Fatal(m)
		}
	}
	if final["report"] == "available" {
		checkUsageReport(t, b, path)
	}
	if final["current_gate"] != nil || len(final["active_gates"].([]any)) != 0 {
		t.Fatal(final)
	}
}
