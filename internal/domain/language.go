package domain

import (
	"fmt"
	"regexp"
)

// LanguageID identifies a language supported by a language module.
// The core engine never branches on concrete identifiers: the set of
// registered languages lives in the language registry.
type LanguageID string

// LanguageAgnostic is the reserved pseudo-identifier for language-agnostic
// scenario implementations. It is addressed by core and catalog logic and
// never registered as a language module.
const LanguageAgnostic LanguageID = "agnostic"

var languageIDPattern = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

// ParseLanguageID converts a raw string into a LanguageID, rejecting
// syntactically invalid identifiers.
func ParseLanguageID(s string) (LanguageID, error) {
	id := LanguageID(s)
	if err := id.Validate(); err != nil {
		return "", err
	}
	return id, nil
}

// Validate reports whether the identifier is syntactically valid:
// a lowercase letter followed by lowercase letters, digits or hyphens.
func (id LanguageID) Validate() error {
	if !languageIDPattern.MatchString(string(id)) {
		return fmt.Errorf("invalid language identifier %q", string(id))
	}
	return nil
}

// IsAgnostic reports whether the identifier is the reserved
// language-agnostic pseudo-identifier.
func (id LanguageID) IsAgnostic() bool {
	return id == LanguageAgnostic
}
