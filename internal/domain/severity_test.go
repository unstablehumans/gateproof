package domain

import "testing"

func TestParseSeverity(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  Severity
		expectErr bool
	}{
		{name: "critical", input: "critical", expected: SeverityCritical},
		{name: "high", input: "high", expected: SeverityHigh},
		{name: "medium", input: "medium", expected: SeverityMedium},
		{name: "low", input: "low", expected: SeverityLow},
		{name: "unknown severity", input: "bogus", expectErr: true},
		{name: "empty severity", input: "", expectErr: true},
		{name: "uppercase severity", input: "CRITICAL", expectErr: true},
		{name: "info severity", input: "info", expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseSeverity(tt.input)
			if tt.expectErr {
				if err == nil {
					t.Fatalf("ParseSeverity(%q) succeeded with %v, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseSeverity(%q) failed: %v", tt.input, err)
			}
			if got != tt.expected {
				t.Errorf("ParseSeverity(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestSeverityString(t *testing.T) {
	names := []string{"critical", "high", "medium", "low"}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			severity, err := ParseSeverity(name)
			if err != nil {
				t.Fatalf("ParseSeverity(%q) failed: %v", name, err)
			}
			if got := severity.String(); got != name {
				t.Errorf("Severity.String() = %q, want %q", got, name)
			}
		})
	}
}
