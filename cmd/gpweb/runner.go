//go:build darwin || linux

package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/backend"
	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/engine"
	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/execution/lease"
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/report"
	"github.com/unstablehumans/gateproof/internal/source"
	disk "github.com/unstablehumans/gateproof/internal/storage"
)

const maxInput = 16 << 20
const maxRunnerOutput = 72 << 20

type request struct {
	Storage disk.Handoff
	Job     backend.Job
	Capture source.Descriptor
	GoPath  string
}
type message struct {
	Update  *backend.Update `json:",omitempty"`
	Result  *report.Report  `json:",omitempty"`
	Failure string          `json:",omitempty"`
}
type snapshot struct{ domain.Prepared }

func (s snapshot) Open(context.Context) (domain.Session, error) {
	return s.Prepared, nil
}

type publisher func(backend.Update)

func (p publisher) OnProgress(e engine.ProgressEvent) {
	var u backend.Update
	switch e.Kind {
	case engine.ProgressStateChanged:
		u.State = e.State
	case engine.ProgressScenarioStarted:
		u.Scenario = e.ScenarioID
	case engine.ProgressScenarioCompleted:
		u.Scenario = e.ScenarioID
		u.Verdict = e.Verdict.String()
	case engine.ProgressMutationApplied:
		u.Scenario = e.ScenarioID
		u.MutationApplied = true
	case engine.ProgressGateStarted:
		u.Scenario = e.ScenarioID
		u.GateStarted = e.Gate
	case engine.ProgressGateEnded:
		u.Scenario = e.ScenarioID
		u.GateEnded = e.Gate
	case engine.ProgressGateCompleted:
		u.LaunchFailed = e.Outcome.LaunchFailed
		g := e.Outcome
		u.Scenario = e.ScenarioID
		u.Gate = &report.GateRun{Name: e.Gate, Executable: report.BaseName(g.Executable), Version: g.Version, Successful: g.Successful, Blocking: g.Blocking, ExitCode: g.ExitCode, Findings: g.Findings, Duration: g.Duration, TimedOut: g.TimedOut, Termination: g.Termination}
		if g.Failed {
			u.Gate.Err = "error"
		}
	default:
		return
	}
	p(u)
}

