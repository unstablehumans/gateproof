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
	"github.com/unstablehumans/gateproof/internal/execution/native"
	"github.com/unstablehumans/gateproof/internal/report"
)

const maxInput = 224 << 20

type request struct {
	Job            backend.Job
	Parent, GoPath string
}
type message struct {
	Update *backend.Update `json:",omitempty"`
	Result *report.Report  `json:",omitempty"`
}
type snapshot domain.Snapshot

func (s snapshot) Capture(context.Context) (domain.Snapshot, error) { return domain.Snapshot(s), nil }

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
	case engine.ProgressGateCompleted:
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

func work() error {
	signal.Ignore(syscall.SIGPIPE)
	parent, lease := native.ParentContext()
	if lease == nil {
		return execution.ErrDenied
	}
	defer func() { _ = lease.Close() }()
	var req request
	if err := json.NewDecoder(io.LimitReader(os.Stdin, maxInput)).Decode(&req); err != nil {
		return execution.ErrDenied
	}
	j := req.Job
	ctx, cancel := workerContext(parent, j.Deadline)
	defer cancel()
	a, err := app.New()
	if err != nil {
		return err
	}
	enc := json.NewEncoder(os.Stdout)
	send := func(u backend.Update) error { return enc.Encode(message{Update: &u}) }
	policy := native.Policy{Trusted: true, Lease: lease, Warn: func(w string) error { return send(backend.Update{Warning: w}) }}
	for _, c := range j.Commands {
		policy.Commands = append(policy.Commands, native.Command{Program: c.Program, Path: c.Path, Arguments: c.Arguments})
	}
	project := &engine.Project{Selection: j.Selection, Limits: config.Limits{}.RepositoryCeilings()}
	if j.Explicit != "" {
		project.ConfigFile = filepath.Join(req.Parent, "review.yaml")
		if err := os.WriteFile(project.ConfigFile, []byte(j.Explicit), 0600); err != nil {
			return err
		}
	}
	opts := app.NativeOptions{Parent: req.Parent, GoPath: req.GoPath, GoModCache: filepath.Join(req.Parent, "mod"), GoBuildCache: filepath.Join(req.Parent, "build"), ScenarioConcurrency: j.ScenarioConcurrency, Adapters: a.Adapters(), Policy: policy}
	result := a.RunNative(ctx, engine.Assessment{TargetID: j.Target, Project: project}, snapshot(j.Snapshot), opts, engine.NewPublisher(publisher(func(u backend.Update) {
		if send(u) != nil {
			cancel()
		}
	})))
	r := report.Build(result, j.ID, time.Since(j.Started))
	r.Project.Name = j.Name
	r.Project.Kind = "git"
	if parent.Err() != nil && !r.CleanupFailed {
		if err := remove(req.Parent, nil); err != nil {
			r.CleanupFailed = true
		}
	}
	return enc.Encode(message{Result: &r})
}

func own(dir string) (*os.File, error) {
	root, err := os.OpenRoot(dir)
	if err != nil {
		return nil, err
	}
	defer func() { _ = root.Close() }()
	f, err := root.Open(".")
	if err != nil {
		return nil, err
	}
	if err = syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		_ = f.Close()
		return nil, err
	}
	return f, nil
}
func release(dir string) error {
	until := time.Now().Add(2 * execution.CleanupWindow)
	for {
		f, err := own(dir)
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		if err == nil {
			return remove(dir, f)
		}
		if !errors.Is(err, syscall.EWOULDBLOCK) || time.Now().After(until) {
			return execution.ErrCleanup
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func runner(root, goPath string) backend.Runner {
	return func(ctx context.Context, j backend.Job, publish func(backend.Update)) (result *backend.Result, err error) {
		dir, err := os.MkdirTemp(root, "job-")
		if err != nil {
			return nil, err
		}
		defer func() {
			if release(dir) != nil {
				result = nil
				err = execution.ErrCleanup
			}
		}()
		lease, err := own(dir)
		if err != nil {
			return nil, err
		}
		defer func() { _ = lease.Close() }()
		data, err := json.Marshal(request{j, dir, goPath})
		if err != nil || len(data) > maxInput {
			return nil, execution.ErrDenied
		}
		r, w := io.Pipe()
		done := make(chan error, 1)
		child, cancel := context.WithCancel(ctx)
		defer cancel()
		go func() {
			err := native.Child(child, "runner", lease, bytes.NewReader(data), w, nil, nil)
			_ = w.Close()
			done <- err
		}()
		dec := json.NewDecoder(io.LimitReader(r, 72<<20))
		for {
			var m message
			err = dec.Decode(&m)
			if err == io.EOF {
				err = nil
				break
			}
			if err != nil || result != nil || (m.Update == nil) == (m.Result == nil) {
				cancel()
				err = execution.ErrCapture
				break
			}
			if m.Update != nil {
				publish(*m.Update)
			} else {
				result = m.Result
			}
		}
		_ = r.Close()
		if e := <-done; e != nil {
			return nil, e
		}
		if err != nil || result == nil {
			return nil, execution.ErrCapture
		}
		return result, nil
	}
}

func workerContext(parent context.Context, end time.Time) (context.Context, context.CancelFunc) {
	return context.WithDeadline(parent, end)
}

func remove(dir string, lease *os.File) error {
	ctx, cancel := execution.CleanupContext(context.Background())
	defer cancel()
	return execution.StartCleanup(func() error {
		if lease != nil {
			defer func() { _ = lease.Close() }()
		}
		return execution.RemoveTree(dir)
	}).Wait(ctx)
}
