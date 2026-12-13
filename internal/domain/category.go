package domain

import "fmt"

// Category is the defect category of a scenario. The MVP catalog defines
// eight categories. Canonical names are stable contract values and are
// never localized.
type Category int

// Scenario categories. CategoryUnknown is the zero value and catches
// uninitialized variables; it is not a parseable contract value.
const (
	CategoryUnknown Category = iota
	CategoryCrypto
	CategoryTLS
	CategorySecret
	CategoryLeak
	CategoryInj
	CategoryRel
	CategoryConc
	CategoryQlt
)

// String returns the canonical contract name of the category.
func (c Category) String() string {
	switch c {
	case CategoryCrypto:
		return "CRYPTO"
	case CategoryTLS:
		return "TLS"
	case CategorySecret:
		return "SECRET"
	case CategoryLeak:
		return "LEAK"
	case CategoryInj:
		return "INJ"
	case CategoryRel:
		return "REL"
	case CategoryConc:
		return "CONC"
	case CategoryQlt:
		return "QLT"
	default:
		return "UNKNOWN"
	}
}

// ParseCategory converts a contract name into a Category.
// Unknown names are rejected.
func ParseCategory(name string) (Category, error) {
	switch name {
	case "CRYPTO":
		return CategoryCrypto, nil
	case "TLS":
		return CategoryTLS, nil
	case "SECRET":
		return CategorySecret, nil
	case "LEAK":
		return CategoryLeak, nil
	case "INJ":
		return CategoryInj, nil
	case "REL":
		return CategoryRel, nil
	case "CONC":
		return CategoryConc, nil
	case "QLT":
		return CategoryQlt, nil
	default:
		return CategoryUnknown, fmt.Errorf("unknown category %q", name)
	}
}
