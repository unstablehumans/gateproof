# Spec Delta

## MODIFIED Requirements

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

## ADDED Requirements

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
