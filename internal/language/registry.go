package language

import (
	"errors"
	"fmt"
	"slices"

	"github.com/unstablehumans/gateproof/internal/domain"
)

var (
	// ErrUnsupportedLanguage is returned when a language identifier is
	// requested that has no registered module. No fallback to another
	// language happens.
	ErrUnsupportedLanguage = errors.New("language: unsupported language")

	// ErrDuplicateLanguage is returned when two modules are registered
	// with the same language identifier.
	ErrDuplicateLanguage = errors.New("language: duplicate language registration")
)

// Registry is the static language module registry, populated explicitly at
// composition time. Dynamic loading of language modules is not supported.
type Registry struct {
	modules map[domain.LanguageID]Module
}

// NewRegistry returns a registry holding exactly the given modules.
// Modules must return valid language identifiers, the reserved
// language-agnostic identifier cannot be registered, and duplicate
// identifiers are rejected.
func NewRegistry(modules ...Module) (*Registry, error) {
	registry := &Registry{
		modules: make(map[domain.LanguageID]Module, len(modules)),
	}
	for _, module := range modules {
		id := module.Language()
		if err := id.Validate(); err != nil {
			return nil, fmt.Errorf("language: module registration: %w", err)
		}
		if id.IsAgnostic() {
			return nil, fmt.Errorf(
				"language: module registration: %q is reserved and cannot be registered",
				string(id),
			)
		}
		if _, exists := registry.modules[id]; exists {
			return nil, fmt.Errorf("%w: %q", ErrDuplicateLanguage, string(id))
		}
		registry.modules[id] = module
	}
	return registry, nil
}

// Supported returns the identifiers of all registered languages in sorted
// order.
func (r *Registry) Supported() []domain.LanguageID {
	supported := make([]domain.LanguageID, 0, len(r.modules))
	for id := range r.modules {
		supported = append(supported, id)
	}
	slices.Sort(supported)
	return supported
}

// Get returns the module registered for the language identifier, or an
// ErrUnsupportedLanguage error when no module is registered for it.
func (r *Registry) Get(id domain.LanguageID) (Module, error) {
	module, ok := r.modules[id]
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedLanguage, string(id))
	}
	return module, nil
}
