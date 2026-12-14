//go:build integration && (darwin || linux)

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/domain"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && (os.Args[1] == "runner" || os.Args[1] == "guard") {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

func nativeFixture(t *testing.T, body string) (backend.Runner, backend.Job, string) {
	t.Helper()
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	script := filepath.Join(t.TempDir(), "gate")
	if err := os.WriteFile(script, []byte("#!/bin/sh\n"+body+"\n"), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("SYNTHETIC_MARKER", "synthetic-private")
	now := time.Now()
	j := backend.Job{ID: "deca0002-4123-4fdb-8f6e-0123456789ab", Target: "go:.", Name: "sample", Started: now, Deadline: now.Add(2 * time.Minute), Explicit: document, Snapshot: domain.Snapshot{Revision: revision, Files: map[string][]byte{"go.mod": []byte("module example.test/sample\n\ngo 1.24\n"), "sample.go": []byte("package sample\n")}}, Commands: []backend.Command{{Program: "go", Path: script, Arguments: []string{"test", "-json", "./..."}}}}
	j.Explicit = strings.Replace(j.Explicit, "adapter: go-test", "adapter: text", 1)
	return runner(dir, goPath), j, dir
}
func TestNative(t *testing.T) {
	for _, test := range []struct {
		name, body string
		want       domain.AssessmentState
	}{
		{"baseline", "echo synthetic-private; exit 1", domain.StateBaselineFailed},
		{"complete", `test -z "$SYNTHETIC_MARKER" && test "$1" = test`, domain.StateCompleted},
	} {
		t.Run(test.name, func(t *testing.T) {
			run, j, dir := nativeFixture(t, test.body)
			warned, progress := false, false
			r, err := run(t.Context(), j, func(u backend.Update) {
				if u.Warning != "" {
					warned = true
				}
				if u.Gate != nil {
					progress = true
					if !warned {
						t.Error("warning missing")
					}
				}
			})
			if err != nil || r == nil || r.State != test.want || len(r.Baseline) != 1 || !progress || r.AssessmentID != j.ID {
				t.Fatalf("%v %+v", err, r)
			}
			if test.want == domain.StateCompleted && (len(r.Scenarios) != 1 || r.Metrics.Evaluated != 1) {
				t.Fatalf("%+v", r.Scenarios)
			}
			if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
				t.Fatal(entries, err)
			}
		})
	}
}
func TestNativeCancel(t *testing.T) {
	run, j, dir := nativeFixture(t, "/bin/sleep 120")
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	r, err := run(ctx, j, func(u backend.Update) {
		if u.State == domain.StateBaseline {
			cancel()
		}
	})
	if err != nil || r == nil || r.State != domain.StateCancelled {
		t.Fatal(r, err)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		t.Fatal(entries, err)
	}
}

func TestParentLoss(t *testing.T) {
	if marker := os.Getenv("GP_TEST_PID_FILE"); marker != "" {
		run, j, dir := nativeFixture(t, `/bin/sleep 120 &
 echo "$$ $! $PPID" > "`+marker+`"
 wait`)
		if err := os.WriteFile(marker+".root", []byte(dir), 0600); err != nil {
			t.Fatal(err)
		}
		_, err := run(t.Context(), j, func(backend.Update) {})
		if err == nil {
			t.Fatal("loss reported success")
		}
		return
	}
	for _, target := range []string{"runner", "server", "interrupt"} {
		t.Run(target, func(t *testing.T) {
			marker := filepath.Join(t.TempDir(), "pids")
			cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestParentLoss$")
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			cmd.Env = append(os.Environ(), "GP_TEST_PID_FILE="+marker)
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = cmd.Process.Kill() }()
			var gate, child, guard int
			until := time.Now().Add(25 * time.Second)
			for gate == 0 || child == 0 {
				raw, _ := os.ReadFile(marker)
				if _, err := fmt.Sscan(string(raw), &gate, &child, &guard); err == nil {
					break
				}
				if time.Now().After(until) {
					t.Fatal("gate not started")
				}
				time.Sleep(20 * time.Millisecond)
			}
			victim := cmd.Process.Pid
			if target == "runner" {
				out, err := exec.CommandContext(t.Context(), "ps", "-o", "ppid=", "-p", strconv.Itoa(guard)).Output()
				if err != nil {
					t.Fatal(err)
				}
				victim, err = strconv.Atoi(strings.TrimSpace(string(out)))
				if err != nil || victim < 2 {
					t.Fatal(err)
				}
				parent, err := exec.CommandContext(t.Context(), "ps", "-o", "ppid=", "-p", strconv.Itoa(victim)).Output()
				if err != nil || strings.TrimSpace(string(parent)) != strconv.Itoa(cmd.Process.Pid) {
					t.Fatal("unexpected hierarchy")
				}
			}
			sig := syscall.SIGKILL
			if target == "interrupt" {
				defer func() {
					if syscall.Kill(gate, 0) == nil {
						_ = syscall.Kill(-gate, syscall.SIGKILL)
					}
				}()
				pg, err := syscall.Getpgid(guard)
				if err != nil {
					t.Fatal(err)
				}
				if pg == victim {
					_ = cmd.Process.Kill()
					_ = cmd.Wait()
					t.Fatal("supervisor shares server group")
				}
				sig = syscall.SIGINT
				victim = -victim
			}
			if err := syscall.Kill(victim, sig); err != nil {
				t.Fatal(err)
			}
			if err := cmd.Wait(); (err == nil) != (target == "runner") {
				t.Fatal(err)
			}
			root, _ := os.ReadFile(marker + ".root")
			for {
				files, err := os.ReadDir(string(root))
				if (os.IsNotExist(err) || err == nil && len(files) == 0) && syscall.Kill(gate, 0) == syscall.ESRCH && syscall.Kill(child, 0) == syscall.ESRCH {
					break
				}
				if time.Now().After(until) {
					t.Fatalf("surviving gate or files %d %d %v", gate, child, files)
				}
				time.Sleep(20 * time.Millisecond)
			}
		})
	}
}

