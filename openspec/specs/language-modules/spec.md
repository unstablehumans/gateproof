# language-modules Specification

## Purpose

Defines how language-specific behavior plugs into the language-agnostic core engine through a single module contract, and how supported languages are registered and addressed.

## Requirements

### Requirement: Language module contract

The system SHALL provide a single language module contract covering project detection (candidate targets with generic metadata), toolchain preparation, dependency preparation, scenario applicability evaluation, and mutation validation. Contract operations SHALL be defined in language-neutral terms so that implementing a new toolchain requires no contract changes.

#### Scenario: Contract test kit validates a module
- **WHEN** a language module is run through the shared contract test kit
- **THEN** every contract operation is exercised and a module failing any operation fails the kit

#### Scenario: New toolchain needs no contract change
- **WHEN** a language with a non-Go toolchain (for example the synthetic test language) implements the contract
- **THEN** the core invokes all operations through the same contract without language-specific code paths

### Requirement: Static language registry

The system SHALL maintain a static language registry populated explicitly at composition time. The registry SHALL list supported language identifiers in deterministic order, SHALL reject duplicate identifiers, and SHALL return an explicit error when an unregistered language identifier is requested. Dynamic loading of language modules SHALL NOT be supported.

#### Scenario: Supported languages are listed deterministically
- **WHEN** interfaces query the registry for supported languages
- **THEN** the registry returns all registered identifiers in a stable, sorted order

#### Scenario: Duplicate language registration fails
- **WHEN** two modules are registered with the same language identifier
- **THEN** registration fails with an explicit duplicate error before the engine starts

#### Scenario: Unsupported language is an explicit error
- **WHEN** a target or configuration references a language identifier that is not registered
- **THEN** the system returns an explicit unsupported-language error instead of falling back to another language

### Requirement: Module operations stay inside the workspace

All language module operations (detection, toolchain preparation, dependency preparation, applicability evaluation, mutation validation) SHALL operate only within the workspace root; file or process access outside the workspace SHALL fail with an explicit containment error.

#### Scenario: Detection reads only workspace files
- **WHEN** a module performs project detection on a workspace
- **THEN** all file access resolves inside the workspace root

#### Scenario: Outside path is rejected
- **WHEN** a module operation references a path outside the workspace root
- **THEN** the operation fails with a containment error and nothing outside the workspace is read or modified

### Requirement: Applicability is module-evaluated and scanner-independent

Scenario applicability SHALL be evaluated by the language module responsible for the target's language, based on language, toolchain, dependencies and project structure. Applicability SHALL NOT depend on whether a gate capable of detecting the defect is configured.

#### Scenario: Applicability reflects project conditions
- **WHEN** a scenario's applicability conditions are evaluated against a target
- **THEN** the module reports applicable or not applicable with a machine-readable reason

#### Scenario: No suitable scanner configured
- **WHEN** no gate capable of detecting a defect category is configured
- **THEN** the scenario remains applicable and its outcome reflects the gates' actual detection behavior

### Requirement: Adding a language requires no core rework

Adding a supported language SHALL require only a new module implementing the contract, its registration at composition time, and scenario implementations for it. Core engine packages SHALL NOT branch on language identifiers or depend on concrete language modules.

#### Scenario: Synthetic language extends the system
- **WHEN** the synthetic test language module is registered alongside existing languages
- **THEN** the core performs detection, applicability and validation flows for it without any core source change

#### Scenario: Import boundaries hold
- **WHEN** the dependency set of core engine packages is analyzed
- **THEN** no core package depends on a concrete language module package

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

### Requirement: Resolved Go toolchain
Native Go preparation SHALL let the approved go command select its own toolchain automatically from the target's manifest requirement, downloading an official toolchain from the pinned public module proxy when the local binary cannot satisfy it. The resolved effective version SHALL be reported for applicability and results, and declarations SHALL stay distinguishable. Fetches SHALL write only to the caller-resolved host caches. Resolution failures SHALL fail closed with explicit errors.

#### Scenario: Local version verified
- **WHEN** a nested target declares one Go version and the approved local toolchain reports a compatible version
- **THEN** the verified version is available to applicability and assessment results alongside the original declarations and no download occurs

#### Scenario: Manifest requires a newer toolchain
- **WHEN** a target declares a Go version newer than the approved local toolchain and the matching official toolchain exists
- **THEN** the go command fetches it from the pinned public module proxy into the caller-resolved host module cache, and later assessments reuse it without re-downloading
- **AND** preparation reports the effective toolchain version alongside the original declarations

#### Scenario: Unusable probe
- **WHEN** the approved tool is missing, returns an unrecognized version, fails or times out, the required toolchain is unavailable from the proxy, or the resolved version does not satisfy the declared requirement
- **THEN** preparation fails before baseline with an explicit error identifying the involved versions without exposing raw tool output

### Requirement: Native Go mutation validation
Go validation SHALL compile the target subtree including test sources without running project tests, adding a user gate or changing the gate input. Checks SHALL use contained project inputs, resolve missing dependencies from the pinned public proxy via the caller-resolved host caches, and reject escaping local replacements before execution. Unresolvable dependencies, unclassifiable output and interruptions SHALL fail the check explicitly; benign fetch progress is not a diagnostic.

#### Scenario: Successful offline check
- **WHEN** a valid mutation is compiled with all required dependencies vendored
- **THEN** compilation completes without network access, test execution or build artifacts in the gate input
- **AND** the check adds no gate result or detection evidence

