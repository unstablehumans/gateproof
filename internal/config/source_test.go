package config_test

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/config"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

func TestSourceSettings(t *testing.T) {
	for _, tc := range []struct {
		name, body       string
		include, exclude []string
	}{
		{name: "omitted"},
		{name: "empty mapping", body: "source: {}"},
		{name: "empty exclude", body: "source: {exclude: []}"},
		{name: "subtract", body: "source: {exclude: [testdata]}", exclude: []string{"testdata"}},
		{
			name:    "literal overlapping roots",
			body:    "source: {include: [lib, lib/core, Lib, .golangci.yml], exclude: [lib/tmp, library, lib/core/tmp]}",
			include: []string{"lib", "lib/core", "Lib", ".golangci.yml"},
			exclude: []string{"lib/tmp", "library", "lib/core/tmp"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := parse("version: 1\n" + tc.body)
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(cfg.Source.Include, tc.include) || !slices.Equal(cfg.Source.Exclude, tc.exclude) {
				t.Fatalf("scope = %+v", cfg.Source)
			}
		})
	}
}

func TestInvalidSourceSettings(t *testing.T) {
	tr, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ name, body, field string }{
		{"null", "null", "source"},
		{"wrong type", "[]", "source"},
		{"unknown key", "{gp-synthetic: []}", "source"},
		{"duplicate key", "{exclude: [], exclude: []}", "source.exclude"},
		{"empty include", "{include: []}", "source.include"},
		{"null include", "{include: null}", "source.include"},
		{"null exclude", "{exclude: null}", "source.exclude"},
		{"scalar list", "{include: gp-synthetic}", "source.include"},
		{"numeric entry", "{include: [42]}", "source.include[0]"},
		{"null entry", "{exclude: [null]}", "source.exclude[0]"},
		{"duplicate include", "{include: [gp-synthetic, gp-synthetic]}", "source.include[1]"},
		{"duplicate exclude", "{exclude: [gp-synthetic, gp-synthetic]}", "source.exclude[1]"},
		{"equal paths", "{include: [gp-synthetic], exclude: [gp-synthetic]}", "source.exclude[0]"},
		{"excluded ancestor", "{exclude: [gp-synthetic], include: [gp-synthetic/go]}", "source.exclude[0]"},
		{"excluded nested overlapping include", "{include: [gp-synthetic, gp-synthetic/tmp], exclude: [gp-synthetic/tmp]}", "source.exclude[0]"},
		{"empty path", "{include: ['']}", "source.include[0]"},
		{"absolute path", "{include: [/gp-synthetic]}", "source.include[0]"},
		{"drive path", "{include: ['C:/gp-synthetic']}", "source.include[0]"},
		{"backslash", "{include: ['gp-synthetic\\x']}", "source.include[0]"},
		{"control", `{exclude: ["gp-synthetic\x1f"]}`, "source.exclude[0]"},
		{"empty component", "{include: [gp-synthetic//x]}", "source.include[0]"},
		{"dot component", "{include: [gp-synthetic/./x]}", "source.include[0]"},
		{"root dot", "{include: ['.']}", "source.include[0]"},
		{"traversal", "{exclude: [gp-synthetic/../x]}", "source.exclude[0]"},
		{"wildcard", "{include: ['gp-synthetic/*']}", "source.include[0]"},
		{"brackets", "{exclude: ['gp-synthetic/[x]']}", "source.exclude[0]"},
		{"reserved name", "{include: ['gp-synthetic/COM1.txt']}", "source.include[0]"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, err := parse("version: 1\nsource: " + tc.body)
			var d *config.Diagnostic
			if !errors.As(err, &d) || d.Field != tc.field || d.Line != 2 || d.Column < 1 {
				t.Fatalf("want diagnostic for %s on line 2, got %v", tc.field, err)
			}
			if strings.Contains(err.Error()+d.Message(tr, "en")+d.Message(tr, "ru"), "gp-synthetic") {
				t.Fatal("document value leaked in diagnostic")
			}
		})
	}
}

func TestValidateSourceOrigin(t *testing.T) {
	cfg, err := parse("version: 1\nsource: {include: [services/api], exclude: [testdata, .gateproof.yaml]}")
	if err != nil {
		t.Fatal(err)
	}
	if err := config.ValidateOrigin(cfg, false); err != nil {
		t.Fatal(err)
	}
	var d *config.Diagnostic
	if err := config.ValidateOrigin(cfg, true); !errors.As(err, &d) || d.Field != "source.exclude[1]" {
		t.Fatalf("want self-exclusion diagnostic, got %v", err)
	}

	cfg, err = parse("version: 1\nsource: {include: [services/api], exclude: [.Gateproof.yaml, .gateproof.yaml/child]}")
	if err != nil {
		t.Fatal(err)
	}
	if err := config.ValidateOrigin(cfg, true); err != nil {
		t.Fatal(err)
	}
}

func TestLoadSourceOrigin(t *testing.T) {
	data := []byte("version: 1\nsource: {exclude: [.gateproof.yaml]}")
	files := map[string][]byte{config.DefaultFile: data}
	var d *config.Diagnostic
	if _, err := config.Load("", files); !errors.As(err, &d) || d.Field != "source.exclude[0]" {
		t.Fatalf("want repository self-exclusion diagnostic, got %v", err)
	}

	explicit := filepath.Join(t.TempDir(), config.DefaultFile)
	if err := os.WriteFile(explicit, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := config.Load(explicit, files); err != nil {
		t.Fatal(err)
	}
}
