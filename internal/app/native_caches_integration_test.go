//go:build integration && (darwin || linux)

package app

import (
	"os"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/execution/native"
)

// TestRunNativeInjectsGoCacheOverrides proves the NativeOptions cache and
// proxy overrides reach the internal Go operations: a completed assessment
// with a satisfied manifest compiles its mutations inside the injected
// build cache, never in a host or scratch location.
func TestRunNativeInjectsGoCacheOverrides(t *testing.T) {
	a, o, _ := fixtureApp(t)
	o.GoProxy = "off"
	o.GoModCache = t.TempDir()
	o.GoBuildCache = t.TempDir()
	f := fixtureConfig(t, &o, "clean")
	result := a.RunNative(t.Context(), engine.Assessment{Project: &engine.Project{Locale: "en"}}, f, o, engine.Publisher{})
	assertEmpty(t, o.Parent)
	if result.State != domain.StateCompleted {
		t.Fatalf("state = %s (err: %v), want COMPLETED", result.State, result.Err)
	}
	if result.Target.Metadata["version"] == "" {
		t.Fatalf("toolchain fact missing: %+v", result.Target)
	}
	entries, err := os.ReadDir(o.GoBuildCache)
	if err != nil || len(entries) == 0 {
		t.Fatalf("injected build cache was not used: %v %v", entries, err)
	}
}

// TestRunNativeResolvesHostGoCaches proves the default wiring: without
// NativeOptions overrides, the composition resolves the caller's persistent
// cache locations and internal Go operations use them.
func TestRunNativeResolvesHostGoCaches(t *testing.T) {
	a, o, _ := fixtureApp(t)
	// Clear the fixture's hermetic overrides so the caller environment
	// decides; the offline proxy keeps the run hermetic.
	o.GoModCache, o.GoBuildCache = "", ""
	mod, build := t.TempDir(), t.TempDir()
	t.Setenv("GOMODCACHE", mod)
	t.Setenv("GOCACHE", build)
	f := fixtureConfig(t, &o, "clean")
	result := a.RunNative(t.Context(), engine.Assessment{Project: &engine.Project{Locale: "en"}}, f, o, engine.Publisher{})
	assertEmpty(t, o.Parent)
	if result.State != domain.StateCompleted {
		t.Fatalf("state = %s (err: %v), want COMPLETED", result.State, result.Err)
	}
	entries, err := os.ReadDir(build)
	if err != nil || len(entries) == 0 {
		t.Fatalf("caller-resolved build cache was not used: %v %v", entries, err)
	}
}

// TestRunNativeGatesRunOfflineAgainstHostCaches proves gate commands run
// against the injected host caches with dependency fetching disabled: a
// gate printing the Go cache locations and proxy reports the injected
// directories and "off", identically on the baseline and in a scenario.
func TestRunNativeGatesRunOfflineAgainstHostCaches(t *testing.T) {
	a, o, _ := fixtureApp(t)
	o.Policy.Commands = append(o.Policy.Commands, native.Command{
		Program: "go", Path: o.GoPath, Arguments: []string{"env", "GOMODCACHE", "GOCACHE", "GOPROXY"},
	})
	f := fixtureSource{doc: "version: 1\nlocale: en\ngates:\n" +
		"  - {name: goenv, executable: go, args: ['env', 'GOMODCACHE', 'GOCACHE', 'GOPROXY'], adapter: controlled, timeout: 10s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"}
	result := a.RunNative(t.Context(), engine.Assessment{Project: &engine.Project{Locale: "en"}}, f, o, engine.Publisher{})
	assertEmpty(t, o.Parent)
	if result.State != domain.StateCompleted || len(result.Baseline) != 1 || len(result.Scenarios) != 1 || len(result.Scenarios[0].GateRuns) != 1 {
		t.Fatalf("state = %s (err: %v), baseline %d, scenarios %d", result.State, result.Err, len(result.Baseline), len(result.Scenarios))
	}
	want := o.GoModCache + "\n" + o.GoBuildCache + "\noff\n"
	if got := result.Baseline[0].Result.Stdout; got != want {
		t.Errorf("baseline gate environment = %q, want %q", got, want)
	}
	if got := result.Scenarios[0].GateRuns[0].Result.Stdout; got != want {
		t.Errorf("scenario gate environment = %q, want %q", got, want)
	}
}

// TestRunNativeGateFailsWithoutFetching pins what happens when a gate needs
// a dependency preparation did not provide: with fetching disabled the gate
// fails like any failing gate (exit status 1, classified by its declared
// criteria) instead of downloading, and the baseline fails before any
// mutation.
func TestRunNativeGateFailsWithoutFetching(t *testing.T) {
	a, o, adapter := fixtureApp(t)
	o.Policy.Commands = append(o.Policy.Commands, native.Command{
		Program: "go", Path: o.GoPath, Arguments: []string{"run", "example.org/missing@v0.0.0"},
	})
	f := fixtureSource{doc: "version: 1\nlocale: en\ngates:\n" +
		"  - {name: fetch, executable: go, args: ['run', 'example.org/missing@v0.0.0'], adapter: controlled, timeout: 10s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n"}
	result := a.RunNative(t.Context(), engine.Assessment{Project: &engine.Project{Locale: "en"}}, f, o, engine.Publisher{})
	assertEmpty(t, o.Parent)
	if result.State != domain.StateBaselineFailed || len(result.Baseline) != 1 || len(result.Scenarios) != 0 {
		t.Fatalf("state = %s (err: %v), baseline %d, scenarios %d; want BASELINE_FAILED before any mutation", result.State, result.Err, len(result.Baseline), len(result.Scenarios))
	}
	run := result.Baseline[0]
	if run.Result.Err != nil || run.Result.ExitCode != 1 || run.Gate.IsSuccessful(run.Result) || !run.Gate.IsBlocking(run.Result) ||
		len(run.Result.Findings) != 0 || adapter.calls != 1 {
		t.Fatalf("gate run = %+v, want a completed unsuccessful run classified by its declared criteria", run.Result)
	}
	if !strings.Contains(run.Result.Stderr, "GOPROXY=off") {
		t.Fatalf("gate stderr = %q, want the go command's own diagnostic naming the disabled proxy", run.Result.Stderr)
	}
}