#### Scenario: Missing dependency resolved from the proxy
- **WHEN** a valid mutation imports a module that is neither vendored nor cached and the module exists on the pinned proxy
- **THEN** compilation completes after resolving the dependency into the caller-resolved host module cache, and later assessments reuse it without re-downloading
- **AND** the check adds no gate result or detection evidence and the resolved module stays invisible to project detection

#### Scenario: Dependency unavailable from the proxy
- **WHEN** an imported module cannot be resolved from the pinned proxy
- **THEN** the check fails explicitly without leaking raw dependency output

#### Scenario: Dependencies outside the permitted inputs
- **WHEN** a local replacement escapes the project
- **THEN** the check fails before execution without reading the external replacement

#### Scenario: Unrelated test compilation error
- **WHEN** the compiler reports errors in both an added file and an existing test file of the selected nested target
- **THEN** the diagnostics identify both files relative to the project root and the unrelated issue makes the scenario INVALID

#### Scenario: Incomplete diagnostics
- **WHEN** compilation fails with unclassified output, the diagnostic stream overflows or the command is interrupted
- **THEN** validation reports the check failure or interruption and the scenario's gates do not run

#### Scenario: Compile one service
- **WHEN** a selected service imports a shared library and an unrelated sibling package has a compilation error
- **THEN** validation compiles the service, its test sources and required imports without compiling the unrelated sibling
- **AND** compiler paths relative to the service resolve from the service directory

### Requirement: Compile-clean Go scenarios

Go mutation validation SHALL require successful compilation of the selected
target subtree including added source and test files. A completed check reporting
compiler errors SHALL invalidate the mutation even when all errors are in
added files. Validation SHALL preserve diagnostic locations and membership,
run no project tests and supply no gate evidence.

#### Scenario: Only added sources fail to compile
- **WHEN** an injected file uses an unavailable API and the compiler reports a classified error only in that file
- **THEN** the scenario is INVALID with the issue attributed to the added file
- **AND** no scenario gate runs and the result does not count as evaluated

#### Scenario: Valid auxiliary test
- **WHEN** the defect and its supporting test compile without diagnostics and all rendered bytes verify
- **THEN** validation permits the configured gates to run without executing the test during validation

#### Scenario: Added package cannot be validated independently
- **WHEN** another module boundary hides the injected package from the selected target or existing Go sources share its package directory
- **THEN** validation rejects the mutation as INVALID and no scenario gates run

#### Scenario: Interrupted or indeterminate check
- **WHEN** validation cannot complete because of interruption, unresolved input or unclassifiable output
- **THEN** the execution failure or interruption remains distinguishable from a completed invalid mutation and contributes no gate evidence

#### Scenario: Owner ignores the injected package
- **WHEN** the owning manifest ignores the injected package by its module-relative path including the service prefix
- **THEN** validation returns INVALID without running scenario gates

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

### Requirement: Configured Go directory ownership

For a declared Go directory the Go module SHALL resolve the closest eligible manifest at or above that directory within the captured project, without invoking tools. It SHALL preserve discovery exclusions and use that owner's module identity, version constraints, dependencies, vendor directory and local replacement base. Undeclared discovery SHALL continue to expose only eligible module roots.

#### Scenario: Service with code only in descendants
- **WHEN** `service1` contains only child packages and the nearest manifest is `go.mod`
- **THEN** the configured service uses the root module for toolchain, dependencies and applicability without adding service candidates to automatic discovery

#### Scenario: Nested tool overrides the root
- **WHEN** the root and `tools/tool2` have different modules and either `tools/tool2` or `tools/tool2/cmd` is declared
- **THEN** both choices use only the nested module's facts and resolve local replacements and vendor mode there

#### Scenario: No eligible owner
- **WHEN** the path has no ancestor module, traverses a hidden or vendored directory, or a nearer eligible manifest is malformed
- **THEN** binding fails before native work without falling back to another module

### Requirement: Verifiable Go module boundaries

Binding SHALL require the source selection to cover every possible nearer manifest path between a declared directory and its owner. A gap SHALL cause a selection error before native work without expanding capture, consulting the original tree or following links.

#### Scenario: Direct service inclusion
- **WHEN** selection includes `go.mod` and the whole `service1` directory without excluding its manifest path and the service has no manifest
- **THEN** the root module can own the service

#### Scenario: Excluded nested manifest
- **WHEN** selection excludes `tools/tool2/go.mod` while retaining the root manifest and selected `tools/tool2/cmd`
- **THEN** the service cannot bind to the root and the error identifies a source selection problem

#### Scenario: Uncovered intermediate directory
- **WHEN** only `go.mod` and `services/api` are included and the snapshot has no API manifest
- **THEN** binding fails because the selection could conceal `services/go.mod`

### Requirement: Resolve unlisted directories safely

Language modules SHALL supply owning project context and a relative manifest location when applicable without running tools. Exact discovered roots SHALL remain usable without subdirectory support. Directory resolution SHALL distinguish no claim from an unsafe or indeterminate boundary. Go SHALL apply the same nearest eligible module and coverage rules to custom and configured paths.

#### Scenario: Nested tool
- **WHEN** an unlisted tools/tool2/cmd lies beneath tools/tool2/go.mod and a repository go.mod
- **THEN** its owner is tools/tool2 and the preview identifies tools/tool2/go.mod

#### Scenario: Unproven ownership
- **WHEN** an intermediate Go manifest is unusable or its absence cannot be verified under the source selection
- **THEN** resolution fails even if another language claims the directory

#### Scenario: Exact-only language
- **WHEN** a module supports discovery only
- **THEN** its discovered root can claim an unlisted exact directory but does not claim descendants
