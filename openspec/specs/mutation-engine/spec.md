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
