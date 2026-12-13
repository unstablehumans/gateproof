package domain

import (
	"io/fs"
	"regexp"
	"strings"
	"unicode"
)

// Enforce device-name restrictions regardless of the current host OS.
var deviceName = regexp.MustCompile(`(?i)^(con|prn|aux|nul|conin\$|conout\$|(?:com|lpt)[1-9¹²³])$`)

// ValidPath accepts portable slash-separated project paths, including root.
func ValidPath(s string) bool {
	if !fs.ValidPath(s) || strings.ContainsAny(s, "\\:<>\"|?*") || strings.IndexFunc(s, unicode.IsControl) >= 0 {
		return false
	}
	for part := range strings.SplitSeq(s, "/") {
		stem, _, _ := strings.Cut(part, ".")
		if part != "." && strings.TrimRight(part, ". ") != part || deviceName.MatchString(strings.TrimSpace(stem)) {
			return false
		}
	}
	return true
}
