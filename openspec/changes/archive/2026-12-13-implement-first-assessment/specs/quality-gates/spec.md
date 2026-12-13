# Spec Delta

## ADDED Requirements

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
