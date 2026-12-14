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

func TestEmbeddedCatalogInventory(t *testing.T) {
	built, err := catalog.Embedded()
	if err != nil {
		t.Fatalf("Embedded failed: %v", err)
	}

	var want []string
	for _, category := range []string{"CONC", "CRYPTO", "INJ", "LEAK", "QLT", "REL", "SECRET", "TLS"} {
		for _, suffix := range []string{"-001", "-002", "-003"} {
			want = append(want, category+suffix)
		}
	}
	extended, err := built.ByProfile(catalog.ProfileExtended)
	if err != nil || !slices.Equal(scenarioIDs(extended), want) {
		t.Fatalf("extended profile = %v, %v", scenarioIDs(extended), err)
	}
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
	if len(standard) != 20 {
		t.Errorf("standard profile = %d scenarios, want %d", len(standard), 20)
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
