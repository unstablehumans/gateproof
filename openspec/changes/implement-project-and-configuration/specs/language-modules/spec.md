# Spec Delta

## ADDED Requirements

### Requirement: Go target discovery

The Go module SHALL discover one target per eligible directory containing a valid `go.mod`, including the root and nested modules. Results SHALL have stable unique identifiers, repository-relative paths and generic metadata for module path and declared Go and toolchain versions when present. Discovery SHALL operate without invoking tools or resolving dependencies.

#### Scenario: Repository with multiple modules
- **WHEN** a repository contains a root module, a nested module and a vendored dependency with its own manifest
- **THEN** discovery returns the root and nested targets in stable order with their own metadata and excludes the vendored dependency

#### Scenario: No module
- **WHEN** no eligible manifest exists
- **THEN** discovery returns no Go candidates and other language modules can still participate

#### Scenario: Unreadable or invalid manifest
- **WHEN** an eligible manifest cannot be read, is malformed or lacks a module declaration
- **THEN** discovery returns an error identifying the manifest without exposing its contents

### Requirement: Go toolchain facts and applicability

The Go module SHALL distinguish declared version requirements from verified toolchain facts and supply the selected target's facts and contained files to applicability conditions. Unavailable or failed toolchain checks SHALL produce explicit errors whenever required.

#### Scenario: Declared and verified versions differ
- **WHEN** a manifest requests a version and the supplied toolchain reports a different compatible version
- **THEN** the two values remain distinguishable and the applicability condition receives the verified version

#### Scenario: Inapplicable target
- **WHEN** an applicability condition rejects a target because a dependency is absent
- **THEN** the module preserves the condition's reason independently of configured gates

#### Scenario: Toolchain unavailable
- **WHEN** toolchain preparation has no provider or the provider fails
- **THEN** preparation fails without inferring an installed version from the manifest

### Requirement: Go mutation checks

The Go module SHALL verify the defect against contained files and classify toolchain diagnostics by membership in the mutation's file set. Failure to perform a check SHALL remain distinct from a completed check reporting defects or unrelated issues.

#### Scenario: Defect absent or unrelated errors present
- **WHEN** the defect check fails or a completed toolchain check reports an error outside the added files
- **THEN** validation reports the absent defect or unrelated issue so the scenario is invalid

#### Scenario: Check cannot complete
- **WHEN** the toolchain check fails to start or is cancelled
- **THEN** validation returns the error without reporting successful validation or detection
