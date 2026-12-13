package domain

import "fmt"

// Severity classifies the impact of a defect scenario. Canonical names are
// stable contract values and are never localized.
type Severity int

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

// ParseSeverity converts a contract name into a Severity.
// Unknown names are rejected.
func ParseSeverity(name string) (Severity, error) {
	switch name {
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
