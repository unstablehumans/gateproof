//go:build darwin || linux

package native

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/storage"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

func TestCaptureHelper(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	switch os.Args[3] {
	case "grow":
		f, err := os.Create("generated")
		if err != nil {
			os.Exit(90)
		}
		chunk := []byte(strings.Repeat("x", 1<<20))
		for range 68 {
			if _, err = f.Write(chunk); err != nil {
				os.Exit(91)
			}
		}
		if f.Close() != nil {
			os.Exit(92)
		}
		time.Sleep(30 * time.Second)
	case "repair":
		marker, err := os.ReadFile("extra/added")
		if err != nil || string(marker) != "mutation" {
			os.Exit(80)
		}
		if err := os.WriteFile("go.mod", []byte("temporary rewrite"), 0600); err != nil {
			os.Exit(81)
		}
		if err := os.WriteFile("go.sum", []byte("temporary checksum"), 0600); err != nil {
			os.Exit(82)
		}
		if cache := os.Getenv("GOCACHE"); cache != "" {
			if err := os.WriteFile(filepath.Join(cache, "marker"), []byte("cache write"), 0600); err != nil { //nolint:gosec // synthetic authorized cache path
				os.Exit(83)
			}
		}
		os.Exit(0)
	case "exact":
		_, _ = os.Stdout.Write([]byte{0, 0xff, 'a'})
		_, _ = os.Stderr.WriteString("three")
		os.Exit(3)
	case "flood":
		go func() {
			for {
				_, _ = os.Stdout.WriteString(strings.Repeat("a", 4096))
			}
		}()
		for {
			_, _ = os.Stderr.WriteString(strings.Repeat("b", 4096))
		}
	case "sleep":
		time.Sleep(30 * time.Second)
	case "readonly":
		// Emulate the Go module cache layout: directories become
		// read-only once modules are extracted into them.
		home := os.Getenv("HOME")
		cache := filepath.Join(home, "go", "pkg", "mod", "cache", "download", "example.io", "x", "@v")
		dirs := []string{
			filepath.Join(home, "go", "pkg", "mod"),
			filepath.Join(home, "go", "pkg", "mod", "cache"),
			filepath.Join(home, "go", "pkg", "mod", "cache", "download"),
			filepath.Join(home, "go", "pkg", "mod", "cache", "download", "example.io"),
			cache,
		}
		for _, dir := range dirs {
			if err := os.MkdirAll(dir, 0o700); err != nil { //nolint:gosec // G703: test-controlled fixture path
				os.Exit(91)
			}
		}
		for _, dir := range dirs {
			if err := os.Chmod(dir, 0o555); err != nil { //nolint:gosec // G302: the module cache layout is read-only
				os.Exit(92)
			}
		}
		if err := os.WriteFile(filepath.Join(cache, "x.zip"), []byte("payload"), 0o444); err != nil { //nolint:gosec // G306: module cache files are read-only
			os.Exit(93)
		}
		os.Exit(0)
	}
}

func captureFixture(t *testing.T, mode string) (*Executor, execution.Request) {
	t.Helper()
	e, r := helperRequest(t, mode)
	r.Arguments[0] = "-test.run=^TestCaptureHelper$"
	e.Policy.Commands[0].Arguments = r.Arguments
	return e, r
}

