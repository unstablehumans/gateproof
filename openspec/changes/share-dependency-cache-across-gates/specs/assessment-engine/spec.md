# Spec Delta

## ADDED Requirements

### Requirement: Dependencies are prepared once before gates

After toolchain preparation and before the baseline, the engine SHALL
request dependency preparation for the selected target exactly once per
assessment, on the unmodified baseline workspace. Baseline and scenario
gates SHALL run only after preparation has succeeded. Preparation SHALL
NOT depend on the scenario concurrency limit.

#### Scenario: Preparation precedes the baseline and runs once
- **WHEN** an assessment runs a baseline and five scenarios with a concurrency limit of three
- **THEN** dependency preparation has completed before the first baseline gate and was requested exactly once for the whole assessment

#### Scenario: Concurrent scenarios do not prepare dependencies
- **WHEN** several scenarios execute at once
- **THEN** no scenario requests dependency preparation and every scenario's gates run against the dependencies prepared before the baseline

### Requirement: Dependency preparation failure ends the assessment

A failed dependency preparation SHALL end the assessment in FAILED
before any gate runs. It SHALL NOT be reported as a baseline failure, a
mutation validation result, a verdict or evidence. Cancellation or
deadline expiry during preparation SHALL end the assessment in
CANCELLED or TIMEOUT with acquired resources released.

#### Scenario: Dependencies cannot be resolved
- **WHEN** dependency preparation fails, for example because a required dependency is unavailable
- **THEN** the assessment ends in FAILED with an explicit error and no baseline result, mutation, scenario run or verdict exists

#### Scenario: Preparation is interrupted
- **WHEN** the assessment is cancelled or its deadline expires during dependency preparation
- **THEN** the terminal state is CANCELLED or TIMEOUT respectively and acquired resources are released

### Requirement: Gates run against prepared dependencies

Baseline and scenario gates SHALL run under the same dependency policy
against the prepared dependencies. A gate that cannot complete because
it needs a dependency that preparation did not provide SHALL be an
incomplete gate run under the existing gate failure rules: it SHALL
contribute no evidence or blocking result and SHALL NOT stop the
remaining gates.

#### Scenario: Gate needs an unprepared dependency
- **WHEN** a scenario gate cannot complete because it needs a dependency that preparation did not provide
- **THEN** the gate run is incomplete with an explicit failure, contributes no evidence and the remaining gates still run

#### Scenario: Baseline gate needs an unprepared dependency
- **WHEN** a baseline gate cannot complete because it needs a dependency that preparation did not provide
- **THEN** the remaining baseline gates still run and the assessment ends in BASELINE_FAILED without any mutation

## MODIFIED Requirements

### Requirement: Validate prepared inputs before baseline

Preparation SHALL use one captured revision for project configuration, discovery and assessment input. It SHALL retain the revision identity and effective settings. It SHALL reject unresolved adapters, an empty effective gate or scenario set and failed required toolchain or dependency preparation before baseline.

#### Scenario: Source changes after capture
- **WHEN** the original working tree changes after the snapshot is taken
- **THEN** default configuration, detected targets and assessment files still correspond to the retained snapshot ID

#### Scenario: Inputs cannot run
- **WHEN** an adapter is unavailable, no gate or scenario is selected, or toolchain or dependency preparation fails
- **THEN** no baseline, mutation or gate runs and no successful assessment is reported

#### Scenario: Cancelled preparation
- **WHEN** the assessment is cancelled or its deadline expires during source acquisition or target preparation
- **THEN** the terminal state is CANCELLED or TIMEOUT respectively and all acquired resources are released
