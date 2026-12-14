package gates

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strconv"
	"strings"
)

// GolangCILintAdapter normalizes golangci-lint v2 JSON reports into
// findings: each issue's linter name becomes the rule, its text the
// message, its position's filename and line the location, and its
// severity is mapped through the shared severity mapping. Paths resolve
// like text-adapter paths. The report document may be followed by the
// tool's human summary, which is chatter; an input without a valid
// golangci-lint JSON document is an explicit error, never zero findings.
type GolangCILintAdapter struct{}

// Name returns the adapter identifier used in gate definitions.
func (GolangCILintAdapter) Name() string { return "golangci-lint" }

// golangciIssue mirrors the mapped fields of one golangci-lint issue.
// Unknown fields are tolerated: the tool adds fields across versions.
type golangciIssue struct {
	FromLinter string `json:"FromLinter"`
	Text       string `json:"Text"`
	Severity   string `json:"Severity"`
	Pos        struct {
		Filename string `json:"Filename"`
		Line     int    `json:"Line"`
	} `json:"Pos"`
}

// golangciReport is the report document. Issues is a pointer so a missing
// or null field is a structural failure instead of a silent empty report.
type golangciReport struct {
	Issues *[]golangciIssue `json:"Issues"`
}

// Parse normalizes the captured output of a gate run into findings. The
// report document is read from stdout, or from stderr when stdout carries
// no JSON document (golangci-lint also accepts --output.json.path
// stderr); a stdout that holds something other than golangci JSON is an
// explicit error.
func (a GolangCILintAdapter) Parse(gate Gate, stdout, stderr string) ([]Finding, error) {
	report, err := decodeGolangCILintReport(stdout, "stdout")
	if err != nil && !strings.HasPrefix(strings.TrimSpace(stdout), "{") {
		if stderrReport, stderrErr := decodeGolangCILintReport(stderr, "stderr"); stderrErr == nil {
			report, err = stderrReport, nil
		}
	}
	if err != nil {
		return nil, err
	}

	findings := make([]Finding, 0, len(*report.Issues))
	for _, issue := range *report.Issues {
		findings = append(findings, Finding{
			File:     resolveReportedPath(gate, issue.Pos.Filename),
			Line:     issue.Pos.Line,
			Rule:     issue.FromLinter,
			Message:  issue.Text,
			Severity: MapSeverity(issue.Severity),
			Source:   gate.Executable,
		})
	}
	return findings, nil
}

// decodeGolangCILintReport decodes the first JSON document of one channel
// into the report shape. The document may be followed by the tool's human
// summary, which the decoder ignores. Errors are content-free: they name
// the channel and the structural cause, never the raw output.
func decodeGolangCILintReport(text, channel string) (*golangciReport, error) {
	decoder := json.NewDecoder(strings.NewReader(text))
	report := &golangciReport{}
	if err := decoder.Decode(report); err != nil {
		var syntax *json.SyntaxError
		switch {
		case errors.Is(err, io.EOF), errors.As(err, &syntax):
			return nil, fmt.Errorf("golangci-lint adapter: %s: no JSON document", channel)
		default:
			return nil, fmt.Errorf("golangci-lint adapter: %s: invalid JSON report: %w", channel, err)
		}
	}
	if report.Issues == nil {
		return nil, fmt.Errorf("golangci-lint adapter: %s: report has no Issues field", channel)
	}
	end := decoder.InputOffset()
	if !validDocument(text[:end], nil) || !validSummary(text[end:], len(*report.Issues)) {
		return nil, ErrAdapter
	}
	for _, issue := range *report.Issues {
		if strings.TrimSpace(issue.FromLinter) == "" || strings.TrimSpace(issue.Text) == "" || strings.TrimSpace(issue.Pos.Filename) == "" || issue.Pos.Line < 1 {
			return nil, ErrAdapter
		}
	}
	return report, nil
}

var summaryHeader = regexp.MustCompile(`^([0-9]+) issues?[.:]$`)
var summaryCount = regexp.MustCompile(`^\* [A-Za-z0-9_.-]+: ([0-9]+)$`)

func validSummary(suffix string, total int) bool {
	if strings.TrimSpace(suffix) == "" {
		return true
	}
	if !strings.HasPrefix(strings.TrimLeft(suffix, " \t\r"), "\n") {
		return false
	}
	lines := strings.Split(strings.TrimSpace(suffix), "\n")
	header := summaryHeader.FindStringSubmatch(strings.TrimSpace(lines[0]))
	if header == nil || header[1] != strconv.Itoa(total) {
		return false
	}
	for _, line := range lines[1:] {
		parts := summaryCount.FindStringSubmatch(strings.TrimSpace(line))
		if parts == nil {
			return false
		}
		n, err := strconv.Atoi(parts[1])
		if err != nil || n > total {
			return false
		}
		total -= n
	}
	return total == 0
}
