//go:build darwin || linux

package app

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/gates"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/storage"
)

type fixtureSource struct {
	doc string
	dir string
}

func (f fixtureSource) LocalRoot() string { return f.dir }
func (f fixtureSource) Capture(context.Context) (domain.Snapshot, error) {
	return domain.Snapshot{Revision: "synthetic", Files: map[string][]byte{
		".gateproof.yaml": []byte(f.doc), "go.mod": []byte("module example.org/fixture\n\ngo 1.24\n"), "lib.go": []byte("package fixture\n"),
	}}, nil
}

type fixtureAdapter struct{ calls int }

func (*fixtureAdapter) Name() string { return "controlled" }
func (a *fixtureAdapter) Parse(_ gates.Gate, stdout, _ string) ([]gates.Finding, error) {
	a.calls++
	if stdout == "match" {
		return []gates.Finding{{File: "injected/added.go", Rule: "test"}}, nil
	}
	return nil, nil
}

func fixtureApp(t *testing.T) (*App, NativeOptions, *fixtureAdapter) {
	t.Helper()
	a, err := New()
	if err != nil {
		t.Fatal(err)
	}
	a.scenarios, err = catalog.New("1", []catalog.Scenario{{
		ID: "CRYPTO-001", Version: "1", Category: domain.CategoryCrypto, Severity: domain.SeverityHigh,
		Description: catalog.LocalizedText{"en": "fixture"}, Recommendations: catalog.LocalizedText{"en": "fixture"}, Tests: []string{"fixture"},
		Implementations: []catalog.Implementation{{Language: "go", Files: []catalog.FileSpec{{Path: "injected/added.go", Content: "package fixture\n"}}, Applicability: func(language.Facts) (bool, string) { return true, "" }}},
		Evidence:        catalog.EvidenceSpec{Files: []string{"injected/added.go"}},
	}})
	if err != nil {
		t.Fatal(err)
	}
	adapter := &fixtureAdapter{}
	registry, err := gates.NewRegistry(adapter)
	if err != nil {
		t.Fatal(err)
	}
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	// Isolated Go caches and an offline proxy keep fixture assessments
	// hermetic: they never read from or write to the developer's host caches
	// or reach the network.
	return a, NativeOptions{
		Parent: t.TempDir(), GoPath: goPath,
		GoProxy: "off", GoModCache: t.TempDir(), GoBuildCache: t.TempDir(),
		Adapters: registry, Policy: native.Policy{Trusted: true, Warn: func(string) error { return nil }},
	}, adapter
}

func fixtureConfig(t *testing.T, opts *NativeOptions, commands ...string) fixtureSource {
	t.Helper()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	doc := "version: 1\nlocale: ru\ngates:\n"
	for _, name := range commands {
		args := []string{"-test.run=^TestAssessmentHelper$", "--", name}
		opts.Policy.Commands = append(opts.Policy.Commands, native.Command{Program: "helper", Path: bin, Arguments: args})
		doc += fmt.Sprintf("  - {name: %s, executable: helper, args: ['%s', '--', '%s'], adapter: controlled, timeout: 10s, findings: stdout, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}\n", name, args[0], name)
	}
	return fixtureSource{doc: doc}
}

func TestAssessmentHelper(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	data, err := os.ReadFile("lib.go")
	if err != nil || string(data) != "package fixture\n" {
		os.Exit(90)
	}
	_, err = os.Stat("injected/added.go")
	mutated := err == nil
	switch os.Args[3] {
	case "fail":
		os.Exit(1)
	case "write":
		if os.WriteFile("lib.go", []byte("private edit"), 0600) != nil {
			os.Exit(91)
		}
		if mutated && os.Remove("injected/added.go") != nil {
			os.Exit(92)
		}
	case "slow":
		if mutated {
			time.Sleep(30 * time.Second)
		}
	case "detect":
		if mutated {
			_, _ = os.Stdout.WriteString("match")
			os.Exit(1)
		}
	case "hold":
		if os.WriteFile("ready", nil, 0600) != nil {
			os.Exit(93)
		}
		time.Sleep(30 * time.Second)
	}
	os.Exit(0)
}

