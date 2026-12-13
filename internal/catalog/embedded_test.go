package catalog_test

import (
	"slices"
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
)

func TestEmbeddedReturnsValidCatalog(t *testing.T) {
	built, err := catalog.Embedded()
	if err != nil {
		t.Fatalf("Embedded failed: %v", err)
	}

	if got := built.Version(); got != domain.CatalogVersion {
		t.Errorf("Embedded version = %q, want %q", got, domain.CatalogVersion)
	}

	if got := built.All(); len(got) == 0 {
		t.Error("Embedded catalog is empty, want built-in scenarios")
	}
}

func TestEmbeddedIsDeterministic(t *testing.T) {
	first, err := catalog.Embedded()
	if err != nil {
		t.Fatalf("Embedded failed: %v", err)
	}
	second, err := catalog.Embedded()
	if err != nil {
		t.Fatalf("Embedded failed: %v", err)
	}

	if !slices.Equal(scenarioIDs(first.All()), scenarioIDs(second.All())) {
		t.Error("Embedded catalog content differs between calls")
	}
}
