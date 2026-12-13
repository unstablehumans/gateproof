# language-modules Specification Delta

## MODIFIED Requirements

### Requirement: Installed Go toolchain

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

Go validation SHALL compile the selected module's packages including test sources without running project tests, adding a user gate or changing the gate input. Checks SHALL use contained project inputs, resolve missing dependencies from the pinned public proxy via the caller-resolved host caches, and reject escaping local replacements before execution. Unresolvable dependencies, unclassifiable output and interruptions SHALL fail the check explicitly; benign fetch progress is not a diagnostic.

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

## RENAMED Requirements

### Requirement: Installed Go toolchain
- FROM: `Installed Go toolchain`
- TO: `Resolved Go toolchain`
