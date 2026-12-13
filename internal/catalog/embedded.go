package catalog

import "github.com/unstablehumans/gateproof/internal/domain"

// embeddedScenarios is the built-in scenario set, embedded in the binary.
// The catalog is populated by roadmap changes 04 and 06; it ships empty in
// the bootstrap change. Adding a scenario is data-only: no core engine
// package changes.
var embeddedScenarios = []Scenario{}

// Embedded returns the built-in scenario catalog.
func Embedded() (*Catalog, error) {
	return New(domain.CatalogVersion, embeddedScenarios)
}
