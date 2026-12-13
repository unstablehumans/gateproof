package gates_test

import (
	"testing"

	"github.com/unstablehumans/gateproof/internal/gates"
)

// Pinned go vet coverage: go vet (go1.26.0) emits Go diagnostic lines on
// stderr, which the text adapter normalizes; custom commands integrate
// through the pattern adapter with a user-declared expression (see
// pattern_test.go). No dedicated adapters exist for either integration —
// diagnostic-shaped output is covered by text, everything else by
// pattern — so this test pins the go vet output shape the text adapter
// must keep normalizing.

func TestTextAdapterNormalizesPinnedGoVetOutput(t *testing.T) {
	const executable = "/approved/go"
	stderr := loadFixture(t, "govet-1.26.0-stderr.txt")
	gate := gates.Gate{Name: "vet", Executable: executable, Scope: "."}

	findings, err := gates.TextAdapter{}.Parse(gate, "", stderr)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	want := []gates.Finding{{
		File:    "internal/gateproof/qlt001/unreachable.go",
		Line:    6,
		Message: "unreachable code",
		Source:  executable,
	}}
	if len(findings) != len(want) {
		t.Fatalf("Parse() findings = %+v, want %+v", findings, want)
	}
	for i, expected := range want {
		if findings[i] != expected {
			t.Errorf("finding[%d] = %+v, want %+v", i, findings[i], expected)
		}
	}
}
