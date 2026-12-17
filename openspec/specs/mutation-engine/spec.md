# mutation-engine Specification

## Purpose

Deterministic injection of scenario implementations into an isolated workspace as controlled, add-only file operations.

## Requirements

### Requirement: Add-only file operations

A mutation SHALL only add new files (source, configuration and auxiliary test files). Overwriting or deleting an existing workspace file SHALL be rejected with an explicit error, leaving the workspace unchanged.

#### Scenario: New files added
- **WHEN** a mutation is applied to a workspace that lacks its target files
- **THEN** the files are created with the rendered content

#### Scenario: Existing file not overwritten
- **WHEN** a mutation targets a file that already exists in the workspace
- **THEN** the mutation is rejected with an explicit error and the existing file is unchanged

### Requirement: Workspace containment

Mutation file operations SHALL stay within the workspace root; any rendered path resolving outside the workspace SHALL be rejected with an explicit error.

#### Scenario: Escaping path rejected
- **WHEN** a rendered path resolves outside the workspace root
- **THEN** the mutation is rejected with a containment error

### Requirement: Deterministic rendering

Rendering a scenario implementation SHALL be deterministic: the same implementation applied to identical workspace states SHALL produce byte-identical file sets and file contents.

#### Scenario: Repeated application is identical
- **WHEN** the same mutation is applied to two identical workspaces
- **THEN** the resulting file sets and file contents are byte-identical

### Requirement: Mutation validation semantics

After a mutation is applied, validation SHALL verify that the injected defect is present and that the toolchain reports no errors unrelated to the injected change. Failed validation SHALL yield an INVALID scenario outcome, never MISSED.

#### Scenario: Unrelated toolchain error invalidates
- **WHEN** validation reports toolchain errors unrelated to the injected change
- **THEN** the scenario outcome is INVALID

#### Scenario: Missing defect invalidates
- **WHEN** the injected defect is not present after application
- **THEN** the scenario outcome is INVALID

### Requirement: Synthetic secrets only

Any secret-like value introduced by a mutation SHALL be synthetic: generated for the mutation and not derived from real credentials. Mutations SHALL NOT copy secret material from the assessed project or the host.

#### Scenario: Injected token is synthetic
- **WHEN** a mutation injects a token, password or key
- **THEN** the value is a synthetic marker value not derived from any real secret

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
