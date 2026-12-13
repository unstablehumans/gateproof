package gates_test

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/unstablehumans/gateproof/internal/gates"
)

// fakeAdapter normalizes lines of "file:line:rule:message" into findings,
// like a minimal text adapter.
type fakeAdapter struct{}

func (fakeAdapter) Name() string { return "fake" }

func (fakeAdapter) Parse(gate gates.Gate, stdout, _ string) ([]gates.Finding, error) {
	findings := []gates.Finding{}
	for _, line := range strings.Split(stdout, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, ":", 4)
		if len(parts) != 4 {
			return nil, fmt.Errorf("fake adapter: unparseable line %q", line)
		}
		lineNumber, err := strconv.Atoi(parts[1])
		if err != nil {
			return nil, fmt.Errorf("fake adapter: unparseable line number in %q", line)
		}
		findings = append(findings, gates.Finding{
			File:    parts[0],
			Line:    lineNumber,
			Rule:    parts[2],
			Message: parts[3],
			Source:  gate.Executable,
		})
	}
	return findings, nil
}

func TestNormalizeProducesFindings(t *testing.T) {
	registry := newFakeRegistry(t)
	gate := validGate()
	gate.Adapter = "fake"
	gate.Executable = "golangci-lint"
	result := gates.NewResult("lint", 1, "src/main.go:42:G401:weak hash\nsrc/util.go:7:G402:bad rand\n", "", time.Second, nil)

	normalized := gates.Normalize(gate, result, registry)

	if normalized.Err != nil {
		t.Fatalf("Normalize failed: %v", normalized.Err)
	}
	expected := []gates.Finding{
		{File: "src/main.go", Line: 42, Rule: "G401", Message: "weak hash", Source: "golangci-lint"},
		{File: "src/util.go", Line: 7, Rule: "G402", Message: "bad rand", Source: "golangci-lint"},
	}
	if !slices.Equal(normalized.Findings, expected) {
		t.Errorf("Findings = %v, want %v", normalized.Findings, expected)
	}
}

func TestNormalizeUnparseableOutputIsExplicitError(t *testing.T) {
	registry := newFakeRegistry(t)
	gate := validGate()
	gate.Adapter = "fake"
	result := gates.NewResult("lint", 1, "complete garbage with no structure", "", time.Second, nil)

	normalized := gates.Normalize(gate, result, registry)

	if normalized.Err == nil {
		t.Fatal("Normalize silently accepted unparseable output, want explicit error")
	}
	if len(normalized.Findings) != 0 {
		t.Errorf("unparseable output produced %d findings, want 0", len(normalized.Findings))
	}
	if normalized.Completed() {
		t.Error("result with adapter error counts as completed, want not completed")
	}
}

func TestNormalizeUnknownAdapterIsExplicitError(t *testing.T) {
	registry := newFakeRegistry(t)
	gate := validGate()
	gate.Adapter = "missing-adapter"
	result := gates.NewResult("lint", 0, "", "", time.Second, nil)

	normalized := gates.Normalize(gate, result, registry)

	if normalized.Err == nil {
		t.Fatal("Normalize resolved an unknown adapter, want explicit error")
	}
	if !errors.Is(normalized.Err, gates.ErrUnknownAdapter) {
		t.Errorf("Normalize error = %v, want ErrUnknownAdapter", normalized.Err)
	}
}

func TestRegistryResolvesAdaptersByName(t *testing.T) {
	registry, err := gates.NewRegistry(fakeAdapter{})
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	adapter, err := registry.Get("fake")
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}
	if adapter.Name() != "fake" {
		t.Errorf("adapter name = %q, want fake", adapter.Name())
	}
}

func TestRegistryRejectsUnknownAdapter(t *testing.T) {
	registry, err := gates.NewRegistry(fakeAdapter{})
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}

	_, err = registry.Get("sarif")
	if !errors.Is(err, gates.ErrUnknownAdapter) {
		t.Errorf("Get unknown error = %v, want ErrUnknownAdapter", err)
	}
}

func TestRegistryRejectsDuplicateAdapterNames(t *testing.T) {
	_, err := gates.NewRegistry(fakeAdapter{}, fakeAdapter{})
	if !errors.Is(err, gates.ErrDuplicateAdapter) {
		t.Errorf("NewRegistry duplicate error = %v, want ErrDuplicateAdapter", err)
	}
}

func newFakeRegistry(t *testing.T) *gates.Registry {
	t.Helper()

	registry, err := gates.NewRegistry(fakeAdapter{})
	if err != nil {
		t.Fatalf("NewRegistry failed: %v", err)
	}
	return registry
}
