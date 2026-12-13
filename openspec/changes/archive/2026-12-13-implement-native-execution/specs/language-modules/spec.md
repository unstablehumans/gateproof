# Spec Delta

## ADDED Requirements

### Requirement: Installed Go toolchain
Native Go preparation SHALL obtain the actual version from the approved local toolchain for the selected target under the native execution limits. It SHALL preserve the manifest declarations separately and SHALL NOT install or switch toolchains automatically.

#### Scenario: Local version verified
- **WHEN** a nested target declares one Go version and the approved local tool reports a newer compatible version
- **THEN** the verified version is available to applicability and assessment results alongside the original declarations

#### Scenario: Unusable probe
- **WHEN** the approved tool is missing, returns an unrecognized version, fails, times out or cannot meet the required Go version
- **THEN** preparation fails before baseline without downloading a toolchain or reporting a guessed version

### Requirement: Native Go mutation validation
Go validation SHALL compile the selected module's packages including test sources without running project tests, adding a user gate or changing the input seen by gates. Checks SHALL use contained project inputs and approved local dependencies. They SHALL return workspace-relative file diagnostics or an explicit check failure if reliable classification is impossible.

#### Scenario: Successful offline check
- **WHEN** a valid mutation and all required dependencies are available locally
- **THEN** compilation completes without network access, test execution or build artifacts in the gate input
- **AND** the check adds no gate result or detection evidence

#### Scenario: Unrelated test compilation error
- **WHEN** the compiler reports errors in both an added file and an existing test file of the selected nested target
- **THEN** the diagnostics identify both files relative to the project root and the unrelated issue makes the scenario INVALID

#### Scenario: Dependencies outside the permitted inputs
- **WHEN** a local replacement escapes the project or a dependency is unavailable locally
- **THEN** the check fails explicitly without reading the external replacement or fetching dependencies

#### Scenario: Incomplete diagnostics
- **WHEN** compilation fails with unclassified output, the diagnostic stream overflows or the command is interrupted
- **THEN** validation reports the check failure or interruption and the scenario's gates do not run
