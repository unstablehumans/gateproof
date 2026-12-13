package catalog

import (
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
)

// ErrScenarioNotFound is returned when a scenario identifier is requested
// that the catalog does not contain.
var ErrScenarioNotFound = errors.New("catalog: scenario not found")

// Profile is a scenario selection profile: the standard set, or the
// extended set that additionally includes optional scenarios.
type Profile int

// Selection profiles. ProfileUnknown is the zero value and catches
// uninitialized variables; it is not a valid profile.
const (
	ProfileUnknown Profile = iota
	ProfileStandard
	ProfileExtended
)

// Catalog is a loaded, immutable scenario catalog. Queries return
// scenarios in identifier order and are deterministic: the same catalog
// queried twice returns identical content in identical order.
type Catalog struct {
	version   string
	scenarios []Scenario
}

// New validates the scenario set and returns the catalog with the given
// whole-catalog version. Scenarios are stored sorted by identifier.
func New(version string, scenarios []Scenario) (*Catalog, error) {
	if version == "" {
		return nil, errors.New("catalog: version is empty")
	}
	if err := Validate(scenarios); err != nil {
		return nil, err
	}

	sorted := slices.Clone(scenarios)
	slices.SortFunc(sorted, func(a, b Scenario) int {
		return strings.Compare(a.ID, b.ID)
	})
	return &Catalog{version: version, scenarios: sorted}, nil
}

// Version returns the whole-catalog version.
func (c *Catalog) Version() string {
	return c.version
}

// All returns every scenario in identifier order.
func (c *Catalog) All() []Scenario {
	return slices.Clone(c.scenarios)
}

// ByID returns the scenario with the given identifier, or an
// ErrScenarioNotFound error.
func (c *Catalog) ByID(id string) (Scenario, error) {
	for _, scenario := range c.scenarios {
		if scenario.ID == id {
			return scenario, nil
		}
	}
	return Scenario{}, fmt.Errorf("%w: %q", ErrScenarioNotFound, id)
}

// ByCategory returns the scenarios of the category in identifier order.
func (c *Catalog) ByCategory(category domain.Category) []Scenario {
	return c.filter(func(scenario Scenario) bool {
		return scenario.Category == category
	})
}

// BySeverity returns the scenarios of the severity in identifier order.
func (c *Catalog) BySeverity(severity domain.Severity) []Scenario {
	return c.filter(func(scenario Scenario) bool {
		return scenario.Severity == severity
	})
}

// ByProfile returns the scenarios of the selection profile in identifier
// order. The standard profile excludes optional scenarios; the extended
// profile includes them.
func (c *Catalog) ByProfile(profile Profile) ([]Scenario, error) {
	switch profile {
	case ProfileStandard:
		return c.filter(func(scenario Scenario) bool {
			return !scenario.Optional
		}), nil
	case ProfileExtended:
		return c.filter(func(scenario Scenario) bool {
			return true
		}), nil
	default:
		return nil, fmt.Errorf("catalog: unknown selection profile %d", int(profile))
	}
}

func (c *Catalog) filter(match func(Scenario) bool) []Scenario {
	scenarios := []Scenario{}
	for _, scenario := range c.scenarios {
		if match(scenario) {
			scenarios = append(scenarios, scenario)
		}
	}
	return scenarios
}
