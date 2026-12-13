package app_test

import (
	"slices"
	"testing"

	"github.com/unstablehumans/gateproof/internal/app"
	"github.com/unstablehumans/gateproof/internal/domain"
)

func TestLanguageRegistryIncludesGo(t *testing.T) {
	registry, err := app.NewLanguageRegistry()
	if err != nil {
		t.Fatalf("NewLanguageRegistry failed: %v", err)
	}

	supported := registry.Supported()
	expected := []domain.LanguageID{"go"}
	if !slices.Equal(supported, expected) {
		t.Errorf("Supported() = %v, want %v", supported, expected)
	}

	module, err := registry.Get(domain.LanguageID("go"))
	if err != nil {
		t.Fatalf("Get(go) failed: %v", err)
	}
	if got := module.Language(); got != domain.LanguageID("go") {
		t.Errorf("registered module language = %q, want %q", string(got), "go")
	}
}
