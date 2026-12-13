//go:build integration && (darwin || linux)

package app

import (
	"os"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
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
