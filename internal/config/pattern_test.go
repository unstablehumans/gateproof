package config_test

import (
	"errors"
	"testing"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

// patternGate declares a pattern-adapter gate with the given regular
// expression as its pattern.
func patternGate(pattern string) string {
	return "version: 1\ngates: [{name: scan, executable: tool, adapter: pattern, " +
		"findings: stdout, timeout: 1m, pattern: '" + pattern + "', " +
		"success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}]"
}

// textGateWithPattern declares a text-adapter gate that also carries a
// pattern.
func textGateWithPattern(pattern string) string {
	return "version: 1\ngates: [{name: scan, executable: tool, adapter: text, " +
		"findings: stdout, timeout: 1m, pattern: '" + pattern + "', " +
		"success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}]"
}

func TestPatternOptionValidation(t *testing.T) {
	validPattern := `(?P<file>[^:]+):(?P<line>[0-9]+): (?P<rule>[a-z]+): (?P<message>.*)`

	tests := []struct {
		name    string
		gate    string
		wantKey string
	}{
		{
			name:    "pattern on another adapter is rejected",
			gate:    textGateWithPattern(validPattern),
			wantKey: "pattern_adapter",
		},
		{
			name:    "uncompilable pattern is rejected",
			gate:    patternGate(`[unclosed(`),
			wantKey: "pattern_compile",
		},
		{
			name:    "missing message group is rejected",
			gate:    patternGate(`(?P<file>[^:]+):(?P<line>[0-9]+)`),
			wantKey: "pattern_groups",
		},
		{
			name:    "missing file group is rejected",
			gate:    patternGate(`(?P<line>[0-9]+): (?P<message>.*)`),
			wantKey: "pattern_groups",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := parse(tt.gate)
			var diagnostic *config.Diagnostic
			if !errors.As(err, &diagnostic) {
				t.Fatalf("parse() error = %v, want a diagnostic", err)
			}
			if diagnostic.Field != "gates[0].pattern" {
				t.Fatalf("diagnostic field = %s, want gates[0].pattern", diagnostic.Field)
			}
			if diagnostic.Reason != tt.wantKey {
				t.Fatalf("diagnostic reason = %s, want %s", diagnostic.Reason, tt.wantKey)
			}
		})
	}
}

func TestPatternSurvivesLoading(t *testing.T) {
	pattern := `(?P<file>[^:]+):(?P<line>[0-9]+): (?P<rule>[a-z]+): (?P<message>.*)`

	c, err := parse(patternGate(pattern))
	if err != nil {
		t.Fatalf("parse() error = %v", err)
	}
	if len(c.Gates) != 1 {
		t.Fatalf("gates = %d, want 1", len(c.Gates))
	}
	gate := c.Gates[0]
	if gate.Adapter != "pattern" {
		t.Fatalf("adapter = %q, want pattern", gate.Adapter)
	}
	if gate.Pattern != pattern {
		t.Fatalf("pattern = %q, want the declared expression %q", gate.Pattern, pattern)
	}
}

// TestPatternAdapterWithoutPatternDocumentsLoadBehavior pins that a
// pattern-adapter gate without a declared pattern loads: the adapter
// reports the unusable gate at run time instead of the configuration
// layer guessing adapter requirements.
func TestPatternAdapterWithoutPatternDocumentsLoadBehavior(t *testing.T) {
	document := "version: 1\ngates: [{name: scan, executable: tool, adapter: pattern, " +
		"findings: stdout, timeout: 1m, success: {exit_codes: [0]}, blocking: {exit_codes: [1]}}]"

	c, err := parse(document)
	if err != nil {
		t.Fatalf("parse() error = %v", err)
	}
	if c.Gates[0].Pattern != "" {
		t.Fatalf("pattern = %q, want empty", c.Gates[0].Pattern)
	}
}

func TestPatternDiagnosticsAreLocalized(t *testing.T) {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"pattern_adapter", "pattern_compile", "pattern_groups"} {
		en := translator.Message("en", "config."+key)
		ru := translator.Message("ru", "config."+key)
		if en == "" || en == "config."+key {
			t.Fatalf("english message for config.%s is missing", key)
		}
		if ru == "" || ru == "config."+key {
			t.Fatalf("russian message for config.%s is missing", key)
		}
		if en == ru {
			t.Fatalf("config.%s is not localized: %q", key, en)
		}
	}
}
