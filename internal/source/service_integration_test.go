//go:build integration

package source

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-git/v5/plumbing"
	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/evaluator"
)

func serviceRemote(t *testing.T) (Git, string) {
	t.Helper()
	pack := newTestPack(11)
	add := func(kind plumbing.ObjectType, data string) plumbing.Hash {
		return pack.entry(t, kind, []byte(data), len(data), nil)
	}
	file := func(name, content string) string {
		h := add(plumbing.BlobObject, content)
		return "100644 " + name + "\x00" + string(h[:])
	}
	dir := func(name, content string) string {
		h := add(plumbing.TreeObject, content)
		return "40000 " + name + "\x00" + string(h[:])
	}
	api := dir("service1", file("api.go", "package api\n"))
	tool := dir("tool", file("go.mod", "module example.org/tool\n\ngo 1.24\n")+dir("cmd", file("main.go", "package cmd\n")))
	tree := add(plumbing.TreeObject, file("go.mod", "module example.org/platform\n\ngo 1.24\n")+api+dir("service2", file("lib.go", "package service2\n"))+tool)
	commit := add(plumbing.CommitObject, "tree "+tree.String()+"\n\nservice fixture\n")
	remote, sha, _, _ := remotePack(t, commit.String(), commit.String(), pack.finish(t))
	return remote, sha
}

func TestRemoteServiceScan(t *testing.T) {
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	const doc = `version: 1
selection: {profile: custom, include: {ids: [QLT-001]}}
gates:
  - {name: repo, executable: go, args: [version], adapter: text, timeout: 30s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}
targets:
  - id: api
    language: go
    path: service1
    gates:
      - {name: vet, executable: go, args: [vet, ./...], adapter: text, timeout: 1m, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}
  - id: cli
    language: go
    path: tool/cmd
    gates:
      - {name: vet, executable: go, args: [vet, ./...], adapter: text, timeout: 1m, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}
`
	for _, tc := range []struct {
		id, dir, owner string
		hidden         bool
	}{{"api", "service1", "platform", false}, {"cli", "tool/cmd", "tool", false}, {"cli", "tool/cmd", "tool", true}} {
		remote, sha := serviceRemote(t)
		file := filepath.Join(t.TempDir(), "config.yaml")
		yaml := doc
		if tc.hidden {
			yaml += "source: {exclude: [tool/go.mod]}\n"
		}
		if err := os.WriteFile(file, []byte(yaml), 0600); err != nil {
			t.Fatal(err)
		}
		warned := false
		got := a.Scan(t.Context(), app.ScanOptions{ConfigFile: file, Target: tc.id, Source: remote, Parent: t.TempDir(), Warn: func(string) error { warned = true; return nil }}, engine.Publisher{})
		if tc.hidden {
			if warned || got.Err == nil || !strings.Contains(got.Err.Error(), "source") {
				t.Fatal("hidden boundary", got.Err, warned)
			}
			continue
		}
		if got.Err != nil || got.State != domain.StateCompleted || got.Revision != sha || got.Target.Path != tc.dir || got.Target.Metadata["module"] != "example.org/"+tc.owner || len(got.Baseline) != 2 || got.Baseline[0].Gate.Scope != "." || got.Baseline[1].Gate.Scope != tc.dir || strings.Join(got.Baseline[1].Gate.Arguments, " ") != "vet ./..." || len(got.Scenarios) != 1 || got.Scenarios[0].Verdict != evaluator.VerdictBlocked {
			t.Fatalf("%v %v %v %+v", got.State, got.Err, got.Target, got.Scenarios)
		}
		t.Log(tc.id, sha, got.Target.Path, got.Target.Metadata["module"], got.Scenarios[0].Verdict)
	}
}

func TestRemotePathScan(t *testing.T) {
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	const doc = `version: 1
selection: {profile: custom, include: {ids: [QLT-001]}}
target_gates:
  - {name: vet, executable: go, args: [vet, ./...], adapter: text, timeout: 1m, findings: stderr, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}
`
	file := filepath.Join(t.TempDir(), "config.yaml")
	if err := os.WriteFile(file, []byte(doc), 0600); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ child, manifest string }{{"service1", "go.mod"}, {"service2", "go.mod"}, {"tool/cmd", "tool/go.mod"}} {
		remote, sha := serviceRemote(t)
		remote.Ref = sha
		parent := t.TempDir()
		var preview app.ScanPreview
		warned := false
		got := a.Scan(t.Context(), app.ScanOptions{ConfigFile: file, TargetPath: tc.child, Source: remote, Parent: parent,
			Preview: func(p app.ScanPreview) error { preview = p; return nil },
			Warn: func(string) error {
				if preview.Manifest != tc.manifest {
					t.Error("wrong or late preview", preview)
				}
				warned = true
				return nil
			}}, engine.Publisher{})
		if got.Err != nil || !warned || got.Revision != sha || got.Target.ID != "custom:go:"+tc.child || len(got.Baseline) != 1 || got.Baseline[0].Gate.Scope != tc.child || len(preview.Gates) != 1 || preview.Gates[0].Directory != tc.child || len(got.Scenarios) != 1 || got.Scenarios[0].Verdict != evaluator.VerdictBlocked {
			t.Fatal(got.Err, got.Target, got.Baseline, preview, got.Scenarios)
		}
		if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
			t.Fatal(entries, err)
		}
		t.Log(sha, preview, got.Scenarios[0].Verdict)
	}
}
