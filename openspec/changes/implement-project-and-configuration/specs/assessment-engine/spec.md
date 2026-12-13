# Spec Delta

## ADDED Requirements

### Requirement: Bind one target to the captured project

Preparation SHALL match configured targets to detected candidates by language and relative path, retaining configured IDs and detected metadata. Without declarations all detected candidates SHALL be eligible. An explicit ID SHALL select one eligible target. Implicit selection SHALL require exactly one eligible target.

#### Scenario: Explicit target in a monorepo
- **WHEN** two modules are declared and the caller requests the ID assigned to the nested module
- **THEN** only that module is selected and its detected metadata accompanies the configured ID

#### Scenario: Unique candidate
- **WHEN** one candidate is eligible and the caller omits the ID
- **THEN** that candidate is selected

#### Scenario: Unresolved selection
- **WHEN** a declaration has no matching candidate, a requested ID is unknown, or implicit selection has zero or multiple candidates
- **THEN** preparation fails with a specific selection error before any gate or mutation

### Requirement: Resolve effective gates

The engine SHALL prepare the repository gates followed by the chosen target's gates, preserving declaration order within each group. Working directories SHALL resolve relative to the owning repository or target within the captured project. The effective set SHALL contain only explicitly configured gates.

#### Scenario: Gates have different owners
- **WHEN** a repository gate and a selected nested target's gate both use their default scope
- **THEN** their working directories are the repository root and the selected module respectively
- **AND** gates belonging to other targets are absent

#### Scenario: Invalid location
- **WHEN** an effective scope is absent from the project, refers to a file or resolves outside its permitted root
- **THEN** preparation fails before any command runs

### Requirement: Validate prepared inputs before baseline

Preparation SHALL use one captured revision for project configuration, discovery and assessment input. It SHALL retain the revision identity and effective settings. It SHALL reject unresolved adapters, an empty effective gate or scenario set and failed required toolchain preparation before baseline.

#### Scenario: Source changes after capture
- **WHEN** the original working tree changes after the snapshot is taken
- **THEN** default configuration, detected targets and assessment files still correspond to the retained snapshot ID

#### Scenario: Inputs cannot run
- **WHEN** an adapter is unavailable, no gate or scenario is selected, or toolchain preparation fails
- **THEN** no baseline, mutation or gate runs and no successful assessment is reported

#### Scenario: Cancelled preparation
- **WHEN** the assessment is cancelled or its deadline expires during source acquisition or target preparation
- **THEN** the terminal state is CANCELLED or TIMEOUT respectively and all acquired resources are released
