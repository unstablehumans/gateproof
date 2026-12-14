package gates

import (
	"encoding/json"
	"io"
	"strings"
	"unicode/utf8"
)

// validDocument bounds nesting and rejects duplicate keys before unmarshalling.
// A second results list must never overwrite the first one.
func validDocument(data string, strictKeys map[string]string) bool {
	d := json.NewDecoder(strings.NewReader(data))
	d.UseNumber()
	if !utf8.ValidString(data) || !uniqueValue(d, 0, strictKeys, "") {
		return false
	}
	_, err := d.Token()
	return err == io.EOF
}
func uniqueValue(d *json.Decoder, depth int, strictKeys map[string]string, field string) bool {
	if depth > 64 {
		return false
	}
	token, err := d.Token()
	if err != nil {
		return false
	}
	if strictKeys != nil && (token == nil || token == "" && (field == "kind" || field == "level" || field == "baselineState")) {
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
			name = strings.ToLower(name)
			if want := strictKeys[name]; want != "" && field != want {
				return false
			}
			if err != nil || !ok || keys[name] {
				return false
			}
			keys[name] = true
		}
		if !uniqueValue(d, depth+1, strictKeys, field) {
			return false
		}
	}
	_, err = d.Token()
	return err == nil
}