func TestPrivateHandles(t *testing.T) {
	run, j, _ := nativeFixture(t, `for n in 3 4 5; do if test -e /dev/fd/$n; then exit 23; fi; done; exit 1`)
	r, err := run(t.Context(), j, func(backend.Update) {})
	if err != nil || r == nil || len(r.Baseline) != 1 || r.Baseline[0].ExitCode != 1 {
		t.Fatalf("private handles leaked or gate failed %v %+v", err, r)
	}
}

func TestNativeDeadline(t *testing.T) {
	run, j, _ := nativeFixture(t, "/bin/sleep 120")
	j.Deadline = time.Now().Add(2 * time.Second)
	ctx, cancel := context.WithDeadline(t.Context(), j.Deadline)
	defer cancel()
	r, err := run(ctx, j, func(backend.Update) {})
	if err != nil || r == nil || r.State != domain.StateTimeout || r.Err != "timeout" {
		t.Fatalf("timeout lost: %v %.250v", err, r)
	}
}

func TestParentDeadlineCause(t *testing.T) {
	parent, stop := context.WithCancelCause(t.Context())
	ctx, cancel := workerContext(parent, time.Now().Add(time.Hour))
	defer cancel()
	stop(context.DeadlineExceeded)
	<-ctx.Done()
	if !errors.Is(context.Cause(ctx), context.DeadlineExceeded) {
		t.Fatal(context.Cause(ctx))
	}
}

func TestServiceReport(t *testing.T) {
	run, j, dir := nativeFixture(t, "exit 0")
	b, _ := fixture(t, func(ctx context.Context, job backend.Job, publish func(backend.Update)) (*backend.Result, error) {
		job.Commands = j.Commands
		return run(ctx, job, publish)
	})
	b.call("POST", "session", nil, 201)
	input := b.launchInput()
	path := "assessments/" + input["assessment_id"].(string)
	b.call("POST", "assessments", input, 202)
	end := time.Now().Add(2 * time.Minute)
	for {
		status := b.call("GET", path, nil, 200)
		if status["report"] != "pending" {
			if status["state"] != "COMPLETED" || status["report"] != "available" {
				t.Fatal(status)
			}
			break
		}
		if time.Now().After(end) {
			t.Fatal("timeout")
		}
		time.Sleep(50 * time.Millisecond)
	}
	r := b.call("GET", path+"/report", nil, 200)
	if r["assessment_id"] != input["assessment_id"] || r["schema_version"] != float64(2) || !reflect.DeepEqual(r, b.call("GET", path+"/report", nil, 200)) {
		t.Fatal("report mismatch")
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) != 0 {
		t.Fatal("scratch retained")
	}
	b.call("DELETE", "session", nil, 204)
	b.call("GET", path+"/report", nil, 401)
}

func TestAmbientHandle(t *testing.T) {
	if os.Getenv("GP_FD_TEST") == "1" {
		run, j, _ := nativeFixture(t, `test ! -e /dev/fd/9 || exit 23; exit 1`)
		r, err := run(t.Context(), j, func(backend.Update) {})
		if err != nil || r == nil || len(r.Baseline) != 1 || r.Baseline[0].ExitCode != 1 {
			t.Fatal("host handle reached gate", err)
		}
		return
	}
	file, err := os.CreateTemp(t.TempDir(), "synthetic")
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = file.Close() }()
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestAmbientHandle$")
	cmd.ExtraFiles = []*os.File{nil, nil, nil, nil, nil, nil, file}
	cmd.Env = append(os.Environ(), "GP_FD_TEST=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
}
