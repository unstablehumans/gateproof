# Spec Delta

## MODIFIED Requirements

### Requirement: Bind one target to the captured project

Preparation SHALL resolve every declaration in the captured project by language and path. An exact discovery match wins. Otherwise only the registered language may resolve a contained directory. Preserve the configured ID, target path and owning project facts. Without declarations all detected candidates SHALL be eligible. An explicit ID SHALL select one eligible target. Implicit selection SHALL require exactly one eligible target.

#### Scenario: Explicit target in a monorepo
- **WHEN** two modules are declared and the caller requests the ID assigned to the nested module
- **THEN** only that module is selected and its detected metadata accompanies the configured ID

#### Scenario: Unique candidate
- **WHEN** one candidate is eligible and the caller omits the ID
- **THEN** that candidate is selected

#### Scenario: Unresolved selection
- **WHEN** a declaration has no matching candidate, a requested ID is unknown, or implicit selection has zero or multiple candidates
- **THEN** preparation fails with a specific selection error before any gate or mutation

#### Scenario: Two services in one module
- **WHEN** local or Git CLI selects the declared ID for `service1` alongside `service2` under the same module
- **THEN** only `service1` receives the mutation and the report identifies its ID and path with the shared module facts

#### Scenario: Invalid unselected declaration
- **WHEN** a different declaration names a missing directory, a file, an unsafe path or a subdirectory in a language supporting only exact matches
- **THEN** preparation fails before native work even if the requested target is valid

### Requirement: Resolve effective gates

The engine SHALL prepare the repository gates followed by the chosen target's gates, preserving declaration order within each group. Working directories SHALL resolve relative to the owning repository or target within the captured project. The effective set SHALL contain only explicitly configured gates.

#### Scenario: Gates have different owners
- **WHEN** a repository gate and a selected nested target's gate both use their default scope
- **THEN** their working directories are the repository root and the selected target directory respectively
- **AND** gates belonging to other targets are absent

#### Scenario: Invalid location
- **WHEN** an effective scope is absent from the project, refers to a file or resolves outside its permitted root
- **THEN** preparation fails before any command runs

#### Scenario: Shared module with explicit gate scopes
- **WHEN** the selected directory is `service1` under the root module and both repository and target gates specify `scope: cmd`
- **THEN** baseline and scenario runs use `cmd` and `service1/cmd` respectively with the original arguments
