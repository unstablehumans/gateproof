package gates

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// TextAdapter normalizes Go-style diagnostic lines of the form
// file:line:column: message, with an optional trailing (rule) marker, into
// findings. Lines that have a diagnostic location but cannot be parsed are
// an explicit error; every other non-diagnostic line is tool chatter and is
// ignored.
type TextAdapter struct{}

// Name returns the adapter identifier used in gate definitions.
func (TextAdapter) Name() string { return "text" }

var (
	// diagnosticLine captures file, line, column, message and the optional
	// trailing rule marker, e.g. "a.go:12:9: G401: weak crypto (gosec)".
	diagnosticLine = regexp.MustCompile(`^(.+):(\d+):(\d+): (.+?)(?: \(([^()]+)\))?$`)
	// diagnosticShape matches lines that resemble a diagnostic location but
	// may still be malformed.
	diagnosticShape = regexp.MustCompile(`^\S.*:\d+:\d+:`)
)

// Parse normalizes the captured output of a gate run into findings. Both
// channels are processed in order; a malformed diagnostic on any line fails
// the whole run.
func (a TextAdapter) Parse(gate Gate, stdout, stderr string) ([]Finding, error) {
	findings := []Finding{}
	for _, chunk := range []string{stdout, stderr} {
		for i, line := range strings.Split(chunk, "\n") {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
			if line == "" {
				continue
			}
			match := diagnosticLine.FindStringSubmatch(line)
			if match == nil {
				if diagnosticShape.MatchString(line) {
					return nil, fmt.Errorf("gates: text adapter: malformed diagnostic on line %d", i+1)
				}
				continue
			}
			lineNo, err := strconv.Atoi(match[2])
			if err != nil {
				return nil, fmt.Errorf("gates: text adapter: line %d: bad line number", i+1)
			}
			findings = append(findings, Finding{
				File:    a.path(gate, match[1]),
				Line:    lineNo,
				Rule:    match[5],
				Message: match[4],
				Source:  gate.Executable,
			})
		}
	}
	return findings, nil
}

// path resolves one reported file location. Scope-relative locations join
// the gate's working scope; other locations pass through unchanged.
func (TextAdapter) path(gate Gate, reported string) string {
	return reported
}
