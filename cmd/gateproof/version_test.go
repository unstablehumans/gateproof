package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
)

func TestVersionCommandPrintsEngineAndCatalogVersions(t *testing.T) {
	root := newRootCommand()

	out := &bytes.Buffer{}
	root.SetOut(out)
	root.SetErr(out)
	root.SetArgs([]string{"version"})

	err := root.Execute()
	if err != nil {
		t.Fatalf("version command failed: %v", err)
	}

	got := out.String()
	if !strings.Contains(got, domain.EngineVersion) {
		t.Errorf("version output %q does not contain engine version %q", got, domain.EngineVersion)
	}
	if !strings.Contains(got, domain.CatalogVersion) {
		t.Errorf("version output %q does not contain catalog version %q", got, domain.CatalogVersion)
	}
}
