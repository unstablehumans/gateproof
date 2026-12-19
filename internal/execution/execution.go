// Package execution defines the shared command boundary for gates and language tools.
package execution

import (
	"context"
	"errors"
	"time"

	"github.com/unstablehumans/gateproof/internal/language"
)

var (
	ErrDenied      = errors.New("execution denied")
	ErrStart       = errors.New("command could not start")
	ErrTimeout     = errors.New("command timeout")
	ErrOverflow    = errors.New("output limit exceeded")
	ErrSignal      = errors.New("command terminated abnormally")
	ErrCleanup     = errors.New("resource cleanup failed")
	ErrCapture     = errors.New("output capture failed")
	ErrUnsupported = errors.New("process supervision unavailable")
)

// Executor supervises one command until its resources have been released.
type Executor interface {
	Run(context.Context, Request) Outcome
}

// Request carries literal arguments and a repository-relative scope.
// Only trusted module code can request an internal operation with fixed
// environment settings. Its limits come from the assessment.
type Request struct {
	// Observe is scoped to one invocation. It receives true after process
	// start and false at shutdown. Setup failures produce neither signal.
	Observe     func(active bool) `json:"-" yaml:"-"`
	Program     string
	Arguments   []string
	Scope       string
	Workspace   *language.Workspace
	Timeout     time.Duration
	OutputBytes int64
	Internal    bool
	Env         map[string]string
	// ToolPath lists composition-supplied host tool directories that join
	// the command's PATH after the approved tool's own directory. Entries
	// must be absolute; the composition root supplies them from its own
	// toolchain knowledge, never from the parent environment or project.
	ToolPath []string
}

// Outcome preserves raw streams for internal consumers. ExitCode is
// meaningful only when Err is nil, including normal nonzero exits.
type Outcome struct {
	ExitCode       int
	Stdout, Stderr string
	Version        string
	Duration       time.Duration
	Err            error
}
