package catalog_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/unstablehumans/gateproof/internal/catalog"
	"github.com/unstablehumans/gateproof/internal/domain"
)

// fixtureScenarios returns three valid scenarios in unsorted order.
func fixtureScenarios() []catalog.Scenario {
	cryptoWeak := validScenario()

	cryptoOutdated := validScenario()
	cryptoOutdated.ID = "CRYPTO-002"
	cryptoOutdated.Severity = domain.SeverityCritical
	cryptoOutdated.Optional = true

	tlsHTTP := validScenario()
	tlsHTTP.ID = "TLS-001"
	tlsHTTP.Category = domain.CategoryTLS

	return []catalog.Scenario{tlsHTTP, cryptoOutdated, cryptoWeak}
}

func TestNewSortsScenariosByID(t *testing.T) {
	built, err := catalog.New("1.0.0", fixtureScenarios())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	got := built.All()
	expected := []string{"CRYPTO-001", "CRYPTO-002", "TLS-001"}
	actual := scenarioIDs(got)
	if !slices.Equal(actual, expected) {
		t.Errorf("All() order = %v, want %v", actual, expected)
	}
}

func TestNewRejectsInvalidScenarios(t *testing.T) {
	scenarios := fixtureScenarios()
	scenarios[0].ID = ""

	_, err := catalog.New("1.0.0", scenarios)
	if err == nil {
		t.Fatal("New accepted invalid scenarios, want error")
	}
}

func TestNewRejectsEmptyVersion(t *testing.T) {
	_, err := catalog.New("", fixtureScenarios())
	if err == nil {
		t.Fatal("New accepted an empty catalog version, want error")
	}
}

func TestCatalogVersionIsExposed(t *testing.T) {
	built, err := catalog.New("2.3.4", fixtureScenarios())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	if got := built.Version(); got != "2.3.4" {
		t.Errorf("Version() = %q, want %q", got, "2.3.4")
	}
}

func TestQueriesAreDeterministic(t *testing.T) {
	built, err := catalog.New("1.0.0", fixtureScenarios())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	check := func(name string, query func() []catalog.Scenario) {
		t.Run(name, func(t *testing.T) {
			first := scenarioIDs(query())
			second := scenarioIDs(query())
			if !slices.Equal(first, second) {
				t.Errorf("repeated query differs: %v vs %v", first, second)
			}
		})
	}

	check("all", built.All)
	check("category", func() []catalog.Scenario { return built.ByCategory(domain.CategoryCrypto) })
	check("severity", func() []catalog.Scenario { return built.BySeverity(domain.SeverityHigh) })
}

func TestQueriesAreStableAcrossCatalogInstances(t *testing.T) {
	first, err := catalog.New("1.0.0", fixtureScenarios())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}
	second, err := catalog.New("1.0.0", fixtureScenarios())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	if !slices.Equal(scenarioIDs(first.All()), scenarioIDs(second.All())) {
		t.Error("All() differs between catalogs built from the same scenarios")
	}
}

func TestByID(t *testing.T) {
	built, err := catalog.New("1.0.0", fixtureScenarios())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	got, err := built.ByID("CRYPTO-002")
	if err != nil {
		t.Fatalf("ByID failed: %v", err)
	}
	if got.ID != "CRYPTO-002" {
		t.Errorf("ByID returned %q, want CRYPTO-002", got.ID)
	}

	_, err = built.ByID("BOGUS-999")
	if !errors.Is(err, catalog.ErrScenarioNotFound) {
		t.Errorf("ByID unknown error = %v, want ErrScenarioNotFound", err)
	}
}

func TestByCategory(t *testing.T) {
	built, err := catalog.New("1.0.0", fixtureScenarios())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	got := built.ByCategory(domain.CategoryCrypto)
	expected := []string{"CRYPTO-001", "CRYPTO-002"}
	if actual := scenarioIDs(got); !slices.Equal(actual, expected) {
		t.Errorf("ByCategory(CRYPTO) = %v, want %v", actual, expected)
	}

	if got := built.ByCategory(domain.CategoryConc); len(got) != 0 {
		t.Errorf("ByCategory(CONC) = %v, want empty", scenarioIDs(got))
	}
}

func TestBySeverity(t *testing.T) {
	built, err := catalog.New("1.0.0", fixtureScenarios())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	got := built.BySeverity(domain.SeverityHigh)
	expected := []string{"CRYPTO-001", "TLS-001"}
	if actual := scenarioIDs(got); !slices.Equal(actual, expected) {
		t.Errorf("BySeverity(high) = %v, want %v", actual, expected)
	}
}

func TestByProfile(t *testing.T) {
	built, err := catalog.New("1.0.0", fixtureScenarios())
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	standard, err := built.ByProfile(catalog.ProfileStandard)
	if err != nil {
		t.Fatalf("ByProfile(standard) failed: %v", err)
	}
	expected := []string{"CRYPTO-001", "TLS-001"}
	if actual := scenarioIDs(standard); !slices.Equal(actual, expected) {
		t.Errorf("ByProfile(standard) = %v, want %v", actual, expected)
	}

	extended, err := built.ByProfile(catalog.ProfileExtended)
	if err != nil {
		t.Fatalf("ByProfile(extended) failed: %v", err)
	}
	expected = []string{"CRYPTO-001", "CRYPTO-002", "TLS-001"}
	if actual := scenarioIDs(extended); !slices.Equal(actual, expected) {
		t.Errorf("ByProfile(extended) = %v, want %v", actual, expected)
	}

	_, err = built.ByProfile(catalog.ProfileUnknown)
	if err == nil {
		t.Error("ByProfile(unknown) succeeded, want error")
	}
}

func scenarioIDs(scenarios []catalog.Scenario) []string {
	ids := make([]string, 0, len(scenarios))
	for _, scenario := range scenarios {
		ids = append(ids, scenario.ID)
	}
	return ids
}
