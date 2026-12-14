# Spec Delta

## ADDED Requirements

### Requirement: Dependency preparation operation

The module contract SHALL include a dependency preparation operation.
Invoked once per assessment with the selected target and the unmodified
baseline workspace, it SHALL resolve the target's dependencies into
caller-resolved host caches so that gate commands can run against them
without network access, and SHALL fail explicitly when it cannot. A
language without resolved dependencies SHALL complete it without work.

#### Scenario: Language without resolved dependencies
- **WHEN** the synthetic test language receives a dependency preparation request
- **THEN** the operation completes without error, tool invocation or change to the workspace

#### Scenario: Preparation changes no gate input
- **WHEN** dependency preparation completes for a target
- **THEN** the workspace files are unchanged, no project test has run and no gate result or detection evidence exists

#### Scenario: Contract test kit exercises preparation
- **WHEN** a language module is run through the shared contract test kit
- **THEN** dependency preparation is exercised and a module whose preparation fails violates the contract

### Requirement: Native Go dependency preparation

Native Go preparation SHALL resolve the dependencies needed to build and
test the selected module into the caller-resolved host module cache from
the pinned public proxy before any gate runs, without building or running
project tests and without changing the workspace. Fetches SHALL write only to the
caller-resolved host caches. Failures and interruptions SHALL fail closed
with explicit errors that do not expose raw tool output.

#### Scenario: Dependencies resolved once
- **WHEN** a module imports packages from the public proxy that are not yet cached and the assessment runs a baseline and several scenarios
- **THEN** the dependencies are fetched once into the caller-resolved host module cache before the first gate and no gate downloads them
- **AND** a later assessment of the same module performs no download

#### Scenario: Dependency unavailable from the proxy
- **WHEN** a required dependency cannot be resolved from the pinned proxy
- **THEN** preparation fails with an explicit error before any gate runs, without exposing raw dependency output

#### Scenario: Interrupted preparation
- **WHEN** preparation is cancelled or exceeds its deadline
- **THEN** it reports the interruption without reporting success

### Requirement: Vendor-mode Go modules need no download

When gate commands use the selected module's vendor directory, which
requires a vendor directory and a `go` directive of 1.14 or later, native
Go dependency preparation SHALL perform no download and no network access.
For older or absent directives gate commands run in module mode, so
preparation SHALL resolve the dependencies as for any other module.

#### Scenario: Module in vendor mode
- **WHEN** the selected module has a vendor directory and a `go` directive of 1.14 or later, and preparation runs without network access
- **THEN** preparation succeeds without using the proxy and the vendored dependencies are unchanged

#### Scenario: Older manifest ignores the vendor directory
- **WHEN** the selected module has a vendor directory but its `go` directive is below 1.14 or absent
- **THEN** preparation resolves the dependencies as for a module without vendor mode

### Requirement: Go gates run offline against host caches

Go gate commands SHALL run against the caller-resolved host module and
build caches with dependency and toolchain fetching disabled, under one
environment supplied by the trusted host composition for baseline and
scenario gates alike. A gate SHALL fail explicitly rather than fetch a
missing dependency.

#### Scenario: Gates reuse prepared dependencies
- **WHEN** baseline and scenario gates run after dependency preparation
- **THEN** they resolve modules and build artifacts from the caller-resolved host caches without network access
- **AND** build artifacts of dependencies are reused across scenarios and later assessments

#### Scenario: Gate requires an uncached dependency
- **WHEN** a gate command requires a dependency that is absent from the caller-resolved host caches
- **THEN** the gate fails with the go command's own diagnostic and performs no download

#### Scenario: Baseline and scenario gates share one policy
- **WHEN** the same gate runs on the baseline and on a mutated workspace
- **THEN** both runs receive the same dependency policy and cache locations

## MODIFIED Requirements

### Requirement: Language module contract

The system SHALL provide a single language module contract covering project detection (candidate targets with generic metadata), toolchain preparation, dependency preparation, scenario applicability evaluation, and mutation validation. Contract operations SHALL be defined in language-neutral terms so that implementing a new toolchain requires no contract changes.

#### Scenario: Contract test kit validates a module
- **WHEN** a language module is run through the shared contract test kit
- **THEN** every contract operation is exercised and a module failing any operation fails the kit

#### Scenario: New toolchain needs no contract change
- **WHEN** a language with a non-Go toolchain (for example the synthetic test language) implements the contract
- **THEN** the core invokes all operations through the same contract without language-specific code paths

### Requirement: Module operations stay inside the workspace

All language module operations (detection, toolchain preparation, dependency preparation, applicability evaluation, mutation validation) SHALL operate only within the workspace root; file or process access outside the workspace SHALL fail with an explicit containment error.

#### Scenario: Detection reads only workspace files
- **WHEN** a module performs project detection on a workspace
- **THEN** all file access resolves inside the workspace root

#### Scenario: Outside path is rejected
- **WHEN** a module operation references a path outside the workspace root
- **THEN** the operation fails with a containment error and nothing outside the workspace is read or modified
