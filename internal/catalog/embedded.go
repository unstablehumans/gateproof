package catalog

import "github.com/unstablehumans/gateproof/internal/domain"

// Embedded returns the built-in scenario catalog, embedded in the binary.
func Embedded() (*Catalog, error) {
	return New(domain.CatalogVersion, scenarios())
}
