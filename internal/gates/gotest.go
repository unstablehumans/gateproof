package gates

import (
	"encoding/json"
	"fmt"
	"path"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// GoTestAdapter normalizes `go test -json` (test2json) event streams into
// findings. A diagnostic line (file:line: message or
// file:line:column: message) in the output of a failing test becomes a
// finding with the enclosing test name as the rule; package-level
// diagnostic lines and race or panic stack frames (file:line +0xoffset)
// become findings with an empty rule and an empty message.
// Package-relative locations resolve against the package directory
// derived from the event's import path with the gate's runtime module
// path removed; module-prefixed -trimpath locations strip the same
// prefix; absolute locations pass through for runner relativization;
// without a module path, locations resolve against the gate scope. A
// stream that is not a sequence of test2json event lines is an explicit
// parse error: a gate configured without -json fails loudly and stays
// incomplete.
type GoTestAdapter struct{}

// Name returns the adapter identifier used in gate definitions.
func (GoTestAdapter) Name() string { return "go-test" }

var (
	// goTestDiagnostic matches test-output diagnostic lines of the shape
	// "file:line: message" and "file:line:column: message", e.g. the
	// t.Errorf line "weak_test.go:7: expected nil digest" or the compile
	// diagnostic "broken.go:4:9: undefined: x". Files carry no colons, so
	// the line number is never glued onto the file part.
	goTestDiagnosticColumn = regexp.MustCompile(`^([^:]+):(\d+):(\d+): (.+)$`)
	goTestDiagnosticPlain  = regexp.MustCompile(`^([^:]+):(\d+): (.+)$`)
	// goTestFrame matches race and panic stack frames of the shape
	// "file:line +0xoffset", with absolute or module-prefixed files.
	goTestFrame = regexp.MustCompile(`^([^:]+):(\d+) \+0x[0-9a-fA-F]+$`)
)

// goTestEvent is one test2json event line. ImportPath carries the
// package of build-output events, which have no Package field.
type goTestEvent struct {
	Action     string `json:"Action"`
	Package    string `json:"Package"`
	Test       string `json:"Test"`
	ImportPath string `json:"ImportPath"`
	Output     string `json:"Output"`
}

// Parse normalizes the captured output of a gate run into findings. Both
// channels are processed in order; a non-test2json line on any channel
// fails the whole run.
func (a GoTestAdapter) Parse(gate Gate, stdout, stderr string) ([]Finding, error) {
	findings := []Finding{}
	for _, channel := range []struct{ name, text string }{{"stdout", stdout}, {"stderr", stderr}} {
		channelFindings, err := parseGoTestChannel(gate, channel.name, channel.text)
		if err != nil {
			return nil, err
		}
		findings = append(findings, channelFindings...)
	}
	return findings, nil
}

// parseGoTestChannel normalizes one channel of test2json events.
func parseGoTestChannel(gate Gate, channel, text string) ([]Finding, error) {
	events, err := decodeGoTestEvents(channel, text)
	if err != nil {
		return nil, err
	}
	failedTests, failedPackages := goTestFailures(events)

	findings := []Finding{}
	for _, event := range events {
		if event.Action != "output" && event.Action != "build-output" {
			continue
		}
		pkg := event.Package
		if pkg == "" {
			pkg = goTestImportPath(event.ImportPath)
		}
		// Build output is failure output by construction; plain output
		// counts only when its test or package failed, so passing tests'
		// log lines never become findings.
		if event.Action == "output" {
			if event.Test != "" {
				if !failedTests[pkg+"\x00"+event.Test] {
					continue
				}
			} else if !failedPackages[pkg] {
				continue
			}
		}
		for _, line := range strings.Split(event.Output, "\n") {
			line = strings.TrimSpace(line)
			if line == "" {
				continue
			}
			file, lineNo, message, ok := goTestLocation(line)
			if !ok {
				continue
			}
			findings = append(findings, Finding{
				File:    resolveGoTestPath(gate, pkg, file),
				Line:    lineNo,
				Rule:    event.Test,
				Message: message,
				Source:  gate.Executable,
			})
		}
	}
	return findings, nil
}

// decodeGoTestEvents decodes one channel into its event lines. Every
// non-empty line must be a JSON object carrying an Action, otherwise the
// stream is not test2json.
func decodeGoTestEvents(channel, text string) ([]goTestEvent, error) {
	events := []goTestEvent{}
	for i, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		var event goTestEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil || event.Action == "" {
			return nil, fmt.Errorf("go-test adapter: %s line %d: not a test2json event", channel, i+1)
		}
		events = append(events, event)
	}
	return events, nil
}

// goTestFailures collects the failed tests and packages of one event
// stream so output lines are attributed only to failures.
func goTestFailures(events []goTestEvent) (failedTests, failedPackages map[string]bool) {
	failedTests = map[string]bool{}
	failedPackages = map[string]bool{}
	for _, event := range events {
		switch event.Action {
		case "fail":
			if event.Test != "" {
				failedTests[event.Package+"\x00"+event.Test] = true
			} else {
				failedPackages[event.Package] = true
			}
		case "build-fail":
			failedPackages[goTestImportPath(event.ImportPath)] = true
		}
	}
	return failedTests, failedPackages
}

// goTestImportPath normalizes a build import path by removing the
// test-binary suffix, e.g. "pkg [pkg.test]".
func goTestImportPath(importPath string) string {
	if i := strings.Index(importPath, " ["); i >= 0 {
		return importPath[:i]
	}
	return importPath
}

// goTestLocation extracts the location of one output line: a diagnostic
// line carries file, line and message; a race or panic stack frame
// carries file and line without a message. An absurd line number that
// overflows int is chatter, not a finding.
func goTestLocation(line string) (file string, lineNo int, message string, ok bool) {
	if match := goTestDiagnosticColumn.FindStringSubmatch(line); match != nil {
		return match[1], parseLineNo(match[2]), match[4], true
	}
	if match := goTestDiagnosticPlain.FindStringSubmatch(line); match != nil {
		return match[1], parseLineNo(match[2]), match[3], true
	}
	if match := goTestFrame.FindStringSubmatch(line); match != nil {
		return match[1], parseLineNo(match[2]), "", true
	}
	return "", 0, "", false
}

func parseLineNo(digits string) int {
	lineNo, err := strconv.Atoi(digits)
	if err != nil {
		return 0
	}
	return lineNo
}

// resolveGoTestPath resolves one reported location. Absolute locations
// pass through for runner relativization. Module-prefixed locations
// (-trimpath frames) strip the module path and join the gate scope.
// Locations with a directory component are module- or working-directory
// relative and join the gate scope. Base names resolve against the
// package directory derived from the import path with the module path
// removed; without a module path they join the gate scope.
func resolveGoTestPath(gate Gate, pkg, reported string) string {
	if filepath.IsAbs(reported) {
		return reported
	}
	module := gate.Module
	if module != "" && (reported == module || strings.HasPrefix(reported, module+"/")) {
		return path.Join(gate.Scope, strings.TrimPrefix(strings.TrimPrefix(reported, module), "/"))
	}
	if strings.Contains(reported, "/") {
		return path.Join(gate.Scope, reported)
	}
	pkgDir := ""
	switch {
	case module != "" && pkg == module:
		// The module root package: its files sit at the scope root.
	case module != "" && strings.HasPrefix(pkg, module+"/"):
		pkgDir = strings.TrimPrefix(pkg, module+"/")
	}
	return path.Join(gate.Scope, pkgDir, reported)
}
