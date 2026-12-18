# quality-gates Specification

## Purpose

Defines how user-configured quality gates are represented, executed and normalized: the gate model, direct command execution, result capture, and the adapter contract that turns tool output into findings.

## Requirements

### Requirement: Gate model

Each quality gate SHALL be defined by a unique name, an executable, an argument list, a working directory or scope, an adapter, a timeout, and declared success and blocking criteria. Gate definitions SHALL be validated: duplicate names and missing required fields SHALL be rejected with explicit errors.

#### Scenario: Valid gate definition accepted
- **WHEN** a gate definition contains all required fields with a unique name
- **THEN** the definition validates successfully

#### Scenario: Duplicate gate name rejected
- **WHEN** two gate definitions share the same name
- **THEN** validation fails with an explicit error naming the name

#### Scenario: Missing field rejected
- **WHEN** a gate definition lacks a required field
- **THEN** validation fails with an explicit error naming the field

### Requirement: Direct execution without implicit shell

Gate commands SHALL be executed as direct process invocations of the executable with the exact declared argument list; no implicit shell SHALL be introduced, and arguments SHALL NOT be combined into a shell command string.

#### Scenario: Exact argument list preserved
- **WHEN** a gate runs
- **THEN** the process receives the declared arguments verbatim, without shell interpolation or concatenation

### Requirement: Gate result capture

Every gate run SHALL produce a result capturing the exit code, standard output, standard error and duration. A run that exceeds its declared timeout SHALL be marked as timed out in the result.

#### Scenario: Completed run captures outputs
- **WHEN** a gate process completes
- **THEN** its result contains exit code, standard output, standard error and duration

#### Scenario: Timed-out run marked
- **WHEN** a gate run exceeds its declared timeout
- **THEN** the result is marked as timed out

### Requirement: Findings normalization through adapters

Tool output SHALL be normalized into a common findings model carrying at least file, line, rule, message, severity and source tool, through adapters selected per gate. Adapters SHALL be independent of language modules. Unparseable output SHALL produce an explicit adapter error rather than silently empty findings.

#### Scenario: Sample output normalized
- **WHEN** a configured adapter parses a representative tool output sample
- **THEN** the output is normalized into findings with the common fields populated

#### Scenario: Unparseable output is an explicit error
- **WHEN** an adapter cannot parse the gate output
- **THEN** the adapter reports an explicit parse error and the run is not treated as zero findings

### Requirement: Blocking determined by declared criteria

Whether a gate result counts as blocking SHALL be determined by the gate's declared blocking criteria, not inferred by the engine. Exit code semantics SHALL be part of the declared criteria rather than an implicit engine rule.

#### Scenario: Declared criteria decide blocking
- **WHEN** a gate result satisfies the gate's declared blocking criteria
- **THEN** the result is marked blocking

#### Scenario: Non-matching criteria are not blocking
- **WHEN** a gate result does not satisfy the declared blocking criteria
- **THEN** the result is not marked blocking even if the exit code is nonzero

### Requirement: Native gate execution facts
The runner SHALL execute the prepared command in the effective scope of the gate's own copy and retain its identity, duration, separate streams, termination reason and exit code when available. It SHALL retain a verified tool version when supplied and indicate when it is unknown. It SHALL NOT run undeclared gates or guess version commands.

#### Scenario: Repository and target scopes
- **WHEN** a repository gate and a gate scoped to a subdirectory of the selected target run
- **THEN** each observes the corresponding prepared directory in its own copy and receives its exact arguments including empty strings, spaces and shell metacharacters
- **AND** no additional gate or implicit version probe runs

#### Scenario: Normal nonzero exit
- **WHEN** an approved command produces parseable output and exits normally with a declared blocking code
- **THEN** the adapter receives the selected input and the result retains the actual code for criteria evaluation
- **AND** the code alone provides no evidence of detection

### Requirement: Declared findings input
Only the selected findings source SHALL be provided for normalization. Stream selection SHALL preserve stream identity. File selection SHALL require a new regular file inside the effective working directory, reject links and pre-existing destinations and enforce the remaining output budget. The original captured streams SHALL remain separate from adapter input.

