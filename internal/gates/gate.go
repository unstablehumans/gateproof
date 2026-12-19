// Package gates defines the user-configured quality gate model, the gate
// adapter contract that normalizes tool output into findings, and result
// evaluation from declared criteria. Gate adapters are independent of
// language modules.
package gates

import (
	"fmt"
	"io/fs"
	"slices"
	"time"
)

// FindingsSource identifies the stream or scope-relative file to parse.
type FindingsSource struct{ Stream, File string }

// Gate is one user-configured quality gate. Commands run as direct
// process invocations of Executable with the exact Arguments list: no
// implicit shell is introduced and arguments are never combined into a
// shell command string.
type Gate struct {
	// Observe is scoped to one invocation. It receives true after process
	// start and false at shutdown. Setup failures produce neither signal.
	Observe func(active bool) `json:"-" yaml:"-"`
	// Name is the unique gate name.
	Name string
	// Executable is the program to run.
	Executable string
	// Arguments are passed to the executable verbatim.
	Arguments []string
	// Scope is the working directory relative to the workspace root;
	// empty means the workspace root itself.
	Scope string
	// Adapter is the name of the adapter that normalizes the tool output
	// into findings.
	Adapter  string
	Findings FindingsSource
	// Module is the selected target's module path, provided by the engine
	// as runtime metadata so package-relative tool locations resolve
	// without user configuration. It is never set through configuration.
	Module string
	// ModuleRoot is the owning module directory ("." for the repository root).
	// Empty preserves scope fallback for callers without runtime binding.
	ModuleRoot string
	// Pattern is the regular expression of a pattern-adapter gate,
	// declared per gate through configuration and validated at load: it
	// must compile and capture the file and message groups. It is
	// meaningful only for the pattern adapter.
	Pattern string
	// OutputBytes bounds combined output for this gate.
	OutputBytes int64
	// Timeout bounds a single gate run; a run exceeding it is marked as
	// timed out.
	Timeout time.Duration
	// Success declares when a gate run counts as successful.
	Success Criteria
	// Blocking declares when a gate result counts as blocking the
	// scenario. Blocking is decided by these criteria, never inferred by
	// the engine.
	Blocking Criteria
}

// Criteria declares when a gate result matches a condition. Exit code
// semantics are part of the declared criteria rather than an implicit
// engine rule.
type Criteria struct {
	// ExitCodes lists the exit codes that match the criteria. An empty
	// list matches no result.
	ExitCodes []int
}

// Matches reports whether a completed result satisfies the declared
// criteria. Results that did not complete — timeouts and infrastructure
// errors — match no criteria, because their exit code is not meaningful.
func (c Criteria) Matches(result Result) bool {
	if !result.Completed() {
		return false
	}
	return slices.Contains(c.ExitCodes, result.ExitCode)
}

// IsSuccessful reports whether the result satisfies the gate's declared
// success criteria.
func (g Gate) IsSuccessful(result Result) bool {
	return g.Success.Matches(result)
}

// IsBlocking reports whether the result satisfies the gate's declared
// blocking criteria. Blocking is decided by the declared criteria only,
// never inferred from a nonzero exit code.
func (g Gate) IsBlocking(result Result) bool {
	return g.Blocking.Matches(result)
}

// Validate checks a gate set: every gate must carry its required fields
// with a valid scope, criteria must be declared, and names must be unique
// in the set. Errors name the offending gate and field.
func Validate(gates []Gate) error {
	seen := make(map[string]struct{}, len(gates))
	for _, gate := range gates {
		if err := gate.validate(); err != nil {
			return err
		}
		if _, exists := seen[gate.Name]; exists {
			return fmt.Errorf("gates: duplicate gate name %q", gate.Name)
		}
		seen[gate.Name] = struct{}{}
	}
	return nil
}

func (g Gate) validate() error {
	if g.Name == "" {
		return fmt.Errorf("gates: gate missing field %q", "Name")
	}
	if g.Executable == "" {
		return fmt.Errorf("gates: gate %q missing field %q", g.Name, "Executable")
	}
	if g.Adapter == "" {
		return fmt.Errorf("gates: gate %q missing field %q", g.Name, "Adapter")
	}
	if g.Timeout <= 0 {
		return fmt.Errorf("gates: gate %q missing field %q", g.Name, "Timeout")
	}
	if g.Scope != "" && g.Scope != "." && !fs.ValidPath(g.Scope) {
		return fmt.Errorf(
			"gates: gate %q field %q is not a valid workspace-relative path: %q",
			g.Name,
			"Scope",
			g.Scope,
		)
	}
	if len(g.Success.ExitCodes) == 0 {
		return fmt.Errorf("gates: gate %q missing field %q", g.Name, "Success")
	}
	if len(g.Blocking.ExitCodes) == 0 {
		return fmt.Errorf("gates: gate %q missing field %q", g.Name, "Blocking")
	}
	return nil
}
