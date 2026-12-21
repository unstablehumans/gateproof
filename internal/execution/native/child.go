package native

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"strconv"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/usage"
)

// RunChild starts the assessment runner with the leased parent's path.
func RunChild(ctx context.Context, lease *os.File, parent string, in io.Reader, out io.Writer) error {
	return runChild(ctx, lease, in, out, nil, nil, "runner", parent, strconv.Itoa(os.Getpid()))
}

// runChild passes the ownership lease as file 3 and the parent control
// pipe as file 4. Neither reaches the actual tool.
func runChild(ctx context.Context, lease *os.File, in io.Reader, out io.Writer, tool *exec.Cmd, extra *os.File, args ...string) error {
	exe, err := os.Executable()
	if err != nil {
		return execution.ErrStart
	}
	control, stop, err := os.Pipe()
	if err != nil {
		return execution.ErrStart
	}
	defer func() { _ = control.Close(); _ = stop.Close() }()
	cmd := exec.CommandContext(ctx, exe, args...) //nolint:gosec // G204: only this executable with a fixed internal mode
	if err := configureGroup(cmd); err != nil {
		return err
	}
	cmd.Env = []string{}
	cmd.Stdin = in
	cmd.Stdout = out
	cmd.ExtraFiles = []*os.File{lease, control}
	cmd.WaitDelay = 20 * time.Second
	if tool != nil {
		cmd.Dir = tool.Dir
		cmd.Env = tool.Env
		cmd.Args = append(cmd.Args, tool.Args...)
		cmd.Stderr = tool.Stderr
		cmd.ExtraFiles = append(cmd.ExtraFiles, extra)
		cmd.WaitDelay = 2 * execution.CleanupWindow
	}
	cmd.Cancel = func() error {
		signal := byte(2)
		if errors.Is(context.Cause(ctx), context.DeadlineExceeded) {
			signal = 1
		}
		_, _ = stop.Write([]byte{signal})
		_ = stop.Close()
		return os.ErrProcessDone
	}
	err = cmd.Start()
	if err == nil {
		if tool == nil {
			defer usage.From(ctx).Attach(cmd.Process.Pid)()
		}
		err = cmd.Wait()
	}
	if err != nil {
		if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return err
		}
		return execution.ErrCleanup
	}
	return nil
}

// ParentContext cancels even on abrupt parent death. The caller retains
// the lease until every child process has returned.
func ParentContext() (context.Context, *os.File) {
	if privateDescriptors() != nil {
		return nil, nil
	}
	privateHandle(3)
	privateHandle(4)
	lease := os.NewFile(3, "lease")
	return controlContext(os.NewFile(4, "control")), lease
}

type outcome struct {
	Started                 bool
	Exit                    int
	Signal, Failed, Cleanup bool
}

// Guard owns a tool group until shutdown, independently of the runner.
func Guard() error {
	ctx, lease := ParentContext()
	if lease == nil {
		return execution.ErrDenied
	}
	defer func() { _ = lease.Close() }()
	privateHandle(5)
	result := os.NewFile(5, "result")
	if len(os.Args) < 3 || result == nil {
		return execution.ErrDenied
	}
	cmd := exec.CommandContext(ctx, os.Args[2], os.Args[3:]...) //nolint:gosec // G204: runner supplied an already authorized absolute command
	enc := json.NewEncoder(result)
	// Only the guard knows whether the actual tool started. Use its private
	// result pipe, never a marker in tool output.
	var startErr error
	exit, err := supervise(ctx, cmd, os.Stdout, os.Stderr, func(active bool) {
		if active {
			startErr = enc.Encode(outcome{Started: true})
		}
	})
	if startErr != nil {
		return startErr
	}
	return enc.Encode(outcome{false, exit, errors.Is(err, execution.ErrSignal), err != nil, errors.Is(err, execution.ErrCleanup)})
}

func guarded(ctx context.Context, lease *os.File, cmd *exec.Cmd, stdout, stderr io.Writer, observe func(bool)) (int, error) {
	r, w, err := os.Pipe()
	if err != nil {
		return -1, execution.ErrStart
	}
	defer func() { _ = r.Close() }()
	cmd.Stderr = stderr
	done := make(chan error, 1)
	go func() {
		err := runChild(ctx, lease, nil, stdout, cmd, w, "guard")
		_ = w.Close()
		done <- err
	}()
	var o outcome
	dec := json.NewDecoder(r)
	err = dec.Decode(&o)
	if err == nil && o.Started {
		if observe != nil {
			observe(true)
		}
		o = outcome{}
		err = dec.Decode(&o)
		if observe != nil {
			observe(false)
		}
	}
	if <-done != nil || err != nil || o.Cleanup || o.Started {
		return -1, errors.Join(context.Cause(ctx), execution.ErrCleanup)
	}
	if ctx.Err() != nil {
		return -1, context.Cause(ctx)
	}
	if o.Signal {
		return -1, execution.ErrSignal
	}
	if o.Failed {
		return -1, execution.ErrStart
	}
	return o.Exit, nil
}

var errParentLost = errors.New("supervising process disconnected")

// ParentLost distinguishes an abrupt disconnect from a supervised interruption.
func ParentLost(ctx context.Context) bool {
	return errors.Is(context.Cause(ctx), errParentLost)
}

func controlContext(control io.ReadCloser) context.Context {
	ctx, cancel := context.WithCancelCause(context.Background())
	go func() {
		defer func() { _ = control.Close() }()
		var signal [1]byte
		n, _ := control.Read(signal[:])
		switch {
		case n == 1 && signal[0] == 1:
			cancel(context.DeadlineExceeded)
		case n == 1 && signal[0] == 2:
			cancel(context.Canceled)
		default:
			cancel(errors.Join(context.Canceled, errParentLost))
		}
	}()
	return ctx
}
