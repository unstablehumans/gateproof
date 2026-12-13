# Spec Delta

## MODIFIED Requirements

### Requirement: Project and gate declarations

Configuration SHALL accept optional targets with unique IDs, registered languages and unique language/path pairs. Repository and target gates SHALL carry the declared command, arguments, working scope, adapter, findings source, timeout and success and blocking criteria. A gate MAY additionally declare a pattern regular expression for the pattern adapter. Gate names SHALL be unique within each effective set.

#### Scenario: Arguments and criteria survive loading
- **WHEN** a valid definition contains an argument with spaces, a literal environment reference and distinct success and blocking exit codes
- **THEN** the argument boundaries, literal text, findings source and both criteria are preserved

#### Scenario: Pattern survives loading
- **WHEN** a valid pattern-adapter gate declares a regular expression with the required capture groups
- **THEN** the declared pattern is preserved for the gate without altering other declarations

#### Scenario: Invalid declarations
- **WHEN** a target is duplicated, its language is unsupported, a required gate field is absent, a timeout is nonpositive or a target gate duplicates a repository gate name
- **THEN** validation fails for the offending declaration

#### Scenario: Portable paths
- **WHEN** a target, gate scope or findings file specifies an absolute path, parent traversal or platform-specific escape
- **THEN** validation rejects the path before accessing it

## ADDED Requirements

### Requirement: Pattern option validation

A gate's declared pattern SHALL be validated before execution: it SHALL be
present only when the gate's adapter is the pattern adapter, it SHALL compile
as a regular expression, and it SHALL contain the named capture groups file
and message. Violations SHALL fail validation naming the gate and the reason.

#### Scenario: Pattern on another adapter rejected
- **WHEN** a gate with the text adapter also declares a pattern
- **THEN** validation fails naming the gate and the pattern field

#### Scenario: Uncompilable pattern rejected
- **WHEN** a pattern-adapter gate declares an expression that does not compile
- **THEN** validation fails before execution naming the gate

#### Scenario: Missing capture group rejected
- **WHEN** a pattern-adapter gate declares a compiling expression without the file or message capture group
- **THEN** validation fails before execution naming the missing group
