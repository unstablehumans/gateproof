package gates

import (
	"encoding/json"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"
)

// validDocument bounds nesting and rejects duplicate keys before unmarshalling.
// A second results list must never overwrite the first one.
func validDocument(data string, check func(string, json.Token) bool) bool {
	d := json.NewDecoder(strings.NewReader(data))
	d.UseNumber()
	if !utf8.ValidString(data) || !uniqueValue(d, 0, check, "") {
		return false
	}
	_, err := d.Token()
	return err == io.EOF
}

func uniqueValue(d *json.Decoder, depth int, check func(string, json.Token) bool, field string) bool {
	if depth > 64 {
		return false
	}
	token, err := d.Token()
	if err != nil {
		return false
	}
	if check != nil && !check(field, token) {
		return false
	}
	if token != json.Delim('{') && token != json.Delim('[') {
		return true
	}
	var keys map[string]bool
	if token == json.Delim('{') {
		keys = map[string]bool{}
	}
	for d.More() {
		if keys != nil {
			key, err := d.Token()
			name, ok := key.(string)
			field = name
			name = foldedKey(name)
			if err != nil || !ok || keys[name] {
				return false
			}
			keys[name] = true
		}
		if !uniqueValue(d, depth+1, check, field) {
			return false
		}
	}
	_, err = d.Token()
	return err == nil
}

// Match encoding/json's case folding, including non-ASCII aliases of
// otherwise ASCII names such as the long s in "reſults".
func foldedKey(key string) string {
	return strings.Map(func(r rune) rune {
		for next := unicode.SimpleFold(r); next > r; next = unicode.SimpleFold(r) {
			r = next
		}
		return unicode.SimpleFold(r)
	}, key)
}
