//go:build darwin || linux

package native

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/synctest"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
)

func TestCaptureHelper(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	switch os.Args[3] {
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
