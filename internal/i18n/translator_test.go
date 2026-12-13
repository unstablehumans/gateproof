package i18n_test

import (
	"testing"

	"github.com/unstablehumans/gateproof/internal/i18n"
)

func TestEmbeddedBundlesResolveEveryKeyInBothLocales(t *testing.T) {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatalf("NewEmbedded failed: %v", err)
	}

	keys := translator.Keys()
	if len(keys) == 0 {
		t.Fatal("embedded bundles ship no keys")
	}

	for _, key := range keys {
		if got := translator.Message(i18n.DefaultLocale, key); got == "" || got == key {
			t.Errorf("english message for key %q is empty or raw", key)
		}
		if got := translator.Message("ru", key); got == "" || got == key {
			t.Errorf("russian message for key %q is empty or raw: every english key must exist in russian", key)
		}
	}
}

func TestMessageFallsBackToEnglishForMissingNonDefaultKeys(t *testing.T) {
	translator, err := i18n.New(map[string][]byte{
		"en": []byte("greeting: hello\nfarewell: goodbye\n"),
		"ru": []byte("farewell: до свидания\n"),
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	if got := translator.Message("ru", "greeting"); got != "hello" {
		t.Errorf("ru message for missing key = %q, want english fallback %q", got, "hello")
	}
	if got := translator.Message("ru", "farewell"); got != "до свидания" {
		t.Errorf("ru message = %q, want %q", got, "до свидания")
	}
}

func TestMessageReturnsKeyWhenMissingEverywhere(t *testing.T) {
	translator, err := i18n.New(map[string][]byte{
		"en": []byte("greeting: hello\n"),
		"ru": []byte("greeting: привет\n"),
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	if got := translator.Message("ru", "missing"); got != "missing" {
		t.Errorf("message for missing key = %q, want the raw key", got)
	}
	if got := translator.Message("en", "missing"); got != "missing" {
		t.Errorf("default-locale message for missing key = %q, want the raw key", got)
	}
}

func TestMessageUnknownLocaleFallsBackToEnglish(t *testing.T) {
	translator, err := i18n.New(map[string][]byte{
		"en": []byte("greeting: hello\n"),
	})
	if err != nil {
		t.Fatalf("New failed: %v", err)
	}

	if got := translator.Message("de", "greeting"); got != "hello" {
		t.Errorf("unknown-locale message = %q, want english fallback %q", got, "hello")
	}
}

func TestNewRejectsInvalidBundles(t *testing.T) {
	tests := []struct {
		name    string
		bundles map[string][]byte
	}{
		{
			name: "unparseable yaml",
			bundles: map[string][]byte{
				"en": []byte("key: [unclosed\n"),
			},
		},
		{
			name: "non-string message value",
			bundles: map[string][]byte{
				"en": []byte("nested:\n  key: value\n"),
			},
		},
		{
			name: "empty bundle",
			bundles: map[string][]byte{
				"en": []byte("# only comments\n"),
			},
		},
		{
			name: "missing default locale",
			bundles: map[string][]byte{
				"ru": []byte("greeting: привет\n"),
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := i18n.New(tt.bundles); err == nil {
				t.Fatal("New accepted an invalid bundle, want error")
			}
		})
	}
}

func TestLocalesAndKeysAreStable(t *testing.T) {
	translator, err := i18n.NewEmbedded()
	if err != nil {
		t.Fatalf("NewEmbedded failed: %v", err)
	}

	locales := translator.Locales()
	if len(locales) != 2 {
		t.Fatalf("Locales() = %v, want exactly [en ru]", locales)
	}

	keys := translator.Keys()
	for i := 1; i < len(keys); i++ {
		if keys[i-1] >= keys[i] {
			t.Errorf("Keys() not sorted: %v", keys)
		}
	}
}
