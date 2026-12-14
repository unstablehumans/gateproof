package main

import (
	"errors"
	"io"
	"io/fs"
	"maps"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"gopkg.in/yaml.v3"

	"github.com/unstablehumans/gateproof/internal/domain"
	"github.com/unstablehumans/gateproof/internal/i18n"
)

func runCLI(t *testing.T, wantCode int, args ...string) string {
	t.Helper()
	var stdout, stderr strings.Builder
	closed, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	if err := closed.Close(); err != nil {
		t.Fatal(err)
	}
	code := execute(args, closed, &stdout, &stderr)
	if code != wantCode {
		t.Fatalf("%q exited %d, want %d (stdout %q, stderr %q)", args, code, wantCode, stdout.String(), stderr.String())
	}
	if code == 0 {
		if stderr.Len() != 0 {
			t.Fatalf("unexpected stderr %q", stderr.String())
		}
		return stdout.String()
	}
	if stdout.Len() != 0 || stderr.Len() == 0 || strings.Contains(stderr.String(), "PRIVATE") {
		t.Fatalf("unsafe or absent diagnostic (stdout %q, stderr %q)", stdout.String(), stderr.String())
	}
	return stderr.String()
}

func requireText(t *testing.T, got string, want ...string) {
	t.Helper()
	for _, part := range want {
		if !strings.Contains(got, part) {
			t.Errorf("missing %q from %q", part, got)
		}
	}
}

func TestCommandHelpAndVersion(t *testing.T) {
	requireText(t, runCLI(t, 0), "Usage", "Commands", "scan", "version", "--locale", "--help")
	requireText(t, runCLI(t, 0, "help", "version", "--locale=ru"), "Использование", "gateproof version", "Вывести версии", "--locale", "Язык")
	requireText(t, runCLI(t, 0, "--locale", "ru", "-h"), "Команды", "Параметры", "Справка")
	requireText(t, runCLI(t, 0, "scan", "--locale", "ru", "--help"), "--locale", "--target", "Выбрать одну цель", "--trust-remote", "Разрешить")
	requireText(t, runCLI(t, 0, "--locale=en", "version"), "engine version", domain.EngineVersion, "catalog version", domain.CatalogVersion)
	requireText(t, runCLI(t, 0, "version", "--locale", "ru"), "Версия движка", domain.EngineVersion, "Версия каталога", domain.CatalogVersion)
}

func TestSafeUsageErrors(t *testing.T) {
	for _, args := range [][]string{
		{"--locale=ru", "PRIVATE"},
		{"version", "--PRIVATE", "--locale", "ru"},
		{"--locale", "ru", "help", "PRIVATE"},
		{"version", "PRIVATE", "--locale=ru"},
		{"scan", "--timeout=PRIVATE", "--locale=ru"},
		{"--locale", "ru", "scan", "one", "PRIVATE"},
	} {
		requireText(t, runCLI(t, 2, args...), "Невер", "--help")
	}
	for _, args := range [][]string{
		{"version", "--locale=PRIVATE"},
		{"--locale=", "--help"},
		{"--locale"},
		{"PRIVATE", "--", "--locale=ru"},
	} {
		requireText(t, runCLI(t, 2, args...), "Invalid", "--help")
	}
}

type failedWriter struct{}

func (failedWriter) Write([]byte) (int, error) { return 0, errors.New("PRIVATE") }

func TestOutputFailures(t *testing.T) {
	for _, args := range [][]string{{"--help"}, {"version", "--locale=ru"}, {"help", "scan"}} {
		var stderr strings.Builder
		if code := execute(args, nil, failedWriter{}, &stderr); code != 4 || strings.Contains(stderr.String(), "PRIVATE") {
			t.Errorf("%q with failed stdout returned %d and %q", args, code, stderr.String())
		}
	}
	if code := execute([]string{"PRIVATE"}, nil, io.Discard, failedWriter{}); code != 4 {
		t.Errorf("failed stderr returned %d", code)
	}
}

// Read both bundles directly. Translator.Message falls back to English and
// cannot detect an omitted Russian key.
func TestLocaleBundleParity(t *testing.T) {
	read := func(name string) map[string]string {
		t.Helper()
		content, err := fs.ReadFile(os.DirFS("../../internal/i18n/locales"), name+".yaml")
		if err != nil {
			t.Fatal(err)
		}
		var bundle map[string]string
		if err := yaml.Unmarshal(content, &bundle); err != nil {
			t.Fatal(err)
		}
		for key, value := range bundle {
			if strings.TrimSpace(value) == "" {
				t.Errorf("%s has empty translation for %q", name, key)
			}
		}
		return bundle
	}
	en, ru := read("en"), read("ru")
	if !slices.Equal(slices.Sorted(maps.Keys(en)), slices.Sorted(maps.Keys(ru))) {
		t.Error("English and Russian bundles have different key sets")
	}
}

func newRootCommand() *cobra.Command {
	t, err := i18n.NewEmbedded()
	if err != nil {
		panic(err)
	}
	return buildCLI(t, presentation{}).Command
}
