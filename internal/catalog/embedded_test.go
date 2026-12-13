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

// TestEmbeddedCatalogShipsTheFirstScenarios verifies the built-in set:
// the five change-04 scenarios are present in identifier order, the set
// validates at load time and profile queries stay deterministic.
func TestEmbeddedCatalogShipsTheFirstScenarios(t *testing.T) {
	built, err := catalog.Embedded()
	if err != nil {
		t.Fatalf("Embedded failed: %v", err)
	}

	want := []string{"CRYPTO-001", "INJ-002", "QLT-001", "REL-001", "TLS-001"}
	got := []string{}
	for _, scenario := range built.All() {
		got = append(got, scenario.ID)
	}
	if !slices.Equal(got, want) {
		t.Fatalf("embedded scenarios = %v, want %v", got, want)
	}

	standard, err := built.ByProfile(catalog.ProfileStandard)
	if err != nil {
		t.Fatalf("ByProfile(standard) failed: %v", err)
	}
	again, err := built.ByProfile(catalog.ProfileStandard)
	if err != nil {
		t.Fatalf("ByProfile(standard) failed: %v", err)
	}
	if !slices.Equal(scenarioIDs(standard), scenarioIDs(again)) {
		t.Error("profile queries are not deterministic")
	}
	if len(standard) != len(want) {
		t.Errorf("standard profile = %d scenarios, want %d", len(standard), len(want))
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
