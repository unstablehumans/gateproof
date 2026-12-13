// Package app is the composition root: the only package that imports
// concrete language modules and wires the engine together for the CLI,
// TUI and Web frontends.
package app

import (
	"github.com/unstablehumans/gateproof/internal/language"
	"github.com/unstablehumans/gateproof/internal/language/golang"
)

// NewLanguageRegistry returns the registry holding every supported
// language module.
func NewLanguageRegistry() (*language.Registry, error) {
	return language.NewRegistry(golang.Module{})
}
