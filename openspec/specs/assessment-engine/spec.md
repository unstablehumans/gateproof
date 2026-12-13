# assessment-engine Specification

## Purpose

The assessment lifecycle shared by CLI, TUI and Web: lifecycle states, validated transitions, baseline-first ordering, per-scenario isolation, independent gate runs and progress observability.

## Requirements

### Requirement: Lifecycle states and validated transitions

Assessments SHALL use the states QUEUED, PREPARING, BASELINE, RUNNING, FINALIZING and COMPLETED, with terminal alternatives BASELINE_FAILED, FAILED, CANCELLED and TIMEOUT. Only valid state transitions SHALL be permitted; transitions from terminal states SHALL be rejected, and baseline failure SHALL lead to BASELINE_FAILED.

#### Scenario: Happy path transitions
- **WHEN** an assessment runs to completion
- **THEN** it passes QUEUED, PREPARING, BASELINE, RUNNING, FINALIZING and ends in COMPLETED

#### Scenario: Terminal state is final
- **WHEN** a transition is attempted from a terminal state
- **THEN** the transition is rejected with an explicit error

#### Scenario: Baseline failure stops before mutations
- **WHEN** the baseline run is unsuccessful
- **THEN** the assessment ends in BASELINE_FAILED and no mutation is applied

#### Scenario: Cancellation and timeout end states
- **WHEN** an assessment is cancelled or exceeds its time limit
- **THEN** it ends in CANCELLED or TIMEOUT respectively

### Requirement: Baseline before mutations

All configured gates SHALL run on the unmodified baseline before any scenario mutation is applied, and baseline results SHALL be retained as the reference for evaluation.

#### Scenario: Gates run on baseline first
- **WHEN** the assessment reaches the mutation phase
- **THEN** every configured gate has already run on the baseline

### Requirement: Per-scenario isolation

Each scenario SHALL start from a clean baseline state of the workspace, and files introduced by one scenario's mutation SHALL NOT be present when another scenario runs.

#### Scenario: No leakage between scenarios
- **WHEN** a scenario runs after a previous scenario on the same source
- **THEN** the workspace contains no files introduced by the previous scenario's mutation

### Requirement: Independent gate runs within a scenario

During a scenario, all configured gates SHALL run independently; an unsuccessful gate result or a finding SHALL NOT stop the remaining gates from running, and file changes made by one gate SHALL NOT influence the remaining gates' runs.

#### Scenario: All gates run despite first finding
- **WHEN** the first gate in a scenario reports the defect
- **THEN** the remaining configured gates still run and their results are collected

#### Scenario: No file leakage between gates
- **WHEN** one gate modifies files in its workspace during a baseline or scenario run
- **THEN** the remaining gates run on workspaces unaffected by those modifications, while still seeing the run's own state (the unmodified baseline or the applied mutation)

### Requirement: Progress events

The engine SHALL emit progress events for state changes, scenario starts and completions, and gate completions, consumable by interfaces without coupling them to engine internals.

#### Scenario: Scenario completion emits event
- **WHEN** a scenario run completes
- **THEN** subscribers receive a progress event identifying the scenario and its outcome
