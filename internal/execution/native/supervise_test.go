//go:build darwin || linux

package native

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"syscall"
	"testing"
	"time"
)

// This controlled fixture leaves a child holding both inherited pipes.
func TestGroupHelper(t *testing.T) {
	if len(os.Args) < 4 || os.Args[2] != "--" {
		return
	}
	if os.Args[3] == "sleep" {
		if err := os.WriteFile("pid", []byte(strconv.Itoa(os.Getpid())), 0600); err != nil {
			t.Fatal(err)
		}
		time.Sleep(30 * time.Second)
		return
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestGroupHelper$", "--", "sleep") //nolint:gosec // current test binary
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 500; i++ {
		if _, err := os.Stat("pid"); err == nil {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if os.Args[3] == "exit" {
		os.Exit(0)
	}
	time.Sleep(30 * time.Second)
}

func TestSuperviseGroup(t *testing.T) {
	for _, mode := range []string{"exit", "cancel", "deadline", "before"} {
		t.Run(mode, func(t *testing.T) {
			ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
			defer cancel()
			if mode == "deadline" {
				var stop context.CancelFunc
				ctx, stop = context.WithTimeout(ctx, 2*time.Second)
				defer stop()
			}
			if mode == "before" {
				cancel()
			}
			e, r := helperRequest(t, mode)
			r.Arguments[0] = "-test.run=^TestGroupHelper$"
			cmd, err := command(ctx, r, e.Policy.Commands[0], e.Scratch, nil)
			if err != nil {
				t.Fatal(err)
			}
			pidfile := filepath.Join(r.Workspace.Root(), "pid")
			if mode == "cancel" {
				go func() {
					for ctx.Err() == nil {
						if _, err := os.Stat(pidfile); err == nil {
							cancel()
							return
						}
						time.Sleep(10 * time.Millisecond)
					}
				}()
			}
			start := time.Now()
			code, err := supervise(ctx, cmd, io.Discard, io.Discard, nil)
			if time.Since(start) > 8*time.Second {
				t.Fatal("unbounded cleanup")
			}
			switch mode {
			case "before":
				if cmd.Process != nil || !errors.Is(err, context.Canceled) {
					t.Fatalf("started cancelled process: %v", err)
				}
				return
			case "cancel":
				if !errors.Is(err, context.Canceled) {
					t.Fatalf("cancel: %v", err)
				}
			case "deadline":
				if !errors.Is(err, context.DeadlineExceeded) {
					t.Fatalf("deadline: %v", err)
				}
			case "exit":
				if err != nil || code != 0 {
					t.Fatalf("exit: %d %v", code, err)
				}
			}
			data, err := os.ReadFile(pidfile) //nolint:gosec // test fixture
			if err != nil {
				t.Fatal(err)
			}
			pid, err := strconv.Atoi(string(data))
			if err != nil || pid <= 0 {
				t.Fatalf("child pid %q", data)
			}
			if err := syscall.Kill(pid, 0); !errors.Is(err, syscall.ESRCH) {
				t.Fatalf("child %d still present: %v", pid, err)
			}
		})
	}
}
