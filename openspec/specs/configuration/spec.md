# configuration Specification

## Purpose

Define the shared input contract for choosing a project configuration and validating the requested assessment before execution.

## Requirements

### Requirement: Configuration precedence and template

An explicit file SHALL take precedence over the project root's `.gateproof.yaml` without merging. Missing or unreadable input SHALL be reported. The embedded template SHALL be available on request without writing to the project or silently enabling gates.

#### Scenario: Explicit file wins
- **WHEN** a valid explicit file is supplied alongside an invalid default
- **THEN** only the explicit file determines the configuration

#### Scenario: Missing explicit file
- **WHEN** an explicit file is missing and a valid default exists
- **THEN** loading fails with a file error

#### Scenario: Default file and template
- **WHEN** no file is specified
- **THEN** GateProof uses the root configuration or reports its absence
- **AND** requesting the embedded template separately yields valid version 1 YAML with no active commands

### Requirement: Strict versioned input

The system SHALL accept one YAML mapping with integer `version: 1` and recognized, correctly typed fields. It SHALL reject duplicate keys, aliases, merges, unsupported versions and extra documents. Validation errors SHALL identify the field or input location and reason without disclosing raw values.

#### Scenario: Invalid document
- **WHEN** a document contains an unknown nested field, duplicate key, wrong scalar type, unsupported version, alias, merge or second document
- **THEN** validation fails before execution with a diagnostic locating the problem

#### Scenario: Redacted diagnostic
- **WHEN** a malformed gate argument contains a synthetic secret
- **THEN** the diagnostic identifies the offending location without displaying the argument or the YAML line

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

### Requirement: Deterministic scenario selection

The system SHALL support standard, extended and custom selection from the embedded catalog. It SHALL restrict the profile by the union of included categories and IDs when present, then subtract excluded categories and IDs. Custom selection SHALL require an inclusion and start from the whole catalog. Results SHALL be unique in scenario ID order.

#### Scenario: Exclusion wins
- **WHEN** an extended selection includes a category and a member ID and excludes that ID
- **THEN** the remaining members appear once in ID order

#### Scenario: Optional scenario
- **WHEN** an optional ID is explicitly included
- **THEN** custom selection can select it and standard selection cannot expand beyond its profile

#### Scenario: Unknown selection
- **WHEN** a profile, category or scenario ID is unknown or custom has no inclusions
- **THEN** validation fails without silently expanding the requested selection

### Requirement: Limits and presentation settings

The configuration SHALL preserve positive assessment timeout and output byte limits, terminal or JSON reporting and a locale preference. Defaults SHALL be deterministic. A caller's stricter limits SHALL prevail over project settings.

#### Scenario: Apply defaults
- **WHEN** a configuration specifies only version 1
- **THEN** the standard profile, bounded time and output, terminal reporting and default English locale apply without adding gates

#### Scenario: Stricter caller limits
- **WHEN** the project requests JSON, Russian messages and an output limit above the caller's ceiling
- **THEN** the effective settings retain JSON and Russian and cap the output at the ceiling

#### Scenario: Repository cannot raise an unspecified ceiling
- **WHEN** the captured configuration requests 9000 hours and 4 MiB per gate and the caller sets only a 2 MiB output ceiling
- **THEN** the effective timeout is 15 minutes and combined output is capped at 2 MiB per gate

#### Scenario: Invalid settings
- **WHEN** a limit is zero, negative or overflows, or an unsupported report format is specified
- **THEN** validation identifies the invalid setting

### Requirement: Strict source paths

YAML v1 SHALL accept an optional `source` mapping with only optional `include` and `exclude` sequences of unique strings per list. Paths SHALL use the portable project path rules, literal case-sensitive repository-relative slash components and no root dot, glob syntax or normalization. An explicit include list SHALL be nonempty.

#### Scenario: Invalid selection
- **WHEN** a document contains null, a scalar list, a non-string entry, duplicate path within a list, empty include, unknown key, empty path, absolute or drive path, backslash, control, empty or dot component, traversal, wildcard or bracket pattern in the source settings
- **THEN** validation rejects the offending field or location without echoing values

### Requirement: Selection by component

Absent source, an empty mapping or omitted include SHALL start with all eligible files. Otherwise inclusion SHALL take the union of named files and directory trees. Exclusions SHALL subtract exact files and whole trees last. Omitted or empty exclusions SHALL remove nothing. An exclusion covering an explicit include SHALL be a configuration error. Unmatched exclusions SHALL be harmless.

#### Scenario: Overlapping directories
- **WHEN** include names `lib` and `lib/core` and exclude names `lib/tmp` and an absent path
- **THEN** eligible files under core occur once, and neither `lib/tmp` nor `library` nor `Lib` contributes files

#### Scenario: Contradictory inputs
- **WHEN** exclude names an explicitly included file or an ancestor of an explicit include
- **THEN** static validation fails regardless of order

#### Scenario: Subtract only
- **WHEN** only exclude lists `testdata`
- **THEN** selection preserves every otherwise eligible file outside that root entry

### Requirement: Additional directory permission

YAML v1 SHALL accept an optional top-level boolean `allow_custom_targets`. The effective document alone SHALL determine whether paths outside its eligible list are allowed. Permission SHALL NOT change list membership or ID selection.

#### Scenario: Discovery
- **WHEN** targets are omitted or empty
- **THEN** omitted, true and false respectively allow, allow and deny additional paths while listing discovered targets

#### Scenario: Declarations
- **WHEN** targets are nonempty
- **THEN** omitted, true and false respectively deny, allow and deny additional paths while listing only declarations

#### Scenario: Wrong type
- **WHEN** permission is null or a quoted string
- **THEN** validation rejects the field without applying a default

### Requirement: Common target gate declarations

YAML v1 SHALL accept optional top-level `target_gates` as an ordered list using the existing gate schema, empty by default. Validation SHALL check all definitions and adapters and reject duplicate names within the combined repository and common groups or their union with any one declaration.

#### Scenario: Conflicts before selection
- **WHEN** a common gate repeats another common, repository or even unselected named gate name, uses an unknown adapter or has malformed criteria
- **THEN** configuration validation fails with a field diagnostic

#### Scenario: Independent names
- **WHEN** two different targets use the same local gate name absent from both shared groups
- **THEN** that reuse is valid