func work(dir string, parentPID int) (err error) {
	signal.Ignore(syscall.SIGPIPE)
	parent, lease := native.ParentContext()
	if lease == nil {
		return execution.ErrDenied
	}
	defer func() { _ = lease.Close() }()
	pinned, err := lease.Stat()
	if err != nil || !matchesDirectory(dir, pinned) {
		return execution.ErrDenied
	}
	defer func() {
		if native.ParentLost(parent) || os.Getppid() != parentPID {
			_ = lease.Close()
			err = errors.Join(err, releaseOwned(dir, pinned))
		}
	}()
	var req request
	input := &io.LimitedReader{R: os.Stdin, N: maxInput + 1}
	dec := json.NewDecoder(input)
	dec.DisallowUnknownFields()
	if os.Getppid() != parentPID || dec.Decode(&req) != nil || dec.Decode(new(any)) != io.EOF || input.N == 0 {
		return execution.ErrDenied
	}
	j := req.Job
	ctx, cancel := workerContext(parent, j.Deadline)
	defer cancel()
	enc := json.NewEncoder(os.Stdout)
	budget, err := disk.Resume(dir, max(1, j.ScenarioConcurrency), req.Storage)
	if err != nil {
		return enc.Encode(message{Failure: runnerFailure(err)})
	}
	ctx = disk.WithBudget(ctx, budget)
	capture, err := source.Borrow(ctx, dir, req.Capture)
	if err != nil {
		return enc.Encode(message{Failure: runnerFailure(err)})
	}
	defer func() { err = errors.Join(err, capture.Close()) }()
	binding, e := source.Binding(ctx, capture, j.Scope, j.Explicit)
	if e != nil {
		return enc.Encode(message{Failure: runnerFailure(e)})
	}
	if binding != j.Binding {
		return enc.Encode(message{Failure: runnerFailure(execution.ErrDenied)})
	}
	caches := app.PrivateCaches()
	setup := budget.NewCharge()
	if setup.Entry(0) != nil || setup.Entry(int64(len(j.Explicit))) != nil || budget.ReserveCaches(filepath.Join(dir, "work", caches.Dependency), filepath.Join(dir, "work", caches.Build)) != nil {
		return enc.Encode(message{Failure: "storage"})
	}
	workDir, err := prepareRunnerWorkspace(dir, pinned, j.Explicit, setup)
	if err != nil {
		return enc.Encode(message{Failure: runnerFailure(budget.Fail(err))})
	}
	if budget.ObserveCaches() != nil {
		return enc.Encode(message{Failure: "storage"})
	}
	a, err := app.New()
	if err != nil {
		return err
	}
	send := func(u backend.Update) error { return enc.Encode(message{Update: &u}) }
	policy := native.Policy{Trusted: true, Lease: lease, Warn: func(w string) error { return send(backend.Update{Warning: w}) }}
	for _, c := range j.Commands {
		policy.Commands = append(policy.Commands, native.Command{Program: c.Program, Path: c.Path, Arguments: c.Arguments})
	}
	project := &engine.Project{Selection: j.Selection, Limits: config.Limits{}.RepositoryCeilings()}
	if j.Explicit != "" {
		project.ConfigFile = filepath.Join(workDir, "review.yaml")
	}
	opts := app.NativeOptions{Parent: workDir, GoPath: req.GoPath, GoModCache: filepath.Join(workDir, caches.Dependency), GoBuildCache: filepath.Join(workDir, caches.Build), ScenarioConcurrency: j.ScenarioConcurrency, Adapters: a.Adapters(), Policy: policy}
	result := a.RunNative(ctx, engine.Assessment{TargetID: j.Target, TargetPath: j.TargetPath, OnResolved: j.VerifyOperation(a.Catalog().Version()), Project: project}, snapshot{domain.Prepared{Snapshot: capture, Accepted: j.Scope}}, opts, engine.NewPublisher(publisher(func(u backend.Update) {
		if send(u) != nil {
			cancel()
		}
	})))
	r := report.Build(result, j.ID, time.Since(j.Started))
	r.Project.Name = j.Name
	r.Project.Kind = "git"
	if capture.Close() != nil {
		r.CleanupFailed = true
		r.Incomplete = true
		if r.State != domain.StateCancelled && r.State != domain.StateTimeout {
			r.State = domain.StateFailed
			if r.Err == "" {
				r.Err = "cleanup"
			}
		}
	}
	return enc.Encode(message{Result: &r})
}

func prepareRunnerWorkspace(dir string, pinned os.FileInfo, explicit string, setup *disk.Charge) (path string, err error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return "", err
	}
	defer func() {
		if root.Close() != nil {
			err = errors.Join(err, execution.ErrCleanup)
		}
	}()
	info, err := root.Stat(".")
	if err != nil || !os.SameFile(info, pinned) {
		return "", execution.ErrDenied
	}
	if err := root.Mkdir("work", 0700); err != nil {
		return "", err
	}
	caches := app.PrivateCaches()
	for _, name := range []string{filepath.Join("work", caches.Dependency), filepath.Join("work", caches.Build)} {
		if err := root.Mkdir(name, 0700); err != nil {
			return "", err
		}
	}
	if explicit != "" {
		if err := root.WriteFile("work/review.yaml", []byte(explicit), 0600); err != nil {
			return "", err
		}
	}
	for _, name := range []string{"work", "work/review.yaml"} {
		if name != "work" && explicit == "" {
			continue
		}
		file, e := root.Lstat(name)
		if e != nil {
			return "", e
		}
		if e = setup.Materialize(file); e != nil {
			return "", e
		}
	}
	return filepath.Join(dir, "work"), nil
}

