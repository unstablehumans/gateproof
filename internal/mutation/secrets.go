package mutation

import (
	"fmt"
	"strings"
)

// SyntheticSecret returns the fixed synthetic marker value for one
// secret name of a scenario. The value is derived from the scenario
// identifier and the name only, never from real secret material, and is
// stable for the same inputs.
func SyntheticSecret(scenarioID, name string) string {
	return fmt.Sprintf("gp-%s-%s", strings.ToLower(scenarioID), strings.ToLower(name))
}

// Secrets builds the rendering secrets map for the given names, each
// value a fixed synthetic marker for the scenario.
func Secrets(scenarioID string, names ...string) map[string]string {
	secrets := make(map[string]string, len(names))
	for _, name := range names {
		secrets[name] = SyntheticSecret(scenarioID, name)
	}
	return secrets
}