func TestCombinedCapture(t *testing.T) {
	e, r := captureFixture(t, "exact")
	r.OutputBytes = 8
	got := e.Run(t.Context(), r)
	if got.Err != nil || got.Stdout != "\x00\xffa" || got.Stderr != "three" || got.ExitCode != 3 || got.Version != "v1" || got.Duration <= 0 {
		t.Fatalf("capture: %+v", got)
	}
	r.OutputBytes = 7
	got = e.Run(t.Context(), r)
	if !errors.Is(got.Err, execution.ErrOverflow) || len(got.Stdout)+len(got.Stderr) != 7 {
		t.Fatalf("over: %+v", got)
	}
	e, r = captureFixture(t, "flood")
	got = e.Run(t.Context(), r)
	if !errors.Is(got.Err, execution.ErrOverflow) || len(got.Stdout)+len(got.Stderr) != 4096 {
		t.Fatalf("concurrent overflow: %v", got.Err)
	}
	files, err := os.ReadDir(e.Scratch)
	if err != nil || len(files) != 0 {
		t.Fatal("scratch leaked")
	}
}
func TestRunRemovesReadOnlyModuleCache(t *testing.T) {
	e, r := captureFixture(t, "readonly")
	got := e.Run(t.Context(), r)
	if errors.Is(got.Err, execution.ErrCleanup) {
		t.Fatalf("run reported a cleanup failure: %v", got.Err)
	}
	files, err := os.ReadDir(e.Scratch)
	if err != nil || len(files) != 0 {
		t.Fatal("scratch leaked after removing a read-only module cache tree")
	}
}

func TestRunDeliversGateEnvironment(t *testing.T) {
	e, r := helperRequest(t, "environ")
	e.GateEnvironment = map[string]string{"GOMODCACHE": "/synthetic/mod", "GOPROXY": "off"}
	got := e.Run(t.Context(), r)
	if got.Err != nil || got.ExitCode != 0 {
		t.Fatalf("run: %+v", got)
	}
	var environ []string
	if err := json.Unmarshal([]byte(got.Stdout), &environ); err != nil {
		t.Fatal(err)
	}
	tool, err := filepath.EvalSymlinks(e.Policy.Commands[0].Path)
	if err != nil {
		t.Fatal(err)
	}
	values := map[string]string{}
	for _, entry := range environ {
		key, value, _ := strings.Cut(entry, "=")
		values[key] = value
	}
	// Six private variables plus the two composition-supplied values.
	if len(values) != 8 || values["GOMODCACHE"] != "/synthetic/mod" || values["GOPROXY"] != "off" ||
		values["LANG"] != "C" || values["LC_ALL"] != "C" || values["PATH"] != filepath.Dir(tool) {
		t.Fatalf("gate environment = %q", environ)
	}
	for key, name := range map[string]string{"HOME": "home", "TMPDIR": "tmp", "XDG_CACHE_HOME": "cache"} {
		sep := string(os.PathSeparator)
		if dir := values[key]; !strings.HasPrefix(dir, e.Scratch+sep) || !strings.HasSuffix(dir, sep+name) {
			t.Fatalf("%s = %q, want a private directory under the scratch root", key, dir)
		}
	}
}

// TestRunRejectsGateRequestEnvironment pins the existing rule: a gate
// request never carries environment values.
func TestRunRejectsGateRequestEnvironment(t *testing.T) {
	e, r := helperRequest(t, "environ")
	r.Env = map[string]string{"GOMODCACHE": "/synthetic/mod"}
	if got := e.Run(t.Context(), r); got.Err != execution.ErrDenied || got.ExitCode != -1 || got.Stdout != "" {
		t.Fatalf("run = %+v, want ErrDenied before a process starts", got)
	}
}

func TestRunRejectsUnsafeGateEnvironment(t *testing.T) {
	e, r := helperRequest(t, "environ")
	e.GateEnvironment = map[string]string{"HOME": "synthetic"}
	if got := e.Run(t.Context(), r); got.Err != execution.ErrDenied || got.ExitCode != -1 || got.Stdout != "" {
		t.Fatalf("run = %+v, want ErrDenied before a process starts", got)
	}
}

