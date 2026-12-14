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
	gate, err := os.CreateTemp(t.TempDir(), "gate")
	if err != nil {
		t.Fatal(err)
	}
	script := gate.Name()
	if _, err := gate.WriteString("#!/bin/sh\n" + body + "\n"); err != nil {
		_ = gate.Close()
		t.Fatal(err)
	}
	if err := gate.Chmod(0500); err != nil {
		_ = gate.Close()
		t.Fatal(err)
	}
	if err := gate.Close(); err != nil {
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

// TestNativeScenarioConcurrency proves the job's scenario concurrency
// reaches the engine inside the runner child: with a limit of two and a
// slow gate, two scenarios start before the first one completes.
func TestNativeScenarioConcurrency(t *testing.T) {
	run, j, dir := nativeFixture(t, "/bin/sleep 1")
	j.ScenarioConcurrency = 2
	j.Explicit = strings.Replace(j.Explicit, "[CRYPTO-001]", "[CRYPTO-001, CRYPTO-002]", 1)
	var order []string
	r, err := run(t.Context(), j, func(u backend.Update) {
		switch {
		case u.Verdict != "":
			order = append(order, "completed:"+u.Scenario)
		case u.Gate == nil && u.Scenario != "":
			order = append(order, "start:"+u.Scenario)
		}
	})
	if err != nil || r == nil || r.State != domain.StateCompleted {
		t.Fatalf("%v %+v", err, r)
	}
	if len(r.Scenarios) != 2 {
		t.Fatalf("scenarios = %d, want 2", len(r.Scenarios))
	}
	started := 0
	for _, entry := range order {
		if strings.HasPrefix(entry, "completed:") {
			break
		}
		started++
	}
	if started < 2 {
		t.Errorf("scenarios started before the first completion = %d, want at least 2 (order: %v)", started, order)
	}
	if entries, err := os.ReadDir(dir); err != nil || len(entries) > 0 {
		t.Fatal(entries, err)
	}
}

func parentPID(t *testing.T, pid int) int {
	t.Helper()
	if pid < 2 {
		t.Fatal("invalid PID")
	}
	out, err := exec.CommandContext(t.Context(), "/bin/ps", "-axo", "pid=,ppid=").Output()
	if err != nil {
		t.Fatal(err)
	}
	for line := range strings.SplitSeq(string(out), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[0] == strconv.Itoa(pid) {
			parent, err := strconv.Atoi(fields[1])
			if err == nil && parent > 1 {
				return parent
			}
			break
		}
	}
	t.Fatal("invalid parent PID")
	return 0
}

func testDirectory(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	bin, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(bin, filepath.Join(dir, "self")); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestParentLoss(t *testing.T) {
	if os.Getenv("GP_TEST_PID_FILE") == "1" {
		dirPath, err := os.Getwd()
		if err != nil {
			t.Fatal(err)
		}
		marker := strings.ReplaceAll(dirPath, "'", "'\\''")
		run, j, dir := nativeFixture(t, `/bin/sleep 120 &
 echo "$$ $! $PPID" > '`+marker+`/pids'
 wait`)
		if err := os.WriteFile("pids.root", []byte(dir), 0600); err != nil {
			t.Fatal(err)
		}
		_, err = run(t.Context(), j, func(backend.Update) {})
		if err == nil {
			t.Fatal("loss reported success")
		}
		return
	}
	for _, target := range []string{"runner", "server", "interrupt"} {
		t.Run(target, func(t *testing.T) {
			dir := testDirectory(t)
			files, err := os.OpenRoot(dir)
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = files.Close() }()
			cmd := exec.CommandContext(t.Context(), "./self", "-test.run=^TestParentLoss$")
			cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
			cmd.Dir = dir
			cmd.Env = append(os.Environ(), "GP_TEST_PID_FILE=1")
			if err := cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() { _ = cmd.Process.Kill() }()
			var gate, child, guard int
			until := time.Now().Add(25 * time.Second)
			for {
				raw, _ := files.ReadFile("pids")
				if _, err := fmt.Sscan(string(raw), &gate, &child, &guard); err == nil && gate > 1 && child > 1 && guard > 1 {
					break
				}
				if time.Now().After(until) {
					t.Fatal("gate not started")
				}
				time.Sleep(20 * time.Millisecond)
			}
			victim := cmd.Process.Pid
			if target == "runner" {
				victim = parentPID(t, guard)
				if parentPID(t, victim) != cmd.Process.Pid {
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
			root, err := files.ReadFile("pids.root")
			if err != nil || !filepath.IsAbs(string(root)) {
				t.Fatal("missing root marker")
			}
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
	cmd := exec.CommandContext(t.Context(), "./self", "-test.run=^TestAmbientHandle$")
	cmd.Dir = testDirectory(t)
	cmd.ExtraFiles = []*os.File{nil, nil, nil, nil, nil, nil, file}
	cmd.Env = append(os.Environ(), "GP_FD_TEST=1")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(string(out), err)
	}
}
