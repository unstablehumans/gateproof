package i18n_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/evaluator"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

func TestResolveLocaleExplicitChoiceWins(t *testing.T) {
	tests := []struct {
		name       string
		explicit   string
		configured string
		expected   string
	}{
		{
			name:       "explicit russian wins over english configuration",
			explicit:   "ru",
			configured: "en",
			expected:   "ru",
		},
		{
			name:       "explicit english wins over russian configuration",
			explicit:   "en",
			configured: "ru",
			expected:   "en",
		},
		{
			name:       "explicit wins even when unknown to the bundles",
			explicit:   "de",
			configured: "ru",
			expected:   "de",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := i18n.ResolveLocale(tt.explicit, tt.configured); got != tt.expected {
				t.Errorf("ResolveLocale(%q, %q) = %q, want %q",
					tt.explicit, tt.configured, got, tt.expected)
			}
		})
	}
}

func TestResolveLocaleEnglishDefault(t *testing.T) {
	if got := i18n.ResolveLocale("", ""); got != i18n.DefaultLocale {
		t.Errorf("ResolveLocale(\"\", \"\") = %q, want %q", got, i18n.DefaultLocale)
	}
}

func TestResolveLocaleUsesConfigurationWithoutExplicitChoice(t *testing.T) {
	if got := i18n.ResolveLocale("", "ru"); got != "ru" {
		t.Errorf("ResolveLocale(\"\", \"ru\") = %q, want ru", got)
	}
}

func TestResolveLocaleNormalizesCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{input: "RU", expected: "ru"},
		{input: "en", expected: "en"},
		{input: "Ru", expected: "ru"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			if got := i18n.ResolveLocale(tt.input, ""); got != tt.expected {
				t.Errorf("ResolveLocale(%q, \"\") = %q, want %q", tt.input, got, tt.expected)
			}
		})
	}
}

func TestVerdictNamesAndScenarioIDsStayUntranslatedInRussianOutput(t *testing.T) {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatalf("NewEmbedded failed: %v", err)
	}

	message := translator.Message("ru", "progress.scenario.completed")
	rendered := fmt.Sprintf(message, "CRYPTO-001", evaluator.VerdictBlocked.String())

	if !strings.Contains(rendered, "CRYPTO-001") {
		t.Errorf("russian output %q lost the scenario identifier", rendered)
	}
	if !strings.Contains(rendered, "BLOCKED") {
		t.Errorf("russian output %q localized the verdict name, want BLOCKED unchanged", rendered)
	}
	if !strings.Contains(message, "%s") || !strings.ContainsAny(message, "А-Яа-яЁё") {
		t.Errorf("message %q is not a russian template with placeholders", message)
	}
}
