# Spec Delta

## ADDED Requirements

### Requirement: Target-relative scenario paths

Scenario implementation file paths and evidence file predicates SHALL be
declared relative to the selected target's root and SHALL be valid relative
paths at load time. Implementation paths SHALL be anchored at the selected
target's root when a mutation is applied, and evidence file predicates SHALL be
anchored at the same root when findings are matched, so that injected files and
evidence correspond for any detected target location.

#### Scenario: Nested target injection

- **WHEN** a scenario implementation declares `internal/defect/defect.go` and runs against a target rooted at `services/api`
- **THEN** the mutation adds the file at `services/api/internal/defect/defect.go`

#### Scenario: Evidence matches in a nested target

- **WHEN** a gate reports a finding on the injected file inside the nested target
- **THEN** the finding satisfies the scenario's evidence file predicate

#### Scenario: Root target

- **WHEN** the same scenario runs against a target at the workspace root
- **THEN** the file is added at `internal/defect/defect.go` and evidence matches findings there

#### Scenario: Invalid path rejected at load

- **WHEN** a scenario declares an implementation path or evidence file predicate that is not a valid relative path
- **THEN** catalog validation fails naming the scenario and the field
