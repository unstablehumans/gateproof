package i18n

import (
	"strings"
	"unicode"
)

// SingleLine prevents untrusted field values from controlling a terminal.
func SingleLine(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.In(r, unicode.Cf, unicode.Zl, unicode.Zp) {
			return '�'
		}
		return r
	}, s)
}
