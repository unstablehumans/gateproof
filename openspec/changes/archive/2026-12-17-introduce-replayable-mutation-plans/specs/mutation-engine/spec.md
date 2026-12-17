# Spec Delta

## ADDED Requirements

### Requirement: Immutable scenario plan

A plan SHALL freeze one logical defect as ordered target-anchored additions with fixed paths and bytes, including only synthetic secret values. It SHALL bind the captured input, selected target and scenario ID and version. Replay SHALL use the frozen operations without rendering or generating secrets again.

#### Scenario: Consumers cannot alter the plan
- **WHEN** a caller changes generation inputs or the validator changes its copy of the affected path list
- **THEN** subsequent applications still produce the original paths and bytes, including identical synthetic values

#### Scenario: Foreign plan
- **WHEN** the capture, target identity, target language or root, scenario ID or version differs from the binding
- **THEN** application fails before any write even if the destination paths are free

### Requirement: Checked additions and exact replay

Each application SHALL preflight all additions for containment under the selected target, conflicts and absence before writing. It SHALL create only new regular files and verify that the resulting file set and bytes equal the captured input plus exactly the planned additions. An interrupted or failed application SHALL leave no usable partial result.

#### Scenario: Later operation conflicts
- **WHEN** a later path escapes a nested target, crosses a link, aliases another destination, conflicts with a file ancestor or names an existing entry
- **THEN** the plan is rejected without applying earlier additions or modifying any existing file

#### Scenario: Multi-file replay
- **WHEN** a scenario adds source and auxiliary test files in a nested module
- **THEN** every successful replay reproduces both files at the validated relative locations with their exact contents and retains all original files unchanged

#### Scenario: Replay diverges
- **WHEN** an expected file is missing, replaced by a link or has different bytes, or an unexpected file appears
- **THEN** verification fails even if the defect marker is still present