func TestInvocationLimits(t *testing.T) {
	e, r := captureFixture(t, "sleep")
	r.Timeout = 100 * time.Millisecond
	if got := e.Run(t.Context(), r); !errors.Is(got.Err, execution.ErrTimeout) {
		t.Fatalf("gate: %v", got.Err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Millisecond)
	defer cancel()
	if got := e.Run(ctx, r); !errors.Is(got.Err, context.DeadlineExceeded) {
		t.Fatalf("assessment: %v", got.Err)
	}
	r.OutputBytes = 0
	if got := e.Run(t.Context(), r); !errors.Is(got.Err, execution.ErrDenied) {
		t.Fatal(got.Err)
	}
}

func TestSafeInterruptionDiagnostics(t *testing.T) {
	const marker = "synthetic-private-value"
	t.Setenv("HOST_TOKEN", marker)
	e, r := captureFixture(t, "exact")
	e.Policy.Commands[0].Arguments = append(e.Policy.Commands[0].Arguments, marker)
	r.Arguments = e.Policy.Commands[0].Arguments
	var log strings.Builder
	e.Policy.Warn = func(message string) error { log.WriteString(message); return nil }
	ctx, cancel := context.WithCancelCause(t.Context())
	cancel(errors.New(marker))
	got := e.Run(ctx, r)
	if !errors.Is(got.Err, context.Canceled) || strings.Contains(got.Err.Error(), marker) {
		t.Fatalf("unsafe cause: %v", got.Err)
	}
	r.OutputBytes = 1
	got = e.Run(t.Context(), r)
	if !errors.Is(got.Err, execution.ErrOverflow) || strings.Contains(got.Err.Error(), marker) || strings.Contains(log.String(), marker) || strings.Contains(log.String(), "three") {
		t.Fatal("diagnostics include private data")
	}
}

func TestShutdownFailureIsBounded(t *testing.T) {
	// Simulate a process group that outlives the cleanup deadline.
	if err := verifyShutdown(syscall.Getpgrp(), time.Now().Add(-time.Second), nil); err != execution.ErrCleanup {
		t.Fatal("still-live group reported stopped")
	}
}

func TestCleanupSharesDeadlineAcrossScratchAndCopy(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		parent, cancel := context.WithCancel(t.Context())
		cancel()
		start := time.Now()
		ctx, stop := execution.CleanupContext(parent)
		defer stop()
		released := false
		unblock := make(chan struct{})
		defer close(unblock)
		err := cleanupInvocation(ctx, func() error { <-unblock; return nil }, func(ctx context.Context) error {
			released = true
			deadline, ok := ctx.Deadline()
			if !ok || deadline.Sub(start) != execution.CleanupWindow || ctx.Err() != nil {
				t.Error("wrong cleanup context")
			}
			time.Sleep(time.Second)
			return nil
		})
		if !released || !errors.Is(err, execution.ErrCleanupTimeout) || time.Since(start) != execution.CleanupWindow {
			t.Fatalf("cleanup took %v, err %v, released %t", time.Since(start), err, released)
		}
	})
}

func TestInternalCommandDiscardsManifestRepairs(t *testing.T) {
	e, r := captureFixture(t, "repair")
	r.Internal = true
	e.Policy.Commands[0].Internal = true
	e.Timeout = r.Timeout
	e.OutputBytes = r.OutputBytes
	parent := t.TempDir()
	manager, err := workspace.New(parent, r.Workspace.Root())
	if err != nil {
		t.Fatal(err)
	}
	e.Workspaces = manager
	budget, err := storage.New(parent, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	manager.Bind(budget)
	r.Workspace, err = manager.Create(t.Context(), map[string][]byte{"go.mod": []byte("original"), "extra/added": []byte("mutation")})
	if err != nil {
		t.Fatal(err)
	}
	issued := r.Workspace.Root()
	cache := t.TempDir()
	r.Env = map[string]string{"GOCACHE": cache}
	out := e.Run(t.Context(), r)
	if out.Err != nil || out.ExitCode != 0 {
		t.Fatal(out)
	}
	for path, want := range map[string]string{"go.mod": "original", "extra/added": "mutation"} {
		if bytes, err := r.Workspace.ReadFile(path); err != nil || string(bytes) != want {
			t.Fatalf("caller input %q: %q, %v", path, bytes, err)
		}
	}
	if exists, err := r.Workspace.Exists("go.sum"); err != nil || exists {
		t.Fatalf("tool output leaked into caller: %v, %v", exists, err)
	}
	if got, err := os.ReadFile(filepath.Join(cache, "marker")); err != nil || string(got) != "cache write" { //nolint:gosec // cache is a fresh test-owned directory
		t.Fatalf("authorized cache output: %q, %v", got, err)
	}
	if issued == r.Workspace.Root() {
		t.Fatal("command generation was reused")
	}
	if err = manager.Close(); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
		t.Fatalf("internal copy remains: %v %v", entries, err)
	}
}

