package gates

import (
	"time"

	"github.com/unstablehumans/gateproof/internal/domain"
)

// Finding is one normalized finding produced by a gate adapter.
type Finding struct {
	// File is the finding location relative to the workspace root; empty
	// when the tool does not report a file.
	File string `json:"file"`
	// Line is the 1-based line number; 0 when unknown.
	Line int `json:"line"`
	// Rule is the tool's rule identifier; empty when the tool has none.
	Rule string `json:"rule"`
	// Message is the finding message.
	Message string `json:"message"`
	// Severity classifies the finding.
	Severity domain.Severity `json:"severity"`
	// Source is the name of the tool or adapter that produced the finding.
	Source string `json:"source"`
}

// Result captures the outcome of one gate run: exit code, standard
// output, standard error, duration and normalized findings. A run that
// exceeds the gate's declared timeout is marked as timed out; a run that
// could not execute or whose output could not be normalized carries an
// infrastructure error.
type Result struct {
	// Gate is the name of the gate that produced this result.
	Gate string
	// ExitCode is the process exit code; not meaningful when TimedOut is
	// set.
	ExitCode int
	// Stdout is the captured standard output, preserved as the tool
	// produced it.
	Stdout string
	// Stderr is the captured standard error, preserved as the tool
	// produced it.
	Stderr string
	// Duration is how long the run took.
	Duration time.Duration
	// Version is the verified executable version, when the trusted caller supplied one.
	Version string
	// TerminationReason identifies an incomplete execution cause, when present.
	TerminationReason string
	// TimedOut marks a run that exceeded the gate's declared timeout.
	TimedOut bool
	// Findings are the normalized findings from the gate's adapter.
	Findings []Finding
	// Err is the infrastructure error when the gate could not run or its
	// output could not be normalized; nil otherwise.
	Err error
}

// NewResult captures the outcome of a completed gate run.
func NewResult(
	gate string,
	exitCode int,
	stdout string,
	stderr string,
	duration time.Duration,
	findings []Finding,
) Result {
	return Result{
		Gate:     gate,
		ExitCode: exitCode,
		Stdout:   stdout,
		Stderr:   stderr,
		Duration: duration,
		Findings: findings,
	}
}

// MarkTimedOut marks the result as timed out: the run exceeded the gate's
// declared timeout, its exit code is not meaningful and the result does
// not count as completed.
func (r *Result) MarkTimedOut() {
	r.TimedOut = true
}

// Completed reports whether the gate ran to completion: it neither timed
// out nor produced an infrastructure error.
func (r Result) Completed() bool {
	return !r.TimedOut && r.Err == nil
}
