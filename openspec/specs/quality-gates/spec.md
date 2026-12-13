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
