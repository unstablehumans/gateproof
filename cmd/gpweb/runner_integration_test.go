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
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/execution/lease"
	"github.com/unstablehumans/gateproof/internal/execution/native"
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
