package report

import (
	_ "embed"
	"errors"
	"io"
	"strings"
)

// Generated from the Web report components by pnpm viewer:refresh in web/.
//
//go:embed viewer.html
var viewer string

// WriteHTML embeds the same bounded, HTML-safe JSON as the standalone
// serializer. Only the inert data block varies between assessments.
func WriteHTML(w io.Writer, r Report) error {
	var data strings.Builder
	if err := WriteJSON(&data, r); err != nil {
		return err
	}
	before, after, ok := strings.Cut(viewer, "{{REPORT}}")
	if !ok {
		return errors.New("report: invalid embedded viewer")
	}
	for _, part := range []string{before, data.String(), after} {
		n, err := io.WriteString(w, part)
		if err != nil {
			return err
		}
		if n != len(part) {
			return io.ErrShortWrite
		}
	}
	return nil
}
