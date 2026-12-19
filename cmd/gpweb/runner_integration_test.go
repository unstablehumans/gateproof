//go:build integration && (darwin || linux)

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/execution/lease"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/source"
	disk "github.com/unstablehumans/gateproof/internal/storage"
)

func TestMain(m *testing.M) {
	if len(os.Args) > 1 && (os.Args[1] == "runner" || os.Args[1] == "guard") {
		main()
		os.Exit(0)
	}
	os.Exit(m.Run())
}

// Native-only fixtures bypass HTTP admission. Bind the synthetic checkout
// using the same resolver and approved commands before handing it to the child.
func reviewFixture(ctx context.Context, dir string, j *backend.Job) error {
	a, err := app.New()
	if err != nil {
		return err
	}
	cfg, err := config.Read(strings.NewReader(j.Explicit))
	if err != nil {
		return err
	}
	cfg = cfg.Effective(config.Limits{}.RepositoryCeilings(), "")
	if j.Selection != nil {
		cfg.Selection = *j.Selection
	}
	scenarios, err := cfg.Validate(a.Languages(), a.Catalog(), a.Adapters())
	if err != nil {
		return err
	}
	ids := make([]string, len(scenarios))
	for i, sc := range scenarios {
		ids[i] = sc.ID
	}
	w, err := language.OpenWorkspace(dir)
	if err != nil {
		return err
	}
	detected, err := a.EnginePorts(nil, nil, nil, engine.Publisher{}).Detector.Detect(ctx, w)
	if err != nil {
		return err
	}
	r, err := engine.ResolveTarget(ctx, w, a.Languages(), &cfg, detected, j.Target, j.TargetPath)
	if err != nil {
		return err
	}
	defs, err := r.BindGates(&cfg, w, a.Adapters())
	if err != nil {
		return err
	}
	j.Operation, err = j.ExecutionDigest(r, defs, &cfg, ids, a.Catalog().Version())
	return err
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
	checkout := t.TempDir()
	for name, contents := range j.Snapshot.Files {
		if err := os.WriteFile(filepath.Join(checkout, name), contents, 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(ctx context.Context, job backend.Job, publish func(backend.Update)) (*backend.Result, error) {
		parent, err := os.MkdirTemp(dir, "job-")
		if err != nil {
			return nil, err
		}
		defer func() {
			if err := releaseOwned(parent, nil); err != nil {
				t.Error(err)
			}
		}()
		limit := int64(0)
		if job.Budget != nil {
			limit = job.Budget.Ceiling()
		}
		job.Budget, err = disk.New(parent, max(1, job.ScenarioConcurrency), limit)
		if err != nil {
			return nil, err
		}
		ctx = disk.WithBudget(ctx, job.Budget)
		job.Snapshot, err = (source.Local{Dir: checkout, Policy: source.Policy{Include: func(string) bool { return true }}}).Capture(source.WithParent(ctx, parent))
		if err != nil {
			return nil, err
		}
		defer func() { _ = job.Snapshot.Close() }()
		job.Binding, err = source.Binding(ctx, job.Snapshot, job.Scope, job.Explicit)
		if err != nil {
			return nil, err
		}
		if err := reviewFixture(ctx, checkout, &job); err != nil {
			return nil, err
		}
		lease, err := lease.Own(parent)
		if err != nil {
			return nil, err
		}
		defer func() { _ = lease.Close() }()
		return runLeased(ctx, job, parent, goPath, lease, publish)
	}
	return run, j, dir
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
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	var started, ended string
	r, err := run(ctx, j, func(u backend.Update) {
		if u.GateStarted != "" {
			if started != "" || u.Scenario != "" {
				t.Error("unexpected gate start", u)
			}
			started = u.GateStarted
			cancel()
		}
		if u.GateEnded != "" {
			ended = u.GateEnded
		}
	})
	if started == "" || ended != started {
		t.Error("expected baseline command lifecycle", started, ended)
	}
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
	activity := map[string]string{}
	r, err := run(t.Context(), j, func(u backend.Update) {
		switch {
		case u.MutationApplied:
			activity[u.Scenario] += "apply "
		case u.GateStarted != "":
			activity[u.Scenario] += "start "
		case u.GateEnded != "":
			activity[u.Scenario] += "end "
		case u.Gate != nil:
			activity[u.Scenario] += "complete "
		}
		switch {
		case u.Verdict != "":
			order = append(order, "completed:"+u.Scenario)
		case u.Gate == nil && u.Scenario != "" && !u.MutationApplied && u.GateStarted == "" && u.GateEnded == "":
			order = append(order, "start:"+u.Scenario)
		}
	})
	if err != nil || r == nil || r.State != domain.StateCompleted {
		t.Fatalf("%v %+v", err, r)
	}
	if !reflect.DeepEqual(activity, map[string]string{"": "start end complete ", "CRYPTO-001": "apply start end complete ", "CRYPTO-002": "apply start end complete "}) {
		t.Error(activity)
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
	if os.Getenv("GP_TEST_PARTIAL_INPUT") == "1" {
		dir, err := os.MkdirTemp(".", "job-")
		if err != nil {
			t.Fatal(err)
		}
		dir, err = filepath.Abs(dir)
		if err != nil {
			t.Fatal(err)
		}
		lease, err := lease.Own(dir)
		if err != nil {
			t.Fatal(err)
		}
		defer func() { _ = lease.Close() }()
		reader, writer := io.Pipe()
		defer func() { _ = writer.Close() }()
		go func() {
			if _, err := io.WriteString(writer, "{"); err != nil {
				t.Error(err)
			}
			if err := os.WriteFile("pids.root", []byte(dir), 0600); err != nil {
				t.Error(err)
			}
		}()
		if err := native.RunChild(t.Context(), lease, dir, reader, io.Discard); err == nil {
			t.Error("partial runner request succeeded")
		}
		return
	}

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
	t.Run("partial-control-input", func(t *testing.T) {
		dir := testDirectory(t)
		cmd := exec.CommandContext(t.Context(), "./self", "-test.run=^TestParentLoss$")
		cmd.Dir = dir
		cmd.Env = append(os.Environ(), "GP_TEST_PARTIAL_INPUT=1")
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		defer func() { _ = cmd.Process.Kill() }()
		cutoff := time.Now().Add(10 * time.Second)
		var parent string
		for {
			data, _ := os.ReadFile(filepath.Join(dir, "pids.root"))
			parent = string(data)
			if filepath.IsAbs(parent) {
				break
			}
			if time.Now().After(cutoff) {
				t.Fatal("runner did not receive partial input")
			}
			time.Sleep(10 * time.Millisecond)
		}
		if err := cmd.Process.Kill(); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Wait(); err == nil {
			t.Fatal("abrupt exit succeeded")
		}
		for {
			if _, err := os.Lstat(parent); os.IsNotExist(err) {
				break
			}
			if time.Now().After(cutoff) {
				t.Fatal("runner retained orphaned directory after a partial request")
			}
			time.Sleep(10 * time.Millisecond)
		}
	})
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
	j.Deadline = time.Now().Add(6 * time.Second)
	ctx, cancel := context.WithDeadline(t.Context(), j.Deadline)
	defer cancel()
	var timedOut bool
	r, err := run(ctx, j, func(u backend.Update) {
		if u.Gate != nil {
			timedOut = u.Gate.TimedOut
		}
	})
	if !timedOut {
		t.Error("missing gate timeout")
	}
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
		job.Explicit = j.Explicit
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

func TestLeasedGitHandoff(t *testing.T) {
	private := source.Repository{URL: source.FixtureURL, User: "reader", Password: "synthetic-private"}
	testGitHandoff(t, private, false)
	testGitHandoff(t, private, true)
	testGitHandoff(t, source.Repository{URL: source.FixtureURL}, true)
}
func testGitHandoff(t *testing.T, private source.Repository, scoped bool) {
	const size = 16 << 20
	ts, commit := privateGitWithPayload(t, private, size)
	for _, tamper := range []bool{false, true} {
		t.Run(strconv.FormatBool(tamper), func(t *testing.T) {
			body := fmt.Sprintf(`test -z "$SYNTHETIC_MARKER" && test "$(/usr/bin/wc -c < synthetic.dat)" -eq %d && /usr/bin/grep -qx 'package sample' sample.go`, size)
			if scoped {
				body = "test ! -e synthetic.dat && test -f go.mod && test -f sample.go"
			}
			_, fixtureJob, _ := nativeFixture(t, body)
			if scoped {
				fixtureJob.Explicit += "source: {include: [sample.go, go.mod]}\n"
			}
			goPath, err := exec.LookPath("go")
			if err != nil {
				t.Fatal(err)
			}
			a, err := app.New()
			if err != nil {
				t.Fatal(err)
			}
			root := t.TempDir()
			assertEmpty := func() {
				t.Helper()
				if entries, err := os.ReadDir(root); err != nil || len(entries) != 0 {
					t.Fatalf("unexpected retained storage: %v %v", entries, err)
				}
			}
			run := runner(goPath)
			var opens atomic.Int32
			api := backend.New(backend.Options{
				Origin: origin, Root: root, TTL: time.Minute, Workers: 1, Pending: 1,
				Repositories: []source.Repository{private}, Commands: fixtureJob.Commands,
				Translator: a.Translator(), Ports: a.EnginePorts(nil, nil, nil, engine.Publisher{}),
				Open: func(ctx context.Context, repo source.Repository, ref string) (domain.Session, error) {
					if opens.Add(1) > 1 && ref != commit {
						t.Error("resolved branch again")
					}
					return source.OpenFixture(ctx, ts, repo, ref)
				},
				Run: func(ctx context.Context, job backend.Job, publish func(backend.Update)) (*backend.Result, error) {
					if scoped {
						var files []string
						err := job.Snapshot.Walk(ctx, func(name string, _ int64, r io.Reader) error {
							files = append(files, name)
							_, err := io.Copy(io.Discard, r)
							return err
						})
						if err != nil || !reflect.DeepEqual(files, []string{"go.mod", "sample.go"}) {
							t.Error("wrong scoped snapshot")
						}
					}
					if scoped && tamper {
						job.Explicit += "# changed\n"
					} else if tamper {
						if err := os.WriteFile(filepath.Join(job.Parent(), "snapshot", "manifest"), []byte("tampered"), 0600); err != nil {
							t.Error(err)
							return nil, err
						}
					}
					return run(ctx, job, publish)
				},
			})
			defer api.Close()
			b := &browser{t: t, h: api}
			b.call("POST", "session", nil, 201)
			inspected := b.call("POST", "projects/inspect", object{"url": private.URL, "ref": "refs/heads/main"}, 200)
			if inspected["revision"] != commit {
				t.Fatalf("inspected revision: %v", inspected)
			}
			assertEmpty()
			setup := object{"url": private.URL, "revision": commit, "target_id": fixtureJob.Target, "config": object{"source": "explicit", "yaml": fixtureJob.Explicit}}
			review := b.call("POST", "config/validate", setup, 200)
			assertEmpty()
			req := object{"assessment_id": review["assessment_id"], "setup": setup, "catalog_version": review["catalog_version"], "native_acknowledged": true}
			b.call("POST", "assessments", req, 202)
			b.call("POST", "assessments", req, 200)
			path := "assessments/" + review["assessment_id"].(string)
			var status object
			for deadline := time.Now().Add(time.Minute); ; time.Sleep(20 * time.Millisecond) {
				status = b.call("GET", path, nil, 200)
				if status["report"] != "pending" {
					break
				}
				if time.Now().After(deadline) {
					t.Fatal("run did not reach a terminal state")
				}
			}
			assertEmpty()
			if opens.Load() != 3 {
				t.Fatalf("expected one acquisition each for inspection, review and launch, got %d", opens.Load())
			}
			if tamper {
				if status["state"] != "FAILED" || status["report"] != "unavailable" {
					t.Fatal(status)
				}
				return
			}
			r := b.call("GET", path+"/report", nil, 200)
			if status["state"] != "COMPLETED" || status["report"] != "available" || r["project"].(map[string]any)["revision"] != commit {
				t.Fatalf("reviewed project did not complete: %v %v", status, r["project"])
			}
		})
	}
}

func TestRunnerInsufficientCacheAllowance(t *testing.T) {
	run, j, dir := nativeFixture(t, "exit 0")
	j.Budget, _ = disk.New(dir, 1, 200<<20)
	r, err := run(t.Context(), j, func(backend.Update) { t.Error("runner started before reservation") })
	if !errors.Is(err, disk.ErrLimit) || r != nil {
		t.Fatalf("expected resource refusal, got %v %v", r, err)
	}
	if entries, e := os.ReadDir(dir); e != nil || len(entries) > 0 {
		t.Fatal(entries, e)
	}
}

func TestRunnerRejectsMalformedStorageBeforeSetup(t *testing.T) {
	dir := t.TempDir()
	pin, err := lease.Own(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = pin.Close() }()
	data, err := json.Marshal(request{Job: backend.Job{Deadline: time.Now().Add(time.Minute)}, Storage: disk.Handoff{Ceiling: disk.Maximum + 1, Slots: 1, Margin: disk.Margin}})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err = native.RunChild(t.Context(), pin, dir, bytes.NewReader(data), &out); err != nil {
		t.Fatal(err)
	}
	var reply message
	if err = json.Unmarshal(out.Bytes(), &reply); err != nil || reply.Failure != "storage" || reply.Result != nil {
		t.Fatal(err, reply)
	}
	if _, err = os.Stat(filepath.Join(dir, "work")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("runner created work before checking handoff", err)
	}
}

func TestRunnerCacheGrowth(t *testing.T) {
	run, j, dir := nativeFixture(t, `test -n "$GOCACHE" || exit 71
 /bin/dd if=/dev/zero of="$GOCACHE/generated" bs=1048576 count=265 2>/dev/null || exit 72`)
	b, err := disk.New(dir, 1, 388<<20)
	if err != nil {
		t.Fatal(err)
	}
	j.Budget = b
	result, err := run(t.Context(), j, func(backend.Update) {})
	if err != nil || result == nil || result.State != domain.StateFailed || !result.Incomplete || len(result.Baseline) != 1 || len(result.Scenarios) != 0 {
		t.Fatalf("expected operational failure after cache growth, got %v %+v", err, result)
	}
	if entries, e := os.ReadDir(dir); e != nil || len(entries) > 0 {
		t.Fatal(entries, e)
	}
}

func TestRestartReclaimsAbandonedBudget(t *testing.T) {
	t.Setenv("TMPDIR", t.TempDir())
	dir, lock, err := storage(8083)
	if err != nil {
		t.Fatal(err)
	}
	abandoned, err := os.MkdirTemp(dir, "job-")
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(filepath.Join(abandoned, "work"), 0700); err != nil {
		t.Fatal(err)
	}
	if err = lock.Close(); err != nil {
		t.Fatal(err)
	}
	_, lock, err = storage(8083)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = lock.Close() }()
	if _, err = os.Stat(abandoned); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("abandoned data survived startup", err)
	}
}

func TestConfiguredServiceReviewAndLaunch(t *testing.T) {
	const service = `version: 1
targets:
  - id: api
    language: go
    path: service1
    gates:
      - name: tests
        executable: go
        args: [test, -json, ./...]
        adapter: go-test
        findings: stdout
        timeout: 1m
        success: {exit_codes: [0]}
        blocking: {exit_codes: [1]}
selection: {profile: custom, include: {ids: [CRYPTO-001]}}
`
	t.Setenv("SYNTHETIC_MARKER", "synthetic-private")
	repo := source.Repository{URL: source.FixtureURL}
	ts, commit := gitWithFiles(t, repo, 0, map[string]string{
		".gateproof.yaml":     service,
		"go.mod":              "module example.test/platform\n\ngo 1.24\n",
		"service1/cmd/api.go": "package api\n",
		"service1/cmd/api_test.go": `package api

import (
    "os"
    "testing"
)

func TestEnvironment(t *testing.T) {
    if os.Getenv("SYNTHETIC_MARKER") != "" {
        t.Fatal("inherited server environment")
    }
}
`,
		"service2/broken.go":      "package sibling\nvar _ = missing\n",
		"tools/tool2/go.mod":      "module example.test/tool\n\ngo 1.24\n",
		"tools/tool2/cmd/main.go": "package main\nfunc main() {}\n",
	})
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	var opens atomic.Int32
	api := backend.New(backend.Options{
		Origin: origin, Root: root, TTL: time.Minute, Workers: 1, Pending: 1,
		Repositories: []source.Repository{repo},
		Commands:     []backend.Command{{Program: "go", Path: goPath, Arguments: []string{"test", "-json", "./..."}}},
		Translator:   a.Translator(), Ports: a.EnginePorts(nil, nil, nil, engine.Publisher{}),
		Open: func(ctx context.Context, r source.Repository, ref string) (domain.Session, error) {
			if opens.Add(1) > 1 && ref != commit {
				t.Error("not pinned")
			}
			return source.OpenFixture(ctx, ts, r, ref)
		},
		Run: runner(goPath),
	})
	defer api.Close()
	b := &browser{t: t, h: api, root: root}
	b.call("POST", "session", nil, 201)
	inspection := b.call("POST", "projects/inspect", object{"url": repo.URL, "ref": "refs/heads/main"}, 200)
	if inspection["revision"] != commit || len(inspection["targets"].([]any)) != 2 {
		t.Fatal(inspection)
	}
	input := object{"url": repo.URL, "revision": commit}
	repository := object{"source": "repository"}
	explicit := object{"source": "explicit", "yaml": service + "source: {include: [go.mod, service1]}\n"}
	for _, cfg := range []object{repository, explicit} {
		input["config"] = cfg
		input["target_id"] = "go:."
		if failure := b.call("POST", "config/validate", input, 422); failure["code"] != "AMBIGUOUS_TARGET" {
			t.Fatal(failure)
		}
		delete(input, "target_id")
		discovery := b.call("POST", "config/validate", input, 200)
		if discovery["assessment_id"] != nil || !reflect.DeepEqual(discovery["targets"], []any{object{"id": "api", "language": "go", "path": "service1"}}) {
			t.Fatal(discovery)
		}
		input["target_id"] = "api"
		review := b.call("POST", "config/validate", input, 200)
		if review["assessment_id"] == nil || !reflect.DeepEqual(review["gate_names"], []any{"tests"}) {
			t.Fatal(review)
		}
	}
	input["config"] = repository
	review := b.call("POST", "config/validate", input, 200)
	req := object{"assessment_id": review["assessment_id"], "catalog_version": review["catalog_version"], "native_acknowledged": true, "setup": input}
	input["config"] = object{"source": "explicit", "yaml": strings.Replace(service, "path: service1", "path: tools/tool2/cmd", 1) + "source: {exclude: [tools/tool2/go.mod]}\n"}
	for _, failure := range []object{b.call("POST", "config/validate", input, 422), b.call("POST", "assessments", req, 422)} {
		if failure["code"] != "INVALID_CONFIG" || failure["assessment_id"] != nil || strings.Contains(fmt.Sprint(failure), "tools") || strings.Contains(fmt.Sprint(failure), root) {
			t.Fatal(failure)
		}
	}
	input["config"] = explicit
	b.call("POST", "assessments", req, 409)
	b.storageCount(0)
	input["config"] = repository
	before := opens.Load()
	b.call("POST", "assessments", req, 202)
	path := "assessments/" + review["assessment_id"].(string)
	for deadline := time.Now().Add(2 * time.Minute); ; time.Sleep(20 * time.Millisecond) {
		status := b.call("GET", path, nil, 200)
		if status["report"] == "available" {
			break
		}
		if status["report"] != "pending" || time.Now().After(deadline) {
			t.Fatal(status)
		}
	}
	r := b.call("GET", path+"/report", nil, 200)
	target := r["target"].(object)
	gates := r["selection"].(object)["gates"].([]any)
	if opens.Load() != before+1 || r["state"] != "COMPLETED" || r["project"].(object)["revision"] != commit || r["metrics"].(object)["evaluated"] != float64(1) {
		t.Fatal(r["state"], r["project"], r["metrics"], opens.Load())
	}
	if target["id"] != "api" || target["path"] != "service1" || target["metadata"].(object)["module"] != "example.test/platform" || strings.Contains(fmt.Sprint(r), "project_root") {
		t.Fatal(target)
	}
	if len(gates) != 1 || gates[0].(object)["scope"] != "service1" || gates[0].(object)["name"] != "tests" {
		t.Fatal(gates)
	}
	t.Logf("revision=%s state=%v target=%v gates=%v evaluated=%v", commit, r["state"], target, gates, r["metrics"].(object)["evaluated"])
	b.storageCount(0)
}

func TestCustomDirectoryLaunch(t *testing.T) {
	repo := source.Repository{URL: source.FixtureURL}
	ts, commit := gitWithFiles(t, repo, 0, map[string]string{
		".gateproof.yaml":     strings.Replace(document, "gates:", "target_gates:", 1),
		"go.mod":              "module example.test/sample\n\ngo 1.24\n",
		"service1/cmd/api.go": "package api\n",
		"service2/broken.go":  "package sibling\nvar _ = missing\n",
	})
	goPath, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	a, err := app.New()
	if err != nil {
		t.Fatal(err)
	}
	root := t.TempDir()
	var opens atomic.Int32
	api := backend.New(backend.Options{
		Origin: origin, Root: root, TTL: time.Minute, Workers: 1, Pending: 1,
		Repositories: []source.Repository{repo},
		Commands:     []backend.Command{{Program: "go", Path: goPath, Arguments: []string{"test", "-json", "./..."}}},
		Translator:   a.Translator(), Ports: a.EnginePorts(nil, nil, nil, engine.Publisher{}),
		Open: func(ctx context.Context, r source.Repository, ref string) (domain.Session, error) {
			opens.Add(1)
			if ref != commit {
				t.Error("wrong revision")
			}
			return source.OpenFixture(ctx, ts, r, ref)
		},
		Run: func(ctx context.Context, j backend.Job, publish func(backend.Update)) (*backend.Result, error) {
			if j.TargetPath == "." {
				// Same resolved target and gates, different selector.
				j.TargetPath, j.Target = "", "go:."
				return runner(goPath)(ctx, j, func(u backend.Update) {
					if u.Warning != "" || u.Gate != nil {
						t.Error("native work on changed selector")
					}
					publish(u)
				})
			}
			return runner(goPath)(ctx, j, publish)
		},
	})
	defer api.Close()
	b := &browser{t: t, h: api, root: root}
	b.call("POST", "session", nil, 201)
	for _, dir := range []string{".", "service1/cmd"} {
		input := object{"url": repo.URL, "revision": commit, "config": object{"source": "repository"}, "target_preview": true, "target_path": dir}
		review := b.call("POST", "config/validate", input, 200)
		req := object{"assessment_id": review["assessment_id"], "catalog_version": review["catalog_version"], "native_acknowledged": true, "setup": input}
		before := opens.Load()
		b.call("POST", "assessments", req, 202)
		b.call("POST", "assessments", req, 200)
		path := "assessments/" + review["assessment_id"].(string)
		other := &browser{t: t, h: api}
		other.call("POST", "session", nil, 201)
		other.call("GET", path, nil, 404)
		for deadline := time.Now().Add(2 * time.Minute); ; time.Sleep(20 * time.Millisecond) {
			status := b.call("GET", path, nil, 200)
			if status["report"] != "pending" {
				if dir == "." && status["state"] != "FAILED" {
					t.Fatal(status)
				}
				break
			}
			if time.Now().After(deadline) {
				t.Fatal(status)
			}
		}
		if opens.Load() != before+1 {
			t.Fatal("unexpected recapture")
		}
		b.storageCount(0)
		if dir == "." {
			continue
		}
		r := b.call("GET", path+"/report", nil, 200)
		if r["state"] != "COMPLETED" || r["target"].(object)["id"] != "custom:go:"+dir || r["selection"].(object)["gates"].([]any)[0].(object)["scope"] != dir || r["metrics"].(object)["evaluated"] != float64(1) {
			t.Fatal(r["state"], r["target"], r["metrics"])
		}
		t.Logf("revision=%s preview=%v state=%v evaluated=%v", commit, review["target_preview"], r["state"], r["metrics"].(object)["evaluated"])
		checkCLIScan(t, ts, commit, dir, r)
	}
}
