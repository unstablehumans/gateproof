package gates

import (
	"encoding/json"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// SARIFAdapter accepts the directly located subset of SARIF 2.1.0.
// It never loads an artifact, snippet, external property or URI.
type SARIFAdapter struct{}

func (SARIFAdapter) Name() string { return "sarif" }

type sarifReport struct {
	Version string
	Runs    []struct {
		Tool                           struct{ Driver struct{ Name string } }
		ExternalPropertyFileReferences json.RawMessage
		Invocations                    []struct{ ExecutionSuccessful bool }
		Artifacts                      []struct{ Location sarifLocation }
		Results                        []sarifResult
	}
}

type sarifLocation struct {
	URI       string
	URIBaseID json.RawMessage
	Index     *int
}

type sarifResult struct {
	RuleID        string
	Kind          string
	Level         string
	BaselineState string
	Suppressions  []json.RawMessage
	Message       struct{ Text string }
	Locations     []struct {
		PhysicalLocation struct {
			ArtifactLocation sarifLocation
			Region           struct{ StartLine int }
		}
	}
}

var diagnosticCode = regexp.MustCompile(`^G[0-9]{3}$`)

func (SARIFAdapter) Parse(gate Gate, stdout, stderr string) ([]Finding, error) {
	if strings.TrimSpace(stdout) == "" {
		stdout = stderr
	} else if strings.TrimSpace(stderr) != "" {
		return nil, ErrAdapter
	}
	var report sarifReport
	if !validDocument(stdout, sarifKeys) || json.Unmarshal([]byte(stdout), &report) != nil || report.Version != "2.1.0" || len(report.Runs) == 0 {
		return nil, ErrAdapter
	}
	findings := []Finding{}
	for _, run := range report.Runs {
		if strings.TrimSpace(run.Tool.Driver.Name) == "" || run.Results == nil || run.ExternalPropertyFileReferences != nil {
			return nil, ErrAdapter
		}
		for _, invocation := range run.Invocations {
			if !invocation.ExecutionSuccessful {
				return nil, ErrAdapter
			}
		}
		for _, result := range run.Results {
			f, err := result.finding(gate)
			if err != nil {
				return nil, err
			}
			// Some tools include an index alongside a self-contained URI
			// without an artifacts table. Never resolve an index alone.
			loc := result.Locations[0].PhysicalLocation.ArtifactLocation
			if i := loc.Index; i != nil && run.Artifacts != nil {
				if *i >= len(run.Artifacts) {
					return nil, ErrAdapter
				}
				entry := run.Artifacts[*i].Location
				if entry.URI != loc.URI || entry.URIBaseID != nil {
					return nil, ErrAdapter
				}
			}
			findings = append(findings, f)
		}
	}
	return findings, nil
}

func (r sarifResult) finding(gate Gate) (Finding, error) {
	if r.Kind != "" && r.Kind != "fail" || len(r.Suppressions) > 0 || len(r.Locations) != 1 || strings.TrimSpace(r.RuleID) == "" || strings.TrimSpace(r.Message.Text) == "" {
		return Finding{}, ErrAdapter
	}
	switch r.Level {
	case "", "error", "warning", "note":
	default:
		return Finding{}, ErrAdapter
	}
	switch r.BaselineState {
	case "", "new", "unchanged", "updated":
	default:
		return Finding{}, ErrAdapter
	}
	physical := r.Locations[0].PhysicalLocation
	loc := physical.ArtifactLocation
	if loc.URIBaseID != nil || (loc.Index != nil && *loc.Index < 0) || physical.Region.StartLine < 1 {
		return Finding{}, ErrAdapter
	}
	path, ok := artifactPath(loc.URI)
	if !ok {
		return Finding{}, ErrAdapter
	}
	message := r.Message.Text
	if diagnosticCode.MatchString(r.RuleID) && !strings.HasPrefix(message, r.RuleID+":") {
		message = r.RuleID + ": " + message
	}
	return Finding{File: resolveReportedPath(gate, path), Line: physical.Region.StartLine, Rule: r.RuleID, Message: message, Source: gate.Executable}, nil
}

func artifactPath(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Host != "" || u.User != nil || u.Opaque != "" || u.Path == "" || strings.ContainsAny(raw, "?#") || strings.Contains(u.Path, "\\") || strings.HasPrefix(u.Path, "//") || !utf8.ValidString(u.Path) || strings.IndexFunc(u.Path, unicode.IsControl) >= 0 {
		return "", false
	}
	if u.Scheme != "" && (u.Scheme != "file" || !strings.HasPrefix(u.Path, "/")) {
		return "", false
	}
	for part := range strings.SplitSeq(u.Path, "/") {
		if part == ".." {
			return "", false
		}
	}
	return u.Path, true
}

// encoding/json accepts case-insensitive struct keys. The supported
// subset requires the SARIF spelling for fields affecting attribution.
var sarifKeys = func() map[string]string {
	names := strings.Fields(`version runs tool driver name externalPropertyFileReferences
	invocations executionSuccessful results artifacts location ruleId kind level
	baselineState suppressions message text locations physicalLocation
	artifactLocation region startLine uri uriBaseId index`)
	keys := make(map[string]string, len(names))
	for _, key := range names {
		keys[strings.ToLower(key)] = key
	}
	return keys
}()
