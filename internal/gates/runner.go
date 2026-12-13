package gates

import (
	"context"
	"errors"
	"fmt"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/language"
)

// Runner executes a configured gate through the shared supervised executor
// and normalizes only the findings input declared by that gate.
type Runner struct {
	Executor execution.Executor
	Adapters *Registry
}

// RunGate runs one gate. Execution and normalization failures are stored in
// Result so callers can retain the captured streams and distinguish an
// incomplete run from a completed nonzero exit.
func (r Runner) RunGate(ctx context.Context, gate Gate, workspace *language.Workspace) (Result, error) {
	result := Result{Gate: gate.Name}
	if r.Executor == nil {
		result.Err = errors.New("gates: executor unavailable")
		result.TerminationReason = "execution"
		return result, nil
	}
	if workspace == nil {
		result.Err = errors.New("gates: workspace unavailable")
		result.TerminationReason = "execution"
		return result, nil
	}
	outcome := r.Executor.Run(ctx, execution.Request{
		Program: gate.Executable, Arguments: append([]string(nil), gate.Arguments...),
		Scope: gate.Scope, Workspace: workspace, Timeout: gate.Timeout,
		OutputBytes: gate.OutputBytes,
	})
	result.ExitCode, result.Stdout, result.Stderr = outcome.ExitCode, outcome.Stdout, outcome.Stderr
	result.Duration, result.Version = outcome.Duration, outcome.Version
	if outcome.Err != nil {
		result.Err = fmt.Errorf("gates: execute %q: %w", gate.Name, outcome.Err)
		result.TerminationReason = terminationReason(outcome.Err)
		result.TimedOut = errors.Is(outcome.Err, execution.ErrTimeout)
		return result, nil
	}
	if gate.OutputBytes > 0 && int64(len(outcome.Stdout)+len(outcome.Stderr)) > gate.OutputBytes {
		result.Err = fmt.Errorf("gates: %w", execution.ErrOverflow)
		result.TerminationReason = "overflow"
		return result, nil
	}

	var stdout, stderr string
	switch gate.Findings.Stream {
	case "stdout":
		stdout = outcome.Stdout
	case "stderr":
		stderr = outcome.Stderr
	case "both":
		stdout, stderr = outcome.Stdout, outcome.Stderr
	default:
		result.Err = errors.New("unsupported findings source")
		result.TerminationReason = "findings"
		return result, nil
	}
	if r.Adapters == nil {
		result.Err = errors.New("gates: adapter registry unavailable")
		result.TerminationReason = "adapter"
		return result, nil
	}
	adapter, err := r.Adapters.Get(gate.Adapter)
	if err != nil {
		result.Err = fmt.Errorf("gates: gate %q: %w", gate.Name, err)
		result.TerminationReason = "adapter"
		return result, nil
	}
	findings, err := adapter.Parse(gate, stdout, stderr)
	if err != nil {
		result.Err = fmt.Errorf("gates: gate %q adapter %q: %w", gate.Name, gate.Adapter, err)
		result.TerminationReason = "adapter"
		return result, nil
	}
	result.Findings = findings
	return result, nil
}

func terminationReason(err error) string {
	switch {
	case errors.Is(err, execution.ErrTimeout):
		return "timeout"
	case errors.Is(err, execution.ErrOverflow):
		return "overflow"
	case errors.Is(err, execution.ErrSignal):
		return "signal"
	case errors.Is(err, execution.ErrCleanup):
		return "cleanup"
	case errors.Is(err, context.Canceled):
		return "cancelled"
	default:
		return "execution"
	}
}
