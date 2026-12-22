package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/i18n"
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

func TestDistributionVersion(t *testing.T) {
	for _, tc := range []struct{ locale, label string }{{"en", "CLI release"}, {"ru", "Выпуск CLI"}} {
		for _, tag := range []string{"", "v0.1.1-preview.1"} {
			var out bytes.Buffer
			tr, err := i18n.NewEmbedded()
			if err != nil {
				t.Fatal(err)
			}
			root := newVersionCommand(tr, tag)
			root.Flags().String("locale", "", "")
			root.SetOut(&out)
			root.SetArgs([]string{"--locale", tc.locale})
			if err := root.Execute(); err != nil {
				t.Fatal(err)
			}
			if strings.Contains(out.String(), tc.label+": "+tag) != (tag != "") || !strings.Contains(out.String(), domain.EngineVersion) || !strings.Contains(out.String(), domain.CatalogVersion) {
				t.Fatal(out.String())
			}
		}
	}
}
