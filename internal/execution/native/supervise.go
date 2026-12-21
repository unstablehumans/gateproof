package native

import (
	"context"
	"errors"
	"io"
	"os"
	"os/exec"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/usage"
)

// supervise owns both pipes. Waiting for the leader must never depend on
// descendants closing their inherited writers.
func supervise(ctx context.Context, cmd *exec.Cmd, stdout, stderr io.Writer, observe func(bool)) (int, error) {
	if err := context.Cause(ctx); err != nil {
		return -1, err
	}
	if privateDescriptors() != nil {
		return -1, execution.ErrStart
	}
	if err := configureGroup(cmd); err != nil {
		return -1, err
	}
	out, ow, err := os.Pipe()
	if err != nil {
		return -1, execution.ErrStart
	}
	defer func() { _ = out.Close() }()
	er, ew, err := os.Pipe()
	if err != nil {
		_ = ow.Close()
		return -1, execution.ErrStart
	}
	defer func() { _ = er.Close() }()
	cmd.Stdout = ow
	cmd.Stderr = ew
	// Manage cancellation ourselves so it covers the entire group.
	cmd.Cancel = nil
	err = cmd.Start()
	_ = ow.Close()
	_ = ew.Close()
	if err != nil {
		if ctx.Err() != nil {
			return -1, context.Cause(ctx)
		}
		return -1, execution.ErrStart
	}
	defer usage.From(ctx).Boundary()()
	drained := make(chan error, 2)
	drain := func(dst io.Writer, src *os.File) { _, err := io.Copy(dst, src); drained <- err }
	go drain(stdout, out)
	go drain(stderr, er)
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	if observe != nil {
		// Never delay cancellation or pipe draining on progress delivery.
		started := make(chan struct{})
		go func() { observe(true); close(started) }()
		defer func() { <-started; observe(false) }()
	}
	var waitErr, cause error
	select {
	case waitErr = <-exited:
		exited = nil
	case <-ctx.Done():
		cause = context.Cause(ctx)
	}
	deadline := time.Now().Add(execution.CleanupWindow)
	groupErr := stopGroup(cmd.Process.Pid)
	if exited != nil {
		select {
		case waitErr = <-exited:
		case <-time.After(time.Until(deadline)):
			return -1, errors.Join(cause, execution.ErrCleanup)
		}
	}
	if err := verifyShutdown(cmd.Process.Pid, deadline, groupErr); err != nil {
		cause = errors.Join(cause, err)
	}
	timer := time.NewTimer(time.Until(deadline))
	defer timer.Stop()
	for range 2 {
		select {
		case err := <-drained:
			if err != nil {
				cause = errors.Join(cause, execution.ErrCapture)
			}
		case <-timer.C:
			return -1, errors.Join(cause, execution.ErrCleanup)
		}
	}
	if cause == nil {
		cause = context.Cause(ctx)
	}
	if cause != nil {
		return -1, cause
	}
	if waitErr != nil && (cmd.ProcessState == nil || !cmd.ProcessState.Exited()) {
		return -1, execution.ErrSignal
	}
	return cmd.ProcessState.ExitCode(), nil
}

func verifyShutdown(pid int, deadline time.Time, stopErr error) error {
	if stopErr != nil || !groupStopped(pid, deadline) {
		return execution.ErrCleanup
	}
	return nil
}
