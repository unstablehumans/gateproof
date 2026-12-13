package i18n

import "strings"

// ResolveLocale resolves the active locale: an explicit user choice
// first, then the configured locale, then the English default. Locale
// codes are normalized to lowercase. Resolution does not validate the
// choice against the available bundles: unknown locales fall back to
// English per message.
func ResolveLocale(explicit, configured string) string {
	if explicit != "" {
		return strings.ToLower(explicit)
	}
	if configured != "" {
		return strings.ToLower(configured)
	}
	return DefaultLocale
}
