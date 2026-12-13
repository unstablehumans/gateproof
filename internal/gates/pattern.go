package gates

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// PatternAdapter normalizes findings input lines against the gate's
// declared regular expression: a matching line becomes a finding
// populated from the named capture groups (file, line, rule, message),
// with the file resolved against the gate scope. Lines that do not match
// are ignored as tool chatter, so clean output is a legitimate
// zero-finding result. A gate without a usable pattern — undeclared,
// uncompilable, or capturing a non-numeric line — is an explicit error,
// never silent zero findings.
type PatternAdapter struct{}

// Name returns the adapter identifier used in gate definitions.
func (PatternAdapter) Name() string { return "pattern" }

// Parse normalizes the captured output of a gate run into findings. Both
// channels are processed in order; a matched line whose line group is
// not a number fails the whole run.
func (a PatternAdapter) Parse(gate Gate, stdout, stderr string) ([]Finding, error) {
	if gate.Pattern == "" {
		return nil, fmt.Errorf("pattern adapter: gate %q declares no pattern", gate.Name)
	}
	expression, err := regexp.Compile(gate.Pattern)
	if err != nil {
		return nil, fmt.Errorf("pattern adapter: gate %q pattern does not compile", gate.Name)
	}
	groups := map[string]int{}
	for index, name := range expression.SubexpNames() {
		if name != "" {
			groups[name] = index
		}
	}

	findings := []Finding{}
	for _, channel := range []struct {
		name, text string
	}{{"stdout", stdout}, {"stderr", stderr}} {
		for i, line := range strings.Split(channel.text, "\n") {
			line = strings.TrimSpace(strings.TrimSuffix(line, "\r"))
			if line == "" {
				continue
			}
			match := expression.FindStringSubmatch(line)
			if match == nil {
				continue
			}
			file, rule, message := capture(match, groups, "file"), capture(match, groups, "rule"), capture(match, groups, "message")
			lineNo, err := parsePatternLine(match, groups)
			if err != nil {
				return nil, fmt.Errorf("pattern adapter: %s line %d: line group is not a number", channel.name, i+1)
			}
			resolved := ""
			if file != "" {
				resolved = resolveReportedPath(gate, file)
			}
			findings = append(findings, Finding{
				File:    resolved,
				Line:    lineNo,
				Rule:    rule,
				Message: message,
				Source:  gate.Executable,
			})
		}
	}
	return findings, nil
}

// capture returns the value of one named capture group.
func capture(match []string, groups map[string]int, name string) string {
	if index, ok := groups[name]; ok && index < len(match) {
		return match[index]
	}
	return ""
}

// parsePatternLine parses the optional line capture group. An absent
// group leaves the line unknown; a present group must be a number.
func parsePatternLine(match []string, groups map[string]int) (int, error) {
	index, ok := groups["line"]
	if !ok || index >= len(match) || match[index] == "" {
		return 0, nil
	}
	return strconv.Atoi(match[index])
}
