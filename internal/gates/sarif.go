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
	Runs    []sarifRun
}

type sarifRun struct {
	Tool struct {
		Driver struct {
			Name  string
			Rules []struct{ ID string }
		}
	}
	ExternalPropertyFileReferences json.RawMessage
	Invocations                    []struct{ ExecutionSuccessful bool }
	Artifacts                      []struct{ Location sarifLocation }
	Results                        []sarifResult
}

type sarifRegion struct {
	StartLine                       int
	EndLine, StartColumn, EndColumn *int
}

func (r sarifRegion) valid() bool {
	if r.StartLine < 1 || r.EndLine != nil && *r.EndLine < r.StartLine ||
		r.StartColumn != nil && *r.StartColumn < 1 || r.EndColumn != nil && *r.EndColumn < 1 {
		return false
	}
	sameLine := r.EndLine == nil || *r.EndLine == r.StartLine
	return !sameLine || r.StartColumn == nil || r.EndColumn == nil || *r.EndColumn >= *r.StartColumn
}

type sarifLocation struct {
	URI       string
	URIBaseID json.RawMessage
	Index     *int
}

type sarifResult struct {
	RuleID        string
	Rule          json.RawMessage
	RuleIndex     *int
	Kind          string
	Level         string
	BaselineState string
	Suppressions  []json.RawMessage
	Message       struct{ Text string }
	Locations     []struct {
		PhysicalLocation struct {
			ArtifactLocation sarifLocation
			Region           sarifRegion
		}
	}
}

var embeddedCode = regexp.MustCompile(`G[0-9]{3}:`)
var diagnosticCode = regexp.MustCompile(`^G[0-9]{3}$`)

func (SARIFAdapter) Parse(gate Gate, stdout, stderr string) ([]Finding, error) {
	if strings.TrimSpace(stdout) == "" {
		stdout = stderr
	} else if strings.TrimSpace(stderr) != "" {
		return nil, ErrAdapter
	}
	var report sarifReport
	if !validDocument(stdout, validSARIFToken) || json.Unmarshal([]byte(stdout), &report) != nil || report.Version != "2.1.0" || len(report.Runs) == 0 {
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
			f, err := result.finding(gate, &run)
			if err != nil {
				return nil, err
			}
			findings = append(findings, f)
		}
	}
	return findings, nil
}

func (r sarifResult) finding(gate Gate, run *sarifRun) (Finding, error) {
	// Only direct driver rule IDs are supported. A redundant rule index
	// must resolve to that same ID.
	rules := run.Tool.Driver.Rules
	if i := r.RuleIndex; r.Rule != nil || i != nil && (*i < 0 || *i >= len(rules) || rules[*i].ID != r.RuleID) {
		return Finding{}, ErrAdapter
	}
	if r.Kind != "" && r.Kind != "fail" || len(r.Suppressions) > 0 || len(r.Locations) != 1 ||
		strings.TrimSpace(r.RuleID) == "" || strings.TrimSpace(r.Message.Text) == "" {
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
	if loc.URIBaseID != nil || (loc.Index != nil && *loc.Index < 0) || !physical.Region.valid() {
		return Finding{}, ErrAdapter
	}
	// Some tools include an index alongside a self-contained URI
	// without an artifacts table. Never resolve an index alone.
	if i := loc.Index; i != nil && run.Artifacts != nil {
		if *i >= len(run.Artifacts) {
			return Finding{}, ErrAdapter
		}
		entry := run.Artifacts[*i].Location
		if entry.URI != loc.URI || entry.URIBaseID != nil {
			return Finding{}, ErrAdapter
		}
	}
	path, ok := artifactPath(loc.URI)
	if !ok {
		return Finding{}, ErrAdapter
	}
	message := r.Message.Text
	// Do not treat quoted diagnostics or a different scanner code in the
	// text as confirmation of the supplied rule.
	code := embeddedCode.FindString(message)
	if code != "" {
		if !strings.HasPrefix(message, code) || embeddedCode.MatchString(message[len(code):]) ||
			diagnosticCode.MatchString(r.RuleID) && code != r.RuleID+":" {
			return Finding{}, ErrAdapter
		}
	} else if diagnosticCode.MatchString(r.RuleID) {
		message = r.RuleID + ": " + message
	}
	return Finding{File: resolveReportedPath(gate, path), Line: physical.Region.StartLine, Rule: r.RuleID, Message: message, Source: gate.Executable}, nil
}

func artifactPath(raw string) (string, bool) {
	u, err := url.Parse(raw)
	if err != nil || u.Host != "" || u.User != nil || u.Opaque != "" || u.Path == "" ||
		strings.ContainsAny(raw, "?#") || strings.Contains(u.Path, "\\") || strings.HasPrefix(u.Path, "//") ||
		!utf8.ValidString(u.Path) || strings.IndexFunc(u.Path, unicode.IsControl) >= 0 {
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
	names := strings.Fields(`version runs tool driver name rules id rule ruleIndex endLine startColumn endColumn externalPropertyFileReferences
	invocations executionSuccessful results artifacts location ruleId kind level
	baselineState suppressions message text locations physicalLocation
	artifactLocation region startLine uri uriBaseId index`)
	keys := make(map[string]string, len(names))
	for _, key := range names {
		keys[foldedKey(key)] = key
	}
	return keys
}()

func validSARIFToken(field string, value json.Token) bool {
	if want := sarifKeys[foldedKey(field)]; value == nil || want != "" && field != want {
		return false
	}
	return value != "" || field != "kind" && field != "level" && field != "baselineState"
}
