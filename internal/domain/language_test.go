package domain

import "testing"

func TestParseLanguageID(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		expected  LanguageID
		expectErr bool
	}{
		{name: "simple identifier", input: "go", expected: LanguageID("go")},
		{name: "synthetic identifier", input: "testlang", expected: LanguageID("testlang")},
		{name: "hyphenated identifier", input: "javascript-node", expected: LanguageID("javascript-node")},
		{name: "reserved agnostic identifier", input: "agnostic", expected: LanguageAgnostic},
		{name: "empty identifier", input: "", expectErr: true},
		{name: "uppercase rejected", input: "Go", expectErr: true},
		{name: "leading digit rejected", input: "1go", expectErr: true},
		{name: "leading hyphen rejected", input: "-go", expectErr: true},
		{name: "space rejected", input: "go lang", expectErr: true},
		{name: "special character rejected", input: "go!", expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseLanguageID(tt.input)
			if tt.expectErr {
				if err == nil {
					t.Fatalf("ParseLanguageID(%q) succeeded with %q, want error", tt.input, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("ParseLanguageID(%q) failed: %v", tt.input, err)
			}
			if got != tt.expected {
				t.Errorf("ParseLanguageID(%q) = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestLanguageIDAgnostic(t *testing.T) {
	if !LanguageAgnostic.IsAgnostic() {
		t.Errorf("LanguageAgnostic.IsAgnostic() = false, want true")
	}
	if LanguageID("go").IsAgnostic() {
		t.Errorf("LanguageID(\"go\").IsAgnostic() = true, want false")
	}
}

func TestLanguageIDValidate(t *testing.T) {
	tests := []struct {
		name      string
		input     LanguageID
		expectErr bool
	}{
		{name: "valid identifier", input: LanguageID("go")},
		{name: "empty identifier", input: LanguageID(""), expectErr: true},
		{name: "uppercase identifier", input: LanguageID("Golang"), expectErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.input.Validate()
			if tt.expectErr && err == nil {
				t.Fatalf("Validate() on %q succeeded, want error", tt.input)
			}
			if !tt.expectErr && err != nil {
				t.Fatalf("Validate() on %q failed: %v", tt.input, err)
			}
		})
	}
}
