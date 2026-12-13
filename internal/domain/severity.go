package domain

import (
	"encoding/json"
	"fmt"
)

// Severity classifies the impact of a defect scenario. Canonical names are
// stable contract values and are never localized.
type Severity int

// MarshalJSON renders the canonical contract name.
func (s Severity) MarshalJSON() ([]byte, error) {
	return json.Marshal(s.String())
}

// UnmarshalJSON accepts the canonical contract name.
func (s *Severity) UnmarshalJSON(data []byte) error {
	var name string
	if err := json.Unmarshal(data, &name); err != nil {
		return err
	}
	parsed, err := ParseSeverity(name)
	if err != nil {
		return fmt.Errorf("domain: %w", err)
	}
	*s = parsed
	return nil
}

// Severity levels. SeverityUnknown is the zero value and catches
// uninitialized variables; it is not a parseable contract value.
const (
	SeverityUnknown Severity = iota
	SeverityCritical
	SeverityHigh
	SeverityMedium
	SeverityLow
)

// String returns the canonical contract name of the severity.
func (s Severity) String() string {
	switch s {
	case SeverityCritical:
		return "critical"
	case SeverityHigh:
		return "high"
	case SeverityMedium:
		return "medium"
	case SeverityLow:
		return "low"
	default:
		return "unknown"
	}
}

// ParseSeverity converts a contract name into a Severity. The name
// "unknown" is the canonical name of unclassified severities; every other
// unknown name is rejected.
func ParseSeverity(name string) (Severity, error) {
	switch name {
	case "unknown":
		return SeverityUnknown, nil
	case "critical":
		return SeverityCritical, nil
	case "high":
		return SeverityHigh, nil
	case "medium":
		return SeverityMedium, nil
	case "low":
		return SeverityLow, nil
	default:
		return SeverityUnknown, fmt.Errorf("unknown severity %q", name)
	}
}
