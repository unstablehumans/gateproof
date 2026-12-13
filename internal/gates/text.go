package gates

import (
	"fmt"
	"path"
	"path/filepath"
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
	for _, channel := range []struct {
		name, text string
	}{{"stdout", stdout}, {"stderr", stderr}} {
		for i, line := range strings.Split(channel.text, "\n") {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
			if line == "" {
				continue
			}
			match := diagnosticLine.FindStringSubmatch(line)
			if match == nil {
				if diagnosticShape.MatchString(line) {
					return nil, fmt.Errorf("gates: text adapter: malformed diagnostic on %s line %d", channel.name, i+1)
				}
				continue
			}
			lineNo, err := strconv.Atoi(match[2])
			if err != nil {
				return nil, fmt.Errorf("gates: text adapter: %s line %d: bad line number", channel.name, i+1)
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

// path resolves one reported file location: a relative location joins the
// gate's working scope so findings stay workspace-relative; an absolute
// location passes through unchanged for runner-level relativization.
func (TextAdapter) path(gate Gate, reported string) string {
	if filepath.IsAbs(reported) {
		return reported
	}
	return path.Join(gate.Scope, reported)
}