func releaseOwned(dir string, pinned os.FileInfo) error {
	leaseCtx, stop := context.WithTimeout(context.Background(), 2*execution.CleanupWindow)
	defer stop()
	lease, err := lease.Wait(leaseCtx, dir)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return execution.ErrCleanup
	}
	ctx, cancel := execution.CleanupContext(context.Background())
	defer cancel()
	return execution.StartCleanup(func() error {
		defer func() { _ = lease.Close() }()
		info, err := lease.Stat()
		if err != nil || pinned != nil && !os.SameFile(info, pinned) || !matchesDirectory(dir, info) {
			return execution.ErrCleanup
		}
		return execution.RemoveTree(dir)
	}).Wait(ctx)
}

func runner(goPath string) backend.Runner {
	return func(ctx context.Context, j backend.Job, publish func(backend.Update)) (*backend.Result, error) {
		dir := j.Parent()
		lease, err := lease.Own(dir)
		if err != nil {
			return nil, execution.ErrStart
		}
		defer func() { _ = lease.Close() }()
		if !j.LeaseMatches(lease) {
			return nil, execution.ErrDenied
		}
		return runLeased(ctx, j, dir, goPath, lease, publish)
	}
}

func runLeased(ctx context.Context, j backend.Job, dir, goPath string, lease *os.File, publish func(backend.Update)) (result *backend.Result, err error) {
	descriptor, err := source.Describe(j.Snapshot)
	if err != nil {
		return nil, execution.ErrDenied
	}
	handoff, err := j.Budget.Freeze()
	if err != nil {
		return nil, err
	}

	data, err := json.Marshal(request{Storage: handoff, Job: j, Capture: descriptor, GoPath: goPath})
	if err != nil || len(data) > maxInput {
		return nil, execution.ErrDenied
	}
	r, w := io.Pipe()
	done := make(chan error, 1)
	child, cancel := context.WithCancel(ctx)
	defer cancel()
	go func() {
		err := native.RunChild(child, lease, dir, bytes.NewReader(data), w)
		_ = w.Close()
		done <- err
	}()
	output := &io.LimitedReader{R: r, N: maxRunnerOutput + 1}
	dec := json.NewDecoder(output)
	dec.DisallowUnknownFields()
	var failure error
	for {
		var m message
		err = dec.Decode(&m)
		if err == io.EOF && output.N > 0 {
			err = nil
			break
		}
		if err != nil || result != nil || failure != nil {
			cancel()
			err = execution.ErrCapture
			break
		}
		switch {
		case m.Update != nil && m.Result == nil && m.Failure == "":
			publish(*m.Update)
		case m.Result != nil && m.Update == nil && m.Failure == "":
			result = m.Result
		case m.Result == nil && m.Update == nil && m.Failure == "storage":
			failure = disk.ErrLimit
		case m.Result == nil && m.Update == nil && m.Failure == "capture":
			failure = execution.ErrCapture
		case m.Result == nil && m.Update == nil && m.Failure == "cleanup":
			failure = execution.ErrCleanup
		default:
			cancel()
			err = execution.ErrCapture
		}
		if err != nil {
			break
		}
	}
	_ = r.Close()
	if e := <-done; e != nil {
		if err != nil {
			return nil, errors.Join(err, e)
		}
		return result, e
	}
	if failure != nil && err == nil {
		return nil, failure
	}
	if err != nil || result == nil {
		return nil, execution.ErrCapture
	}
	return result, nil
}

func runnerFailure(err error) string {
	if errors.Is(err, source.ErrCleanup) || errors.Is(err, execution.ErrCleanup) {
		return "cleanup"
	}
	if errors.Is(err, disk.ErrLimit) {
		return "storage"
	}
	return "capture"
}

func workerContext(parent context.Context, end time.Time) (context.Context, context.CancelFunc) {
	return context.WithDeadline(parent, end)
}

func matchesDirectory(dir string, pinned os.FileInfo) bool {
	parent, err := os.OpenRoot(filepath.Dir(dir))
	if err != nil {
		return false
	}
	defer func() { _ = parent.Close() }()
	info, err := parent.Lstat(filepath.Base(dir))
	return err == nil && info.IsDir() && os.SameFile(info, pinned)
}
