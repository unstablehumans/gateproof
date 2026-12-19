package native

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/storage"
)

// capture shares a single budget across two independently drained pipes.
type capture struct {
	mu        sync.Mutex
	remaining int64
	cancel    context.CancelCauseFunc
}

type stream struct {
	capture *capture
	data    bytes.Buffer
}

func (s *stream) Write(p []byte) (int, error) {
	b := s.capture
	b.mu.Lock()
	defer b.mu.Unlock()
	n := min(int64(len(p)), b.remaining)
	s.data.Write(p[:n])
	b.remaining -= n
	if n < int64(len(p)) {
		b.cancel(execution.ErrOverflow)
	}
	// Continue draining until supervision has stopped the process.
	return len(p), nil
}

func (e *Executor) Run(ctx context.Context, r execution.Request) (out execution.Outcome) {
	started := time.Now()
	parent := ctx
	defer func() {
		out.Duration = time.Since(started)
		// A caller-provided cancellation cause may contain private data.
		if err := parent.Err(); err != nil {
			if errors.Is(context.Cause(parent), context.DeadlineExceeded) {
				err = context.DeadlineExceeded
			}
			if errors.Is(out.Err, execution.ErrCleanupTimeout) {
				err = errors.Join(err, execution.ErrCleanupTimeout)
			} else if errors.Is(out.Err, execution.ErrCleanup) {
				err = errors.Join(err, execution.ErrCleanup)
			}
			out.Err = err
		}
	}()
	out.ExitCode = -1
	if ctx.Err() != nil {
		out.Err = context.Cause(ctx)
		return
	}
	if r.Internal {
		r.Timeout = e.Timeout
		r.OutputBytes = e.OutputBytes
	}
	if r.OutputBytes <= 0 || r.Timeout <= 0 || e.Scratch == "" {
		out.Err = execution.ErrDenied
		return
	}
	approved, err := e.authorize(r)
	if err != nil {
		out.Err = err
		return
	}
	out.Version = approved.Version
	ctx, stop := context.WithTimeoutCause(ctx, r.Timeout, execution.ErrTimeout)
	defer stop()
	ctx, cancel := context.WithCancelCause(ctx)
	defer cancel(nil)
	owner := r.Workspace
	charge := e.Workspaces.CommandCharge(owner)
	var removeScratch func() error
	var releaseCopy func(context.Context) error
	defer func() {
		cleanup, done := execution.CleanupContext(ctx)
		defer done()
		if charge != nil {
			charge.FreezeRoots()
			if err := cleanupInvocation(cleanup, removeScratch, nil); err != nil {
				out.Err = errors.Join(out.Err, charge.Release(err))
			}
			removeScratch = nil
		}
		if err := cleanupInvocation(cleanup, removeScratch, releaseCopy); err != nil {
			out.Err = errors.Join(out.Err, err)
		}
	}()
	if r.Internal {
		if e.Workspaces == nil {
			out.Err = execution.ErrDenied
			return
		}
		copy, restore, err := e.Workspaces.Transfer(ctx, r.Workspace)
		if err != nil {
			out.Err = execution.ErrStart
			if errors.Is(err, storage.ErrLimit) {
				out.Err = storage.ErrLimit
			}
			if ctx.Err() != nil {
				out.Err = context.Cause(ctx)
			}
			if errors.Is(err, execution.ErrCleanupTimeout) {
				out.Err = errors.Join(out.Err, execution.ErrCleanupTimeout)
			} else if errors.Is(err, execution.ErrCleanup) {
				out.Err = errors.Join(out.Err, execution.ErrCleanup)
			}
			return
		}
		releaseCopy = restore
		r.Workspace = copy
	}
	register := charge.BeginDirectory()
	scratch, err := os.MkdirTemp(e.Scratch, "command-")
	if err != nil {
		register("", nil)
		out.Err = execution.ErrStart
		if errors.Is(storage.From(ctx).Fail(err), storage.ErrLimit) {
			out.Err = storage.ErrLimit
		}
		return
	}
	identity, err := os.Lstat(scratch)
	register(scratch, identity)
	if err != nil || !identity.IsDir() {
		out.Err = charge.Release(execution.ErrCleanup)
		return
	}
	removeScratch = func() error {
		current, err := os.Lstat(scratch)
		if err != nil || !os.SameFile(identity, current) {
			return execution.ErrCleanup
		}
		if err := execution.RemoveTree(scratch); err != nil {
			return execution.ErrCleanup
		}
		return nil
	}
	cmd, err := command(ctx, r, approved, scratch, e.GateEnvironment)
	if err != nil {
		out.Err = err
		return
	}
	if e.PrepareHome != nil {
		if err = e.PrepareHome(filepath.Join(scratch, "home")); err != nil {
			out.Err = execution.ErrStart
			if errors.Is(storage.From(ctx).Fail(err), storage.ErrLimit) {
				out.Err = storage.ErrLimit
			}
			return
		}
	}
	observe := func() error { return e.Workspaces.ObserveCommand(owner, scratch, identity) }
	if err := observe(); err != nil {
		out.Err = err
		return
	}
	finished := make(chan struct{})
	joined := make(chan struct{})
	go func() {
		defer close(joined)
		ticker := time.NewTicker(250 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-storage.From(ctx).Done():
				cancel(storage.ErrLimit)
				return
			case <-finished:
				return
			case <-ticker.C:
				if err := observe(); err != nil {
					cancel(err)
					return
				}
			}
		}
	}()
	budget := &capture{remaining: r.OutputBytes, cancel: cancel}
	stdout, stderr := &stream{capture: budget}, &stream{capture: budget}
	if e.Policy.Lease != nil {
		out.ExitCode, out.Err = guarded(ctx, e.Policy.Lease, cmd, stdout, stderr, r.Observe)
	} else {
		out.ExitCode, out.Err = supervise(ctx, cmd, stdout, stderr, r.Observe)
	}
	close(finished)
	<-joined
	out.Err = errors.Join(out.Err, observe())
	budget.mu.Lock()
	out.Stdout, out.Stderr = stdout.data.String(), stderr.data.String()
	budget.mu.Unlock()
	return
}

// Start both removals within one window, even if a filesystem operation stalls.
func cleanupInvocation(ctx context.Context, removeScratch func() error, releaseCopy func(context.Context) error) error {
	var scratch *execution.Cleanup
	if removeScratch != nil {
		scratch = execution.StartCleanup(removeScratch)
	}
	var err error
	if releaseCopy != nil {
		err = releaseCopy(ctx)
	}
	if scratch != nil {
		err = errors.Join(err, scratch.Wait(ctx))
	}
	return err
}
