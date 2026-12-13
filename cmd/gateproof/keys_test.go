package main

import (
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/unstablehumans/gateproof/internal/i18n"
)

// TestReferencedMessageKeysExist greps the CLI sources for quoted message
// keys and asserts every referenced key resolves in both locales, so a
// renamed or missing bundle entry cannot reach users as a raw key.
func TestReferencedMessageKeysExist(t *testing.T) {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatalf("load locales: %v", err)
	}
	locales := translator.Locales()

	keyPattern := regexp.MustCompile(`"((?:cli|progress|report|scan|config|execution)\.[a-z0-9_.]+)"`)
	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatal(err)
	}
	referenced := map[string]bool{}
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") {
			continue
		}
		data, err := os.ReadFile(file) //nolint:gosec // G304: module source read for key extraction
		if err != nil {
			t.Fatal(err)
		}
		for _, match := range keyPattern.FindAllStringSubmatch(string(data), -1) {
			referenced[match[1]] = true
		}
	}
	if len(referenced) == 0 {
		t.Fatal("no referenced message keys found; the extraction pattern is broken")
	}
	for _, key := range slices.Sorted(maps.Keys(referenced)) {
		for _, locale := range locales {
			if got := translator.Message(locale, key); got == key {
				t.Errorf("key %q is referenced but missing from the %s bundle", key, locale)
			}
		}
	}
}

// TestExecutionWarningDisclosesRemoteFetches pins the native-execution
// trust warning: every locale discloses that internal Go operations may
// fetch toolchains and dependencies from the public Go module proxy.
func TestExecutionWarningDisclosesRemoteFetches(t *testing.T) {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatalf("load locales: %v", err)
	}
	fragments := map[string]string{
		"en": "module proxy",
		"ru": "прокси модулей Go",
	}
	for _, locale := range translator.Locales() {
		fragment, ok := fragments[locale]
		if !ok {
			t.Fatalf("add a fragment for locale %q", locale)
		}
		message := translator.Message(locale, "execution.warning")
		if !strings.Contains(message, fragment) {
			t.Errorf("%s warning %q misses %q", locale, message, fragment)
		}
		if strings.Contains(message, "%") {
			t.Errorf("%s warning %q must not contain format verbs", locale, message)
		}
	}
}

// TestConfigDiagnosticKeysExist pins the dynamic config.<reason> keys the
// CLI renders for configuration diagnostics; the reasons are the stable
// set produced by internal/config.
func TestConfigDiagnosticKeysExist(t *testing.T) {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatalf("load locales: %v", err)
	}
	for _, reason := range []string{
		"file", "size", "syntax", "version", "type", "unknown",
		"duplicate", "required", "path", "value", "language", "reference",
	} {
		for _, locale := range translator.Locales() {
			message := translator.Message(locale, "config."+reason)
			if message == "config."+reason {
				t.Errorf("config reason %q has no %s message", reason, locale)
			}
			if strings.Contains(message, "%") {
				t.Errorf("config.%s message %q must not contain format verbs", reason, message)
			}
		}
	}
}
