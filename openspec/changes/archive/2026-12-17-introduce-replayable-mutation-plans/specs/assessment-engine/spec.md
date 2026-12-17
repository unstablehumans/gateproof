# Spec Delta

## ADDED Requirements

### Requirement: Preparation preserves captured inputs

The engine SHALL prepare dependencies once under the existing cache policy. It SHALL discard internal tool writes confined to disposable copies, preserve the captured files and the preparation inputs used for applicability, and release the preparation workspace before baseline gates. Each baseline gate SHALL receive a fresh copy of the captured files.

#### Scenario: Temporary manifest or checksum repair
- **WHEN** a successful dependency command changes a manifest or creates a checksum file only in its disposable copy
- **THEN** preparation continues and baseline gates see the original files, including any original omissions
- **AND** if a baseline gate fails on those inputs the assessment ends in BASELINE_FAILED without generating a plan

#### Scenario: Protected preparation input changes
- **WHEN** preparation changes the capture or the project files supplied to applicability outside the disposable command copy
- **THEN** the assessment ends in FAILED with a preparation error before any gate or mutation

#### Scenario: Only the cache changes
- **WHEN** preparation populates authorized caches without changing project inputs
- **THEN** all gates can reuse prepared dependencies under the existing offline policy and no gate inherits workspace writes from another operation

### Requirement: Validate one plan before gate acquisition

Only after a successful baseline SHALL the engine generate one plan for each applicable scenario it starts. It SHALL apply the plan in a private workspace, check defect presence and language validity once, verify unchanged inputs and release that workspace before requesting any gate workspace for the scenario. Internal validation SHALL provide no gate evidence. Writes confined to a disposable validation command copy SHALL be discarded without changing the validation outcome.

#### Scenario: Planning is conditional
- **WHEN** the baseline fails or a selected scenario has no positive applicability decision
- **THEN** no plan is generated for the affected scenarios

#### Scenario: Valid scenario with multiple gates
- **WHEN** an applicable scenario passes validation and has three gates
- **THEN** one generation and one full validation serve all three gates and validation cleanup completes before the first gate allocation

#### Scenario: Validation writes remain private
- **WHEN** a successful validation command writes temporary files only in its disposable copy and the module confirms validity
- **THEN** the engine proceeds with replay from the original capture and plan and no gate inherits those writes

#### Scenario: Invalid defect
- **WHEN** validation returns a missing defect or invalid language result on the expected tree
- **THEN** the scenario is INVALID and no scenario gate runs

#### Scenario: Operational failure
- **WHEN** generation, initial application or validation fails operationally or the protected validation workspace differs from the capture plus plan
- **THEN** the affected scenario records ERROR without running its gates or contributing evidence

### Requirement: Independent verified gate inputs

Each scenario gate SHALL receive a fresh copy of the capture with the validated plan replayed and verified before launch. The engine SHALL collect results before release and discard all gate writes. A replay failure SHALL leave that gate incomplete with ERROR and no evidence. Remaining gates SHALL proceed independently while the assessment is active and cleanup succeeds.

#### Scenario: Silent automatic fix
- **WHEN** a successful gate silently repairs or deletes the defect and writes other files
- **THEN** its edits alone establish neither detection nor blocking and the next gate sees the exact validated defect without those writes

#### Scenario: One replay fails
- **WHEN** the first gate's replay differs from the validated input
- **THEN** its command is skipped, its failure cannot establish MISSED, and the next gate receives an independent replay
- **AND** matching new evidence from that gate can still yield BLOCKED or DETECTED with incomplete coverage

#### Scenario: Built-in controls
- **WHEN** all 24 built-ins run against their applicable deterministic controls sequentially and with bounded parallelism
- **THEN** baseline subtraction, matching evidence, gate and scenario verdicts, completeness and selected result order agree with the controls

### Requirement: Interrupted replay and release

Interruption SHALL stop further scheduling and preserve partial results and the cancellation or timeout cause. The engine SHALL stop supervised processes and attempt bounded cleanup of all acquired workspaces before terminal status. Cleanup failure SHALL halt new work and surface separately from gate outcomes.

#### Scenario: Interrupted partial application
- **WHEN** cancellation or deadline expiry occurs during validation or a multi-file replay
- **THEN** no pending gate launches, partial copies receive cleanup and the assessment retains CANCELLED or TIMEOUT even if cleanup also fails

#### Scenario: Release fails before gate acquisition
- **WHEN** the validation workspace cannot be released without an assessment interruption
- **THEN** no gate for that scenario is acquired, new scheduling stops, active work drains and the assessment ends in FAILED with the cleanup error
