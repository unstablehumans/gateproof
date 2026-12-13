package mutation_test

import (
	"testing"

	"github.com/unstablehumans/gateproof/internal/mutation"
)

func TestSyntheticSecretValuesAreMarkers(t *testing.T) {
	tests := []struct {
		name       string
		scenarioID string
		secret     string
		expected   string
	}{
		{
			name:       "api key marker",
			scenarioID: "SECRET-001",
			secret:     "APIKey",
			expected:   "gp-secret-001-apikey",
		},
		{
			name:       "password marker",
			scenarioID: "SECRET-002",
			secret:     "Password",
			expected:   "gp-secret-002-password",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := mutation.SyntheticSecret(tt.scenarioID, tt.secret); got != tt.expected {
				t.Errorf("SyntheticSecret(%q, %q) = %q, want %q", tt.scenarioID, tt.secret, got, tt.expected)
			}
		})
	}
}

func TestSyntheticSecretIsDeterministic(t *testing.T) {
	first := mutation.SyntheticSecret("SECRET-001", "APIKey")
	second := mutation.SyntheticSecret("SECRET-001", "APIKey")
	if first != second {
		t.Errorf("SyntheticSecret differs between calls: %q vs %q", first, second)
	}
}

func TestSyntheticSecretDiffersPerScenarioAndName(t *testing.T) {
	base := mutation.SyntheticSecret("SECRET-001", "APIKey")

	if other := mutation.SyntheticSecret("SECRET-002", "APIKey"); other == base {
		t.Errorf("secrets of different scenarios are equal: %q", base)
	}
	if other := mutation.SyntheticSecret("SECRET-001", "Password"); other == base {
		t.Errorf("secrets of different names are equal: %q", base)
	}
}

func TestSecretsBuildsMapForNames(t *testing.T) {
	secrets := mutation.Secrets("SECRET-001", "APIKey", "Password")

	if len(secrets) != 2 {
		t.Fatalf("Secrets returned %d entries, want 2", len(secrets))
	}
	for _, name := range []string{"APIKey", "Password"} {
		want := mutation.SyntheticSecret("SECRET-001", name)
		if got := secrets[name]; got != want {
			t.Errorf("Secrets[%q] = %q, want %q", name, got, want)
		}
	}
}
