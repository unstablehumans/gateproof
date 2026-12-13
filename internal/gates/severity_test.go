package gates_test

import (
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/gates"
)

func TestMapSeverityRecognizesGolangCILintNames(t *testing.T) {
	tests := []struct {
		name string
		want domain.Severity
	}{
		{name: "low", want: domain.SeverityLow},
		{name: "medium", want: domain.SeverityMedium},
		{name: "high", want: domain.SeverityHigh},
		{name: "critical", want: domain.SeverityCritical},
		// golangci-lint severity names are case-insensitive; tools and
		// users mix cases in their configurations.
		{name: "Medium", want: domain.SeverityMedium},
		{name: " HIGH ", want: domain.SeverityHigh},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := gates.MapSeverity(tt.name); got != tt.want {
				t.Fatalf("MapSeverity(%q) = %v, want %v", tt.name, got, tt.want)
			}
		})
	}
}

func TestMapSeverityLeavesUnknownValuesUnknown(t *testing.T) {
	for _, name := range []string{"", "info", "catastrophic", "SEVERE", "n/a"} {
		if got := gates.MapSeverity(name); got != domain.SeverityUnknown {
			t.Fatalf("MapSeverity(%q) = %v, want unknown and no error", name, got)
		}
	}
}
