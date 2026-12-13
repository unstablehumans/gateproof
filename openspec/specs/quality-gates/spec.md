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
