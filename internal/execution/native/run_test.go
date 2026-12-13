//go:build darwin || linux

package native

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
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
