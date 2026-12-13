package gates

import (
	"strings"

	"github.com/unstablehumans/gateproof/internal/domain"
)

// MapSeverity maps a tool-reported severity name onto the domain
// severity. Recognized names (golangci-lint's low, medium, high and
// critical, case-insensitive) map directly. Unrecognized or absent
// values stay unknown: severity is report metadata, never an evaluation
// input, so an unmapped name never fails a run.
func MapSeverity(name string) domain.Severity {
	switch strings.ToLower(strings.TrimSpace(name)) {
	case "critical":
		return domain.SeverityCritical
	case "high":
		return domain.SeverityHigh
	case "medium":
		return domain.SeverityMedium
	case "low":
		return domain.SeverityLow
	default:
		return domain.SeverityUnknown
	}
}