func TestNativeComposition(t *testing.T) {
	a, o, adapter := fixtureApp(t)
	f := fixtureConfig(t, &o, "fail")
	var warnings []string
	o.Policy.Warn = func(message string) error { warnings = append(warnings, message); return nil }
	if len(warnings) != 0 || adapter.calls != 0 {
		t.Fatal("construction executed a gate")
	}
	for i, locale := range []string{"", "en"} {
		got := a.RunNative(t.Context(), engine.Assessment{Project: &engine.Project{Locale: locale}}, f, o, engine.Publisher{})
		if got.State != domain.StateBaselineFailed || len(got.Baseline) != 1 || got.Target.Metadata["version"] == "" || adapter.calls != i+1 || len(warnings) != i+1 {
			t.Fatalf("result %v err %v baseline %v calls %d warnings %v", got.State, got.Err, got.Baseline, adapter.calls, warnings)
		}
		assertEmpty(t, o.Parent)
	}
	if !strings.Contains(warnings[0], "доверенн") || !strings.Contains(warnings[1], "trusted") {
		t.Fatal(warnings)
	}
	req := engine.Assessment{Project: &engine.Project{}}
	req.Project.Limits.OutputBytes = 1
	got := a.RunNative(t.Context(), req, f, o, engine.Publisher{})
	if got.State != domain.StateFailed || !errors.Is(got.Err, execution.ErrOverflow) || adapter.calls != 2 {
		t.Fatalf("limits: %v %v", got.State, got.Err)
	}
	assertEmpty(t, o.Parent)
	f.dir = o.Parent
	o.Parent = filepath.Join(o.Parent, "subdir")
	got = a.RunNative(t.Context(), req, f, o, engine.Publisher{})
	if got.State != domain.StateFailed {
		t.Fatal("accepted overlapping source")
	}
	assertEmpty(t, f.dir)
}

// TestRunNativeRejectsCachesInsideTheSource proves a writable cache that
// would land inside the assessed source fails the assessment before any
// command runs and before anything is written to the source.
func TestRunNativeRejectsCachesInsideTheSource(t *testing.T) {
	for _, tc := range []struct {
		name string
		set  func(*NativeOptions, string)
	}{
		{"module cache", func(o *NativeOptions, dir string) { o.GoModCache = filepath.Join(dir, "mod") }},
		{"build cache", func(o *NativeOptions, dir string) { o.GoBuildCache = filepath.Join(dir, "build") }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			a, o, adapter := fixtureApp(t)
			source := t.TempDir()
			f := fixtureConfig(t, &o, "clean")
			f.dir = source
			warnings := 0
			o.Policy.Warn = func(string) error { warnings++; return nil }
			tc.set(&o, source)
			got := a.RunNative(t.Context(), engine.Assessment{Project: &engine.Project{Locale: "en"}}, f, o, engine.Publisher{})
			assertEmpty(t, o.Parent)
			entries, err := os.ReadDir(source)
			if got.State != domain.StateFailed || got.Err == nil || adapter.calls != 0 || warnings != 0 || err != nil || len(entries) != 0 {
				t.Fatalf("state = %s (err: %v), gate calls %d, warnings %d, source entries %v %v", got.State, got.Err, adapter.calls, warnings, entries, err)
			}
		})
	}
}

func assertEmpty(t *testing.T, dir string) {
	t.Helper()
	if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
		t.Fatalf("cleanup: %v %v", files, err)
	}
}

func (f fixtureSource) Open(ctx context.Context) (domain.Session, error) {
	snap, err := f.Capture(ctx)
	return domain.Prepared{Snapshot: snap}, err
}

func TestRunStorageLimitPreservesPersistentCaches(t *testing.T) {
	a, o, adapter := fixtureApp(t)
	f := fixtureConfig(t, &o, "detect")
	o.StorageLimit = storage.Margin + (1 << 20)
	for _, dir := range []string{o.GoModCache, o.GoBuildCache} {
		if err := os.WriteFile(filepath.Join(dir, "warm"), []byte("synthetic"), 0600); err != nil {
			t.Fatal(err)
		}
	}
	result := a.RunNative(t.Context(), engine.Assessment{}, f, o, engine.Publisher{})
	if result.State != domain.StateFailed || !errors.Is(result.Err, storage.ErrLimit) || adapter.calls != 0 || len(result.Baseline) > 0 {
		t.Fatalf("unexpected result %v %v", result.State, result.Err)
	}
	for _, dir := range []string{o.GoModCache, o.GoBuildCache} {
		if data, err := fs.ReadFile(os.DirFS(dir), "warm"); err != nil || string(data) != "synthetic" {
			t.Fatal(err)
		}
	}
	assertEmpty(t, o.Parent)
}
