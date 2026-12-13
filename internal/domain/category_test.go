package domain

import "testing"

func TestParseCategory(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  Category
		expectErr bool
	}{
		{name: "crypto", input: "CRYPTO", expected: CategoryCrypto},
		{name: "tls", input: "TLS", expected: CategoryTLS},
		{name: "secret", input: "SECRET", expected: CategorySecret},
		{name: "leak", input: "LEAK", expected: CategoryLeak},
		{name: "injection", input: "INJ", expected: CategoryInj},
		{name: "reliability", input: "REL", expected: CategoryRel},
		{name: "concurrency", input: "CONC", expected: CategoryConc},
		{name: "quality", input: "QLT", expected: CategoryQlt},
		{name: "unknown category", input: "BOGUS", expectErr: true},
		{name: "empty category", input: "", expectErr: true},
		{name: "lowercase category", input: "crypto", expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseCategory(tt.input)
			if tt.expectErr {
				if err == nil {
					t.Fatalf("ParseCategory(%q) succeeded with %v, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseCategory(%q) failed: %v", tt.input, err)
			}
			if got != tt.expected {
				t.Errorf("ParseCategory(%q) = %v, want %v", tt.input, got, tt.expected)
			}
		})
	}
}

func TestCategoryString(t *testing.T) {
	names := []string{"CRYPTO", "TLS", "SECRET", "LEAK", "INJ", "REL", "CONC", "QLT"}

	for _, name := range names {
		t.Run(name, func(t *testing.T) {
			category, err := ParseCategory(name)
			if err != nil {
				t.Fatalf("ParseCategory(%q) failed: %v", name, err)
			}
			if got := category.String(); got != name {
				t.Errorf("Category.String() = %q, want %q", got, name)
			}
		})
	}
}