func TestInternalCommandDoesNotStartAfterUnsafeCopy(t *testing.T) {
	e, r := captureFixture(t, "repair")
	r.Internal = true
	e.Policy.Commands[0].Internal = true
	e.Timeout = r.Timeout
	e.OutputBytes = r.OutputBytes
	parent := t.TempDir()
	manager, err := workspace.New(parent, r.Workspace.Root())
	if err != nil {
		t.Fatal(err)
	}
	e.Workspaces = manager
	budget, err := storage.New(parent, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	manager.Bind(budget)
	r.Workspace, err = manager.Create(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink("missing", filepath.Join(r.Workspace.Root(), "unsafe")); err != nil {
		t.Fatal(err)
	}
	started := false
	e.PrepareHome = func(string) error {
		started = true
		return nil
	}
	out := e.Run(t.Context(), r)
	if !errors.Is(out.Err, execution.ErrStart) || started {
		t.Fatalf("unsafe copy reached startup: %v, %t", out, started)
	}
	if err = manager.Close(); err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(parent); err != nil || len(entries) != 0 {
		t.Fatalf("internal copy remains: %v %v", entries, err)
	}
}

func TestCommandOverrunStopsBeforeDisposal(t *testing.T) {
	e, r := captureFixture(t, "grow")
	b, err := storage.New(e.Scratch, 1, storage.Margin+storage.Growth+(1<<20))
	if err != nil {
		t.Fatal(err)
	}
	ctx := storage.WithBudget(t.Context(), b)
	m, root, err := workspace.NewBoundAssessment(e.Scratch, "", b)
	if err != nil {
		t.Fatal(err)
	}
	e.Workspaces, e.Scratch = m, root
	r.Workspace, err = m.Create(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}
	got := e.Run(ctx, r)
	if !errors.Is(got.Err, storage.ErrLimit) || errors.Is(got.Err, execution.ErrTimeout) {
		t.Fatalf("expected early storage stop, got %v", got.Err)
	}
	if err = m.Release(ctx, r.Workspace); err != nil {
		t.Fatal(err)
	}
	if _, err = m.Create(ctx, nil); !errors.Is(err, storage.ErrLimit) {
		t.Fatal(err)
	}
	if err = m.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCommandActivity(t *testing.T) {
	e, r := captureFixture(t, "sleep")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	var calls []bool
	r.Observe = func(active bool) {
		calls = append(calls, active)
		if active {
			cancel()
		}
	}
	out := e.Run(ctx, r)
	if !errors.Is(out.Err, context.Canceled) || len(calls) != 2 || !calls[0] || calls[1] {
		t.Fatal(out, calls)
	}
	e.Policy.Trusted = false
	if o := e.Run(t.Context(), r); !errors.Is(o.Err, execution.ErrDenied) || len(calls) != 2 {
		t.Fatal(o, calls)
	}
	e.Policy.Trusted = true
	e.Policy.Commands[0].Path = filepath.Join(t.TempDir(), "missing")
	if o := e.Run(t.Context(), r); !errors.Is(o.Err, execution.ErrStart) || len(calls) != 2 {
		t.Fatal(o, calls)
	}
}
