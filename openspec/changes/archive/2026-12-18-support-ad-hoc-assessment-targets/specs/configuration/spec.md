## ADDED Requirements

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
