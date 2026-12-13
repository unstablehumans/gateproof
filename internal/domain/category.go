package domain

import (
	"encoding/json"
	"fmt"
)

// Category is the defect category of a scenario. The MVP catalog defines
// eight categories. Canonical names are stable contract values and are
// never localized.
type Category int

// MarshalJSON renders the canonical contract name.
func (c Category) MarshalJSON() ([]byte, error) {
	return json.Marshal(c.String())
}

// UnmarshalJSON accepts the canonical contract name.
func (c *Category) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	parsed, err := ParseCategory(name)
	if err != nil {
		return fmt.Errorf("domain: %w", err)
	}
	*c = parsed
	return nil
}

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