#### Scenario: Stream selection
- **WHEN** both streams contain findings and the source selects stdout, stderr or both
- **THEN** the adapter sees only the selected streams in their respective channels and the result retains both streams

#### Scenario: File selection in a nested scope
- **WHEN** the gate creates its declared report relative to its working directory and writes unrelated console output
- **THEN** only the report contents reach the adapter and the console output remains in the result

#### Scenario: Stale or unsafe report
- **WHEN** the report already exists before launch, is missing after exit, resolves through a link, aliases another file or is a special file
- **THEN** the gate reports an infrastructure error without normalizing the report or reading an external target

#### Scenario: Excess report bytes
- **WHEN** stdout and stderr together use six bytes of a ten-byte allowance and the report contains five bytes
- **THEN** the result records overflow and the adapter receives no partial report

### Requirement: Incomplete execution cannot supply evidence
A gate timeout, failure to start, abnormal termination, capture failure or unusable findings input SHALL leave the gate incomplete with an explicit reason and no usable findings. Only complete input from a normal exit SHALL be normalized. Adapter failures SHALL also leave the result incomplete.

#### Scenario: Finding-like text before failure
- **WHEN** a process emits apparent evidence and then times out, is terminated by a signal or exceeds its output limit
- **THEN** the result distinguishes the cause, skips normalization and matches neither success nor blocking criteria

#### Scenario: Adapter rejects completed output
- **WHEN** a process exits with a declared success code but parsing fails
- **THEN** the gate reports an adapter error and cannot establish detection or a reliable absence of findings

### Requirement: Diagnostic text adapter

The text adapter SHALL normalize diagnostic lines of the form
`file:line:column: message`, with an optional trailing `(rule)` marker, from
the gate's declared findings input. A line that resembles a diagnostic
location but cannot be parsed completely SHALL produce an explicit adapter
error; lines without a diagnostic shape SHALL be ignored.

#### Scenario: Diagnostic line becomes a finding
- **WHEN** the findings input contains a line `internal/crypto/weak_hash.go:12:9: G401: weak cryptographic primitive (gosec)`
- **THEN** the adapter produces a finding with the line's file and line number, the message text and rule `gosec`

#### Scenario: Malformed diagnostic line errors
- **WHEN** a line resembles a diagnostic location but cannot be parsed completely
- **THEN** the adapter reports an explicit error and the gate result is incomplete with no findings

#### Scenario: Tool chatter is ignored
- **WHEN** the findings input contains summary or progress lines without a diagnostic shape
- **THEN** those lines produce no findings and no error

#### Scenario: Clean output yields no findings
- **WHEN** a completed gate produces findings input with no diagnostic lines
- **THEN** the adapter returns zero findings without error

### Requirement: Workspace-relative finding paths

Text adapter findings SHALL carry workspace-relative file paths. A path
reported relative to the gate's working scope SHALL be resolved against it,
and a path reported as an absolute location inside the workspace SHALL be
relativized.

#### Scenario: Scope-relative path is resolved
- **WHEN** a gate scoped to `services/api` reports `defect.go:3:1: unreachable code`
- **THEN** the finding's file path is `services/api/defect.go`

#### Scenario: Absolute path is relativized
- **WHEN** a tool reports a finding with an absolute path inside the workspace
- **THEN** the finding's file path is workspace-relative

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

The engine SHALL provide the selected target's module path and owning directory as runtime
metadata on the gate definitions it executes, derived from language-module
target facts; the module path SHALL NOT be settable through configuration.
Package-relative locations reported by tools SHALL resolve against the
package directory derived from the reported package import path with the
module path removed; without a module path, locations resolve against the
gate scope.

#### Scenario: Engine enriches gates
- **WHEN** the engine runs the configured gates for a selected Go target with module path `example.com/mod`
- **THEN** every gate copy carries that module path and owning directory as runtime metadata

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

Adapters whose input reports severity SHALL map it onto the finding
severity: golangci-lint severity names (low, medium, high, critical) map
directly. Unrecognized or absent values SHALL leave the severity unknown
without failing the run; findings from adapters without severity input keep
severity unknown.

#### Scenario: Recognized severities map
- **WHEN** golangci-lint reports severity `medium`
- **THEN** the finding carries medium severity

