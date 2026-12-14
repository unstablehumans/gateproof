# Spec Delta

## ADDED Requirements

### Requirement: Gate command environment

Gate commands SHALL receive no environment values from their request.
Only the trusted host composition SHALL supply a fixed set of cache and
offline-policy environment values, and every gate command SHALL receive
exactly those values in addition to its private home and temporary
storage. The values SHALL never derive from project input or the parent
environment and SHALL be absent from operational logs and diagnostics.

#### Scenario: Gate request carries environment values
- **WHEN** a gate request supplies environment values
- **THEN** execution fails before starting a process

#### Scenario: Composition-supplied gate environment
- **WHEN** the trusted host composition supplies gate environment values and a gate runs
- **THEN** the command receives exactly those values in addition to its private home and temporary storage, and nothing from the parent environment
- **AND** the values are absent from operational logs and error messages

#### Scenario: Reserved key in the gate environment
- **WHEN** the supplied gate environment names a reserved key such as the home directory, the search path or the temporary directory
- **THEN** execution fails before starting a process

#### Scenario: Project declares gate environment values
- **WHEN** the captured project configuration declares environment values for a gate
- **THEN** the configuration is rejected before any command runs

### Requirement: Gates do not fetch dependencies

Gate commands SHALL run with dependency resolution settings that forbid
network fetches. A gate that cannot complete because a required
dependency is unavailable SHALL produce an explicit incomplete result
that contributes no evidence and no blocking outcome.

#### Scenario: Dependency missing during a gate
- **WHEN** a gate command needs a dependency that is not available locally
- **THEN** the gate run is incomplete with a distinguishable execution failure, no download occurs and the gate contributes no finding or blocking result

#### Scenario: Baseline and scenario gates share the policy
- **WHEN** the same gate runs on the baseline and on a mutated workspace
- **THEN** both runs receive the same dependency resolution settings
