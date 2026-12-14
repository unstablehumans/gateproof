package gates

import (
	"errors"
	"fmt"
	"maps"
	"slices"
)

var (
	// ErrUnknownAdapter is returned when an adapter name is requested that
	// has no registered adapter.
	ErrUnknownAdapter = errors.New("gates: unknown adapter")

	// ErrDuplicateAdapter is returned when two adapters are registered
	// with the same name.
	ErrDuplicateAdapter = errors.New("gates: duplicate adapter registration")

	// ErrAdapter is returned when normalization fails.
	ErrAdapter = errors.New("gates: adapter failed")
)

// Adapter normalizes one gate's captured output into the common findings
// model. Adapters are selected per gate by name and are independent of
// language modules. Unparseable output SHALL produce an explicit error,
// never silently empty findings.
type Adapter interface {
	// Name returns the adapter identifier used in gate definitions.
	Name() string

	// Parse normalizes the captured output of a gate run into findings.
	// The adapter fills each finding's Source with the gate's
	// executable. Unparseable output returns an error.
	Parse(gate Gate, stdout, stderr string) ([]Finding, error)
}

// Registry resolves adapters by name.
type Registry struct {
	adapters map[string]Adapter
}

// NewRegistry returns a registry holding exactly the given adapters.
// Duplicate adapter names are rejected.
func NewRegistry(adapters ...Adapter) (*Registry, error) {
	registry := &Registry{
		adapters: make(map[string]Adapter, len(adapters)),
	}
	for _, adapter := range adapters {
		if _, exists := registry.adapters[adapter.Name()]; exists {
			return nil, fmt.Errorf("%w: %q", ErrDuplicateAdapter, adapter.Name())
		}
		registry.adapters[adapter.Name()] = adapter
	}
	return registry, nil
}

// Get returns the adapter registered under name, or an ErrUnknownAdapter
// error.
func (r *Registry) Get(name string) (Adapter, error) {
	adapter, ok := r.adapters[name]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownAdapter, name)
	}
	return adapter, nil
}

// Normalize resolves the gate's adapter, parses the captured output and
// returns the result with the findings attached. Adapter resolution and
// parse failures become the result's infrastructure error: unparseable
// output is never silently reported as zero findings.
func Normalize(gate Gate, result Result, registry *Registry) Result {
	adapter, err := registry.Get(gate.Adapter)
	if err != nil {
		result.Err = fmt.Errorf("gates: gate %q: %w", gate.Name, err)
		return result
	}
	findings, err := adapter.Parse(gate, result.Stdout, result.Stderr)
	if err != nil {
		result.Err = fmt.Errorf("gates: gate %q adapter %q: %w", gate.Name, gate.Adapter, err)
		return result
	}
	result.Findings = findings
	return result
}

// Names lists registered adapters in stable order.
func (r *Registry) Names() []string { return slices.Sorted(maps.Keys(r.adapters)) }