#### Scenario: Unrecognized value stays unknown
- **WHEN** an adapter reports a severity value outside the mapping
- **THEN** the finding severity is unknown and the run completes normally

### Requirement: Go race diagnostic attribution

The go-test adapter SHALL retain the data race diagnostic at the direct
conflicting access locations in a complete race report from a failing
test or package using the distinct rule `go-test:data-race`. It SHALL
preserve ordinary diagnostic and frame findings with their test names
and path resolution. Race attribution SHALL stay within the reporting
stream, package, test attempt and race block.

#### Scenario: Two conflicting accesses
- **WHEN** a failed test reports a data race between two source locations with absolute or module-prefixed paths
- **THEN** each direct access location has an additional finding with rule `go-test:data-race` and message `WARNING: DATA RACE`
- **AND** caller frames and goroutine creation frames receive no race attribution

#### Scenario: Unrelated or incomplete trace
- **WHEN** a panic, a bare frame, a race heading without both access traces, or a passing test mentions the same source file
- **THEN** the adapter produces no race attribution from that output

#### Scenario: Interleaved package output
- **WHEN** another package or test emits frames between the two conflicting accesses
- **THEN** those frames cannot acquire or complete the first test's race diagnostic

#### Scenario: Repeated test name
- **WHEN** a passing attempt prints a race report and a later attempt with the same name fails for another reason
- **THEN** neither attempt produces a `go-test:data-race` finding

#### Scenario: Ordinary diagnostic mentions the warning
- **WHEN** a failed test prints `file.go:7: no WARNING: DATA RACE was observed` without a race report
- **THEN** the ordinary diagnostic keeps its test name and supplies no race rule or CONC-001 evidence

### Requirement: SARIF findings input

The adapter registry SHALL provide `sarif` for direct, located SARIF
2.1.0 results from a configured findings stream or file. It SHALL not
fetch external content or infer detection from process status.

#### Scenario: Located findings
- **WHEN** a valid report supplies multiple runs with rule identifiers, messages and physical file and line locations
- **THEN** the adapter preserves order, rule, text, primary line, normalized path and gate executable through the shared findings model
- **AND** an explicit empty results list yields no findings

#### Scenario: Unusable input
- **WHEN** input is malformed, unsupported, ambiguous, externally referenced, suppressed or reports an unsuccessful invocation
- **THEN** normalization fails without disclosing raw content or counting a successful evaluation

### Requirement: Reliable gate report interpretation

Structured adapters SHALL reject malformed results without crediting a
miss. Module-aware diagnostics SHALL distinguish the owning module root, selected directory and command scope.

#### Scenario: Invalid entries and suffixes
- **WHEN** gitleaks or golangci-lint input includes null or incomplete issues or unexpected trailing content
- **THEN** the adapter rejects the report while valid empty lists and the pinned lint summary remain supported

#### Scenario: Nested command
- **WHEN** a gate runs below a selected target and reports a package-relative diagnostic or a trimmed module path
- **THEN** the location resolves once from the owning module root, retaining scope fallback for unrelated packages

#### Scenario: Service path appears once
- **WHEN** a gate under `service1` in root module `example.org/platform` reports `auth_test.go` for `example.org/platform/service1/internal/auth`
- **THEN** the location is `service1/internal/auth/auth_test.go` and the same module-prefixed frame resolves identically

#### Scenario: Nested module and command
- **WHEN** the owner is `tools/tool2`, the target is `tools/tool2/cmd` and the gate runs in `tools/tool2/cmd/api`
- **THEN** a module-prefixed frame with suffix `cmd/api/check.go` and a command-relative `./check.go` both resolve to `tools/tool2/cmd/api/check.go`

### Requirement: Split diagnostic identity

The SARIF adapter SHALL support separately supplied gosec rule IDs and
diagnostic text without attributing another defect sharing the same ID.

#### Scenario: Distinct TLS findings
- **WHEN** G402 and its diagnostic text occur in separate fields on the expected file
- **THEN** the certificate check diagnostic matches TLS-001 and the minimum version diagnostic matches TLS-002
- **AND** exchanging the messages or supplying an unrelated G402 diagnostic gives no matching evidence
