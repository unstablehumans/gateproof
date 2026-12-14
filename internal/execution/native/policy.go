// Package native supervises explicitly authorized commands on trusted hosts.
package native

import (
	"os"
	"path/filepath"
	"slices"
	"sync"
	"time"

	"github.com/unstablehumans/gateproof/internal/execution"
	"github.com/unstablehumans/gateproof/internal/i18n"
	"github.com/unstablehumans/gateproof/internal/workspace"
)

// Command binds one exact argument vector to a caller-approved host binary.
// Version is optional and must be verified by the caller.
type Command struct {
	Program, Path, Version string
	Arguments              []string
	Internal               bool
}

// Policy comes exclusively from the trusted composition root.
type Policy struct {
	Lease    *os.File // Web run ownership, inherited by the trusted group supervisor only.
	Trusted  bool
	Commands []Command
	Warn     func(string) error
}

// Executor belongs to a single assessment.
type Executor struct {
	// Internal tool operations use fresh copies and the effective assessment limits.
	PrepareHome func(string) error
	Workspaces  *workspace.Manager
	Timeout     time.Duration
	OutputBytes int64
	Policy      Policy
	Translator  *i18n.Translator
	Scratch     string
	Locale      string
	// GateEnvironment supplies environment values that every gate command
	// receives in addition to its private home and temporary storage, for
	// example dependency cache locations and offline policy settings. The
	// trusted composition supplies them; requests, project input and the
	// parent environment never do. Reserved keys are denied.
	GateEnvironment map[string]string
	warned          sync.Once
	delivered       bool
}

func (e *Executor) authorize(r execution.Request) (Command, error) {
	p := e.Policy
	if p.Trusted && p.Warn != nil && e.Translator != nil && r.Program != "" {
		for _, c := range p.Commands {
			if c.Program != r.Program || c.Internal != r.Internal || !filepath.IsAbs(c.Path) || !slices.Equal(c.Arguments, r.Arguments) {
				continue
			}
			e.warned.Do(func() { e.delivered = p.Warn(e.Translator.Message(e.Locale, "execution.warning")) == nil })
			if e.delivered {
				return c, nil
			}
			break
		}
	}
	return Command{}, execution.ErrDenied
}
