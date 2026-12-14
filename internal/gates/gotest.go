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
// finding with the enclosing test name as the rule; stack frames retain
// their test name. Complete race reports also identify both direct accesses
// with a dedicated rule, independently of ordinary frame diagnostics.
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
	attempts := failedAttempts(events)
	blocks := map[int][]string{}

	findings := []Finding{}
	for i, event := range events {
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
		attempt, failed := attempts[i]
		if event.Action == "output" && !failed {
			continue
		}
		for _, line := range strings.Split(event.Output, "\n") {
			line = strings.TrimSpace(line)
			if failed && line != "" {
				const boundary = "=================="
				block, open := blocks[attempt]
				switch {
				case line == boundary:
					if open {
						findings = append(findings, raceAccesses(gate, pkg, block)...)
					}
					blocks[attempt] = nil
				case open && len(block) == 0 && line != raceWarning:
					delete(blocks, attempt)
				case open:
					blocks[attempt] = append(block, line)
				}
			}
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

// failedAttempts maps output to the index of its closing fail event.
// Walk backwards so each repeated test uses only its own outcome.
func failedAttempts(events []goTestEvent) map[int]int {
	type key struct{ pkg, test string }
	failures := map[key]int{}
	attempts := map[int]int{}
	for i := len(events) - 1; i >= 0; i-- {
		e := events[i]
		k := key{e.Package, e.Test}
		switch e.Action {
		case "fail":
			failures[k] = i
		case "pass", "skip", "run", "start":
			delete(failures, k)
		case "output":
			if end, ok := failures[k]; ok {
				attempts[i] = end
			}
		}
	}
	return attempts
}

const raceWarning = "WARNING: DATA RACE"

var raceAccess = regexp.MustCompile(`^(Previous )?([Rr]ead|[Ww]rite) at (0x[[:xdigit:]]+) by (main goroutine|goroutine [0-9]+):$`)

// raceAccesses accepts two conflicting accesses in a delimited detector
// report. Consume each stack in function/location pairs, attributing only
// the first pair. An interruption between stacks invalidates the report.
func raceAccesses(gate Gate, pkg string, block []string) []Finding {
	if len(block) < 7 || block[0] != raceWarning {
		return nil
	}
	block = block[1:]
	var accesses []Finding
	var address, worker string
	writes := false
	for i := range 2 {
		if len(block) < 3 {
			return nil
		}
		match := raceAccess.FindStringSubmatch(block[0])
		if match == nil || (match[1] == "Previous ") != (i == 1) {
			return nil
		}
		if i == 1 && (match[3] != address || match[4] == worker) {
			return nil
		}
		address, worker = match[3], match[4]
		writes = writes || strings.EqualFold(match[2], "write")
		block = block[1:]
		for len(block) >= 2 && strings.HasSuffix(block[0], "()") {
			frame := goTestFrame.FindStringSubmatch(block[1])
			if frame == nil || parseLineNo(frame[2]) == 0 {
				return nil
			}
			if len(accesses) == i {
				accesses = append(accesses, Finding{
					File: resolveGoTestPath(gate, pkg, frame[1]), Line: parseLineNo(frame[2]),
					Rule: "go-test:data-race", Message: raceWarning, Source: gate.Executable,
				})
			}
			block = block[2:]
		}
		if len(accesses) != i+1 {
			return nil
		}
	}
	if !writes || (len(block) > 0 && !strings.HasPrefix(block[0], "Goroutine ")) {
		return nil
	}
	return accesses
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
// (-trimpath frames) strip the module path and join the target root.
// Locations with a directory component are module- or working-directory
// relative and join the gate scope. Base names resolve against the
// package directory derived from the import path with the module path
// removed; without a module path they join the gate scope.
func resolveGoTestPath(gate Gate, pkg, reported string) string {
	if filepath.IsAbs(reported) {
		return reported
	}
	module := gate.Module
	root := gate.ModuleRoot
	if root == "" {
		root = gate.Scope
	}
	if module != "" && (reported == module || strings.HasPrefix(reported, module+"/")) {
		return path.Join(root, strings.TrimPrefix(strings.TrimPrefix(reported, module), "/"))
	}
	if strings.Contains(reported, "/") {
		return path.Join(gate.Scope, reported)
	}
	switch {
	case module != "" && pkg == module:
		return path.Join(root, reported)
	case module != "" && strings.HasPrefix(pkg, module+"/"):
		return path.Join(root, strings.TrimPrefix(pkg, module+"/"), reported)
	default:
		return path.Join(gate.Scope, reported)
	}
}
