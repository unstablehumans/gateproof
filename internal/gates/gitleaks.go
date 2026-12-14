package gates

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
)

// GitleaksAdapter normalizes gitleaks JSON reports into findings: each
// leak's rule ID becomes the rule, its description the message, its file
// and start line the location, resolved like text-adapter paths. The
// adapter drops matched secret material at the decode boundary: Secret
// and Match values never reach findings, and adapter errors are
// content-free, describing positions and causes instead of raw values.
// An input without a valid gitleaks JSON report is an explicit error,
// never zero findings.
type GitleaksAdapter struct{}

// Name returns the adapter identifier used in gate definitions.
func (GitleaksAdapter) Name() string { return "gitleaks" }

// gitleaksLeak mirrors only the mapped fields of one gitleaks finding.
// The tool's remaining schema fields, including the matched secret
// material, are not declared and therefore dropped at decode time.
type gitleaksLeak struct {
	RuleID      string `json:"RuleID"`
	Description string `json:"Description"`
	File        string `json:"File"`
	StartLine   int    `json:"StartLine"`
}

// Parse normalizes the captured report of a gate run into findings. The
// report is read from stdout, or from stderr when stdout carries no JSON
// document; a stream that holds something other than a gitleaks report
// is an explicit error.
func (a GitleaksAdapter) Parse(gate Gate, stdout, stderr string) ([]Finding, error) {
	leaks, err := decodeGitleaksReport(stdout, "stdout")
	if err != nil && !strings.HasPrefix(strings.TrimSpace(stdout), "[") {
		if stderrLeaks, stderrErr := decodeGitleaksReport(stderr, "stderr"); stderrErr == nil {
			leaks, err = stderrLeaks, nil
		}
	}
	if err != nil {
		return nil, err
	}

	findings := make([]Finding, 0, len(leaks))
	for _, leak := range leaks {
		findings = append(findings, Finding{
			File:    resolveReportedPath(gate, leak.File),
			Line:    leak.StartLine,
			Rule:    leak.RuleID,
			Message: leak.Description,
			Source:  gate.Executable,
		})
	}
	return findings, nil
}

// decodeGitleaksReport decodes the first JSON document of one channel
// into the leak list. Errors are content-free: they name the channel and
// the structural cause, never the raw report content.
func decodeGitleaksReport(text, channel string) ([]gitleaksLeak, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	var leaks []gitleaksLeak
	if err := decoder.Decode(&leaks); err != nil {
		var syntax *json.SyntaxError
		switch {
		case errors.Is(err, io.EOF), errors.As(err, &syntax):
			return nil, fmt.Errorf("gitleaks adapter: %s: no JSON document", channel)
		default:
			return nil, fmt.Errorf("gitleaks adapter: %s: invalid JSON report: %w", channel, err)
		}
	}
	if leaks == nil {
		// The document was not a leak list (null, object or scalar).
		return nil, fmt.Errorf("gitleaks adapter: %s: invalid JSON report: not an array", channel)
	}
	if !validDocument(text, nil) {
		return nil, ErrAdapter
	}
	for _, l := range leaks {
		if strings.TrimSpace(l.RuleID) == "" || strings.TrimSpace(l.File) == "" || l.StartLine < 1 {
			return nil, ErrAdapter
		}
	}
	return leaks, nil
}
