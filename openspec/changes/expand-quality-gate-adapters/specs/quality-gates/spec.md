# Spec Delta

## ADDED Requirements

### Requirement: golangci-lint JSON adapter

The golangci-lint adapter SHALL normalize golangci-lint v2 JSON output into
findings: each issue's linter name SHALL become the rule, its text the
message, and its position's filename and line the location, resolved like
text-adapter paths (scope-relative joining, absolute paths left for runner
relativization). A findings input that is not valid golangci-lint JSON SHALL
produce an explicit adapter error, never zero findings.

#### Scenario: Issue normalized
- **WHEN** the findings input contains one issue from linter `gosec` with text starting `G501:`, severity `medium` and position `crypto/weak.go` line 4
- **THEN** the adapter produces one finding with rule `gosec`, message containing `G501`, severity medium and file `crypto/weak.go` resolved against the gate scope

#### Scenario: Clean report
- **WHEN** a completed run reports an empty issue list
- **THEN** the adapter returns zero findings without error

#### Scenario: Invalid JSON
- **WHEN** the findings input is not a valid golangci-lint JSON document
- **THEN** the adapter reports an explicit parse error and the gate result is incomplete

### Requirement: Go test adapter

The go test adapter SHALL normalize `go test -json` (test2json) event
streams: each diagnostic line (`file:line: message`) in the output of a
failing test, and each package-level diagnostic line, SHALL become a finding
with the enclosing test name as the rule. Event streams that are not valid
test2json SHALL produce an explicit adapter error.

#### Scenario: Failing test in a subpackage
- **WHEN** a package `example.com/mod/crypto` fails with output line `weak_test.go:8: expected nil digest` and the module path `example.com/mod` is available
- **THEN** the adapter produces a finding with rule `TestWeak`, line 8 and file `crypto/weak_test.go`

#### Scenario: Package-level failure
- **WHEN** a package reports a compile diagnostic `weak.go:9:5: undefined: x` without a failing test
- **THEN** the adapter produces a finding with line 9 and file resolved against the package directory

#### Scenario: Missing JSON flag
- **WHEN** a gate runs `go test` without `-json` and the findings input is plain text
- **THEN** the adapter reports an explicit parse error and the gate result is incomplete

#### Scenario: Clean pass
- **WHEN** all tests pass with no diagnostic output
- **THEN** the adapter returns zero findings without error

### Requirement: Module-aware location resolution

The engine SHALL provide the selected target's module path as runtime
metadata on the gate definitions it executes, derived from language-module
target facts; the module path SHALL NOT be settable through configuration.
Package-relative locations reported by tools SHALL resolve against the
package directory derived from the reported package import path with the
module path removed; without a module path, locations resolve against the
gate scope.

#### Scenario: Engine enriches gates
- **WHEN** the engine runs the configured gates for a selected Go target with module path `example.com/mod`
- **THEN** every gate copy carries that module path as runtime metadata

#### Scenario: Module path is not configuration
- **WHEN** a configuration document declares a module path on a gate
- **THEN** validation rejects the declaration as an unknown field

#### Scenario: Fallback without module path
- **WHEN** a package-relative location is reported and no module path is available
- **THEN** the location resolves against the gate scope

### Requirement: Gitleaks adapter

The gitleaks adapter SHALL normalize gitleaks JSON reports: each finding's
rule ID SHALL become the rule, its description the message, its file and
start line the location resolved like text-adapter paths. Matched secret
material (secret and match values) SHALL NOT appear in normalized findings
or in adapter errors. Invalid input SHALL produce an explicit adapter error.

#### Scenario: Leak normalized without secret material
- **WHEN** the findings input reports rule `github-pat` in file `.env` at start line 2 with a matched secret value
- **THEN** the adapter produces one finding with rule `github-pat`, file `.env` resolved against the gate scope and line 2
- **AND** the finding contains no secret material

#### Scenario: Empty report
- **WHEN** a completed run reports an empty leak list
- **THEN** the adapter returns zero findings without error

#### Scenario: Invalid JSON
- **WHEN** the findings input is not a valid gitleaks JSON document
- **THEN** the adapter reports an explicit parse error without echoing raw content and the gate result is incomplete

### Requirement: SARIF adapter

The SARIF adapter SHALL normalize SARIF 2.1.0 documents: each result of each
run SHALL become a finding with the rule ID as rule, the message text as
message, and the physical location's artifact URI and region start line as
the location, resolved like text-adapter paths. Documents that are not valid
SARIF 2.1.0 SHALL produce an explicit adapter error.

#### Scenario: Multi-run document normalized
- **WHEN** the findings input contains results from two runs with rule IDs, messages and physical locations
- **THEN** the adapter produces one finding per result with the common fields populated

#### Scenario: Result without location
- **WHEN** a result carries a rule ID and message but no physical location
- **THEN** the adapter produces a finding with an empty file and zero line

#### Scenario: Unsupported version
- **WHEN** the document declares a SARIF version other than 2.1.0
- **THEN** the adapter reports an explicit parse error and the gate result is incomplete

### Requirement: Configurable pattern adapter

The pattern adapter SHALL normalize findings input lines against the gate's
declared regular expression: a matching line SHALL become a finding populated
from the named capture groups (file, line, rule, message), and lines that do
not match SHALL be ignored as tool chatter. The expression SHALL be provided
per gate through configuration and validated before execution.

#### Scenario: Matching line becomes a finding
- **WHEN** the declared pattern captures file, line, rule and message and the findings input contains a matching line
- **THEN** the adapter produces a finding with the captured values, the file resolved against the gate scope

#### Scenario: Non-matching lines are ignored
- **WHEN** the findings input contains progress or summary lines that do not match the declared pattern
- **THEN** those lines produce no findings and no error

#### Scenario: Clean output yields no findings
- **WHEN** a completed gate produces findings input where no line matches
- **THEN** the adapter returns zero findings without error

### Requirement: Adapter severity mapping

Adapters whose input reports severity or level SHALL map it onto the finding
severity: golangci-lint severity names (low, medium, high, critical) map
directly, and SARIF levels map error to high, warning to medium and note to
low. Unrecognized or absent values SHALL leave the severity unknown without
failing the run; findings from adapters without severity input keep severity
unknown.

#### Scenario: Recognized severities map
- **WHEN** golangci-lint reports severity `medium` and a SARIF result reports level `warning`
- **THEN** the findings carry medium severity

#### Scenario: Unrecognized value stays unknown
- **WHEN** an adapter reports a severity value outside the mapping
- **THEN** the finding severity is unknown and the run completes normally
