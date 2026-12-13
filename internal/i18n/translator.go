// Package i18n provides the translator over embedded locale bundles with
// stable dotted keys. English is the default and fallback locale. The
// translator localizes human-facing messages only: identifiers, statuses,
// verdicts and contract values are never localized and third-party tool
// output is preserved as-is.
package i18n

import (
	"embed"
	"fmt"
	"io/fs"
	"path"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// DefaultLocale is the default and fallback locale.
const DefaultLocale = "en"

//go:embed locales/*.yaml
var localeFS embed.FS

// Translator resolves messages by stable dotted keys, falling back to
// the default locale when a locale misses a key.
type Translator struct {
	bundles map[string]map[string]string
}

// New parses locale bundles keyed by locale code. The default locale is
// required, every bundle must parse into string messages, and empty
// bundles are rejected.
func New(bundles map[string][]byte) (*Translator, error) {
	parsed := make(map[string]map[string]string, len(bundles))
	for locale, data := range bundles {
		messages := map[string]string{}
		if err := yaml.Unmarshal(data, &messages); err != nil {
			return nil, fmt.Errorf("i18n: parse locale %q: %w", locale, err)
		}
		if len(messages) == 0 {
			return nil, fmt.Errorf("i18n: locale %q has no messages", locale)
		}
		parsed[locale] = messages
	}
	if _, ok := parsed[DefaultLocale]; !ok {
		return nil, fmt.Errorf("i18n: missing default locale %q", DefaultLocale)
	}
	return &Translator{bundles: parsed}, nil
}

// NewEmbedded parses the embedded locale bundles, one bundle per yaml
// file named by its locale code.
func NewEmbedded() (*Translator, error) {
	entries, err := fs.ReadDir(localeFS, "locales")
	if err != nil {
		return nil, fmt.Errorf("i18n: read embedded locales: %w", err)
	}

	bundles := make(map[string][]byte, len(entries))
	for _, entry := range entries {
		if entry.IsDir() || path.Ext(entry.Name()) != ".yaml" {
			continue
		}
		locale := strings.TrimSuffix(entry.Name(), ".yaml")
		data, readErr := localeFS.ReadFile(path.Join("locales", entry.Name()))
		if readErr != nil {
			return nil, fmt.Errorf("i18n: read locale %q: %w", locale, readErr)
		}
		bundles[locale] = data
	}
	return New(bundles)
}

// Message resolves the key in the locale, falling back to the default
// locale. A key missing everywhere returns the key itself.
func (t *Translator) Message(locale, key string) string {
	if messages, ok := t.bundles[locale]; ok {
		if message, ok := messages[key]; ok {
			return message
		}
	}
	if message, ok := t.bundles[DefaultLocale][key]; ok {
		return message
	}
	return key
}

// Keys returns the sorted stable keys of the default locale.
func (t *Translator) Keys() []string {
	keys := make([]string, 0, len(t.bundles[DefaultLocale]))
	for key := range t.bundles[DefaultLocale] {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	return keys
}

// Locales returns the sorted available locale codes.
func (t *Translator) Locales() []string {
	locales := make([]string, 0, len(t.bundles))
	for locale := range t.bundles {
		locales = append(locales, locale)
	}
	slices.Sort(locales)
	return locales
}
