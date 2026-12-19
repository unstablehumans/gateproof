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

### Requirement: Bounded parallel scenario execution

The engine SHALL execute selected applicable scenarios with a
caller-supplied concurrency limit, starting scenarios in selection order
and running at most that many at once. The default SHALL be sequential
execution, and a limit below one SHALL behave as the default. The limit
SHALL be a trusted host input and SHALL NOT be derivable from the captured
project configuration. Recorded runs SHALL follow selection order
regardless of completion order.

#### Scenario: Default remains sequential
- **WHEN** the caller supplies no concurrency limit
- **THEN** scenarios execute one at a time and the recorded runs, events and report match the prior sequential behavior

#### Scenario: Parallel execution preserves isolation
- **WHEN** the limit is three and five applicable scenarios are selected
- **THEN** at most three scenarios run at once, each in its own clean workspace, and all five runs are recorded in selection order

#### Scenario: Results are independent of completion order
- **WHEN** scenarios complete in an order different from selection order
- **THEN** verdicts, metrics, the run list and report rows are identical to a sequential execution of the same population

#### Scenario: Host-only limit
- **WHEN** the host supplies a concurrency limit for a scan
- **THEN** that limit governs scenario concurrency and the captured project's configuration cannot change it

### Requirement: Per-scenario isolation

Each scenario SHALL start from a clean baseline state of the workspace, and files introduced by one scenario's mutation SHALL NOT be present when another scenario runs.

#### Scenario: No leakage between scenarios
- **WHEN** scenarios run concurrently or one runs after another on the same source
- **THEN** each scenario's workspace contains no files introduced by any other scenario's mutation

### Requirement: Independent gate runs within a scenario

During a scenario, all configured gates SHALL run independently; an unsuccessful gate result or a finding SHALL NOT stop the remaining gates from running, and file changes made by one gate SHALL NOT influence the remaining gates' runs.

#### Scenario: All gates run despite first finding
- **WHEN** the first gate in a scenario reports the defect
- **THEN** the remaining configured gates still run and their results are collected

#### Scenario: No file leakage between gates
- **WHEN** one gate modifies files in its workspace during a baseline or scenario run
- **THEN** the remaining gates run on workspaces unaffected by those modifications, while still seeing the run's own state (the unmodified baseline or the applied mutation)

### Requirement: Progress events

The engine SHALL emit progress events for state changes, scenario starts and completions, and gate completions, consumable by interfaces without coupling them to engine internals. Events SHALL be emitted one at a time, and a subscriber SHALL never be invoked concurrently with itself.

#### Scenario: Scenario completion emits event
- **WHEN** a scenario run completes
- **THEN** subscribers receive a progress event identifying the scenario and its outcome

#### Scenario: Serialized emission under concurrency
- **WHEN** several scenarios run concurrently and each emits events
- **THEN** every subscriber receives the events one at a time in a single total order, each event identifying its scenario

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

For baseline and each validated scenario the engine SHALL bind only configured gates in repository, common target, then matched declaration order, preserving order within groups and original commands and arguments. Repository scopes SHALL resolve from the repository and both target groups from the selected directory within capture. An empty set SHALL fail before native work.

#### Scenario: Exact service selection
- **WHEN** each group has two gates and the service is selected by path
- **THEN** all six run in group and declaration order in baseline and each validated scenario

#### Scenario: No shared checks
- **WHEN** an allowed unlisted path has only a named ancestor with checks
- **THEN** preparation rejects the empty effective set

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

### Requirement: Local gate failures remain independent
While the assessment is active and resource cleanup succeeds, an individual gate timeout or infrastructure error SHALL leave that gate incomplete and allow the remaining gates to run. The engine SHALL keep baseline failures separate from scenario evaluation and expose incomplete gate coverage even when another gate confirms evidence.

#### Scenario: Baseline gate times out
- **WHEN** a gate reaches its own timeout during baseline while the assessment still has time
- **THEN** the remaining baseline gates run and the assessment ends in BASELINE_FAILED without any mutation

#### Scenario: Partial detection
- **WHEN** one scenario gate exceeds its output limit and a later gate reports matching evidence
- **THEN** the later result contributes to the verdict and the earlier failure remains visible in the gate results

### Requirement: Assessment interruption stops scheduling
The effective assessment deadline SHALL include acquisition, preparation and all native work. On assessment cancellation or expiry the engine SHALL stop scheduling new work, interrupt active commands, preserve completed and interrupted results and distinguish cancellation from timeout. It SHALL NOT fabricate results or completion events for unstarted gates.

#### Scenario: Cancellation during baseline
- **WHEN** the caller cancels during the second of three baseline gates
- **THEN** the assessment ends in CANCELLED with the first result and the interrupted second run
- **AND** the third gate emits no completion event and no mutation runs

#### Scenario: Assessment deadline during a scenario
- **WHEN** the assessment deadline expires before the active gate's own timeout
- **THEN** the active scenario and assessment end in TIMEOUT, previous results remain available and no further gates or scenarios start

#### Scenario: Interruption with several scenarios in flight
- **WHEN** the assessment is cancelled or expires while three scenarios are in flight and two more are not started
- **THEN** each in-flight scenario records its own CANCELLED or TIMEOUT verdict with its partial results
- **AND** no run, verdict or completion event exists for the unstarted scenarios and no new scenario is scheduled

### Requirement: Cleanup before terminal status
The engine SHALL attempt cleanup of all acquired resources before emitting a terminal status. Failure to stop supervised processes or release owned storage SHALL halt new work, retain partial results and surface a cleanup error. Cancellation or assessment timeout SHALL preserve its primary cause. Otherwise a cleanup failure SHALL end the assessment in FAILED.

#### Scenario: Cleanup fails after a successful run
- **WHEN** the final workspace cannot be removed after successful gates
- **THEN** the final state is FAILED with a cleanup diagnostic and no COMPLETED event is emitted

#### Scenario: Cleanup fails during cancellation
- **WHEN** a gate is cancelled and releasing its working copy fails
- **THEN** remaining resources still receive cleanup attempts and the terminal result records both CANCELLED and the cleanup error

### Requirement: Single configuration and host decision

For a configured scan, the engine SHALL use one validated configuration
and one bounded capture across selection, presentation, authorization and
execution. An explicit file SHALL be validated before acquisition. The
default SHALL come from the captured tree. After binding the effective gates
the engine SHALL allow the host to reject the set before any native work.
Timeout accounting SHALL include acquisition.

#### Scenario: Changed file or ref
- **WHEN** the explicit file changes after validation or a branch moves after capture
- **THEN** authorized arguments, effective limits, target, executed gates and reported revision still correspond to the original inputs

#### Scenario: Explicit configuration fails
- **WHEN** an explicit file fails validation
- **THEN** no remote fetch, toolchain operation or gate occurs

#### Scenario: Approval fails
- **WHEN** the host denies one bound command
- **THEN** no probe, baseline or mutation starts and acquired resources are released

### Requirement: Retain the selected population

The engine SHALL retain the complete ordered selection separately from
started scenarios. After target and toolchain preparation it SHALL determine
applicability on clean input before baseline, preserve per-ID reasons and
reuse those decisions. An unresolved check SHALL remain distinguishable
from a negative decision. Interruption SHALL retain known facts without
manufacturing runs, verdicts or completion events.

#### Scenario: Failed baseline
- **WHEN** three scenarios are selected, two apply and baseline fails
- **THEN** selection and applicability remain available with baseline outcomes and zero scenario runs

#### Scenario: Interrupted preparation
- **WHEN** cancellation interrupts applicability checks
- **THEN** the terminal state is CANCELLED, pending checks remain unknown and no baseline or scenario runs

#### Scenario: Inapplicable entry
- **WHEN** baseline succeeds and a selected scenario has a negative applicability decision
- **THEN** its result is NOT_APPLICABLE with the retained reason and no mutation or gate runs for it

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
unsuccessful gate run under the gate's declared criteria: it SHALL NOT
count as detection of the injected defect and SHALL NOT stop the
remaining gates.

#### Scenario: Gate needs an unprepared dependency
- **WHEN** a scenario gate cannot complete because it needs a dependency that preparation did not provide
- **THEN** the gate run is unsuccessful, contributes no detection evidence and the remaining gates still run

#### Scenario: Baseline gate needs an unprepared dependency
- **WHEN** a baseline gate cannot complete because it needs a dependency that preparation did not provide
- **THEN** the remaining baseline gates still run and the assessment ends in BASELINE_FAILED without any mutation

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

### Requirement: Single capture lifetime
The engine SHALL bind configuration, discovery, preparation, baseline, validation and replay to one capture. It SHALL close acquisition resources promptly and drain readers, processes and workspaces before releasing its snapshot ownership under bounded cleanup independent of request cancellation.

#### Scenario: Explicit settings
- **WHEN** an explicit configuration is invalid
- **THEN** assessment fails before source acquisition

#### Scenario: Source released after acquisition
- **WHEN** a session closes successfully after capture
- **THEN** all remaining stages use only the retained input and settings even if the original changes

#### Scenario: Early failure
- **WHEN** configuration validation, target binding or preparation fails after acquiring storage
- **THEN** every acquired resource receives cleanup before terminal status and no baseline starts

#### Scenario: Final snapshot cleanup fails
- **WHEN** snapshot release fails
- **THEN** the terminal outcome records cleanup failure and is FAILED unless CANCELLED or TIMEOUT takes precedence, with no change to gate evidence

### Requirement: Scoped project preparation

The engine SHALL bind one effective document and source selection to the captured revision before preparation. Discovery SHALL use only the selected snapshot. All declared targets must still match. The selected target and every effective gate directory SHALL exist before native work. Missing inputs SHALL NOT trigger wider capture or count as evidence.

#### Scenario: Shared library
- **WHEN** selection includes a service, a sibling library and root tool settings
- **THEN** preparation, baseline, validation and replay share that layout, repository gates resolve from root and target gates from the selected service
- **AND** only the selected target receives the planned defect

#### Scenario: Incomplete selection
- **WHEN** selection removes a declared module's discovery manifest, leaves no detectable target or removes an effective gate directory
- **THEN** preparation fails before toolchain, dependency or gate commands even if another module remains available in the declared-module case

#### Scenario: Undeclared dependency
- **WHEN** a dependency outside the selected tree causes preparation or baseline to fail
- **THEN** the respective outcome remains FAILED or BASELINE_FAILED without retrying against the original tree

#### Scenario: Same commit with different selections
- **WHEN** two assessments apply different explicit scopes to the same commit
- **THEN** each uses its own selected snapshot and configuration throughout and neither can replay the other's plan

### Requirement: Capacity-aware scenario scheduling
The engine SHALL admit scenarios in selection order within trusted worker, slot and disk limits, retaining sequential defaults and ordered results. No operation SHALL wait for another lease while holding one. Cancellation, timeout, resource exhaustion or cleanup failure SHALL stop admission, wake waiters and drain owned work before terminal reporting under bounded independent cleanup.

#### Scenario: Effective concurrency
- **WHEN** two workers have capacity for two independent scenarios
- **THEN** they can overlap while each scenario runs its gates serially after releasing validation
- **AND** reducing space to one slot preserves progress, order and deterministic verdicts

#### Scenario: Cancellation races with release
- **WHEN** cancellation or deadline expiry occurs during a wait for capacity
- **THEN** no cancelled waiter launches work, reservations are reconciled and interruption remains visible alongside cleanup errors

#### Scenario: Exhaustion after baseline
- **WHEN** available space becomes insufficient during replay
- **THEN** assessment execution fails with partial results and the affected work contributes no false detection, blocking or miss

### Requirement: Protected inputs across command handoff
The engine SHALL verify protected inputs against the capture and any fixed additions before surrender to each internal command and after restoration. It SHALL retain preparation, applicability and validation integrity checks outside those commands. Restoration SHALL NOT repeat dependency preparation, plan generation or language validation.

#### Scenario: Drift before download
- **WHEN** module code changes a protected file before requesting a download
- **THEN** preparation fails before that command or baseline even if rebuilding could hide the change

#### Scenario: Drift after validation command
- **WHEN** module code modifies a restored file before returning a valid result
- **THEN** verification reports an execution error and no gate consumes that mutation

### Requirement: Select one captured directory by path

After validating every declaration the engine SHALL accept a portable repository-relative directory including `.` as an alternative to ID. A unique exact eligible path SHALL retain its complete identity and checks regardless of permission. Multiple eligible matches SHALL fail. Other paths SHALL require permission and exactly one unambiguous language owner. Selection SHALL NOT expand capture, discovery or implicit choices.

#### Scenario: Restricted match
- **WHEN** additional paths are denied and a path equals a declared service or, in discovery mode, a listed module
- **THEN** the result is identical to selecting its ID and any unlisted descendant fails

#### Scenario: No implicit precedence
- **WHEN** two eligible languages share the path or two languages claim an unlisted path
- **THEN** path selection fails independently of registration order and distinct eligible IDs remain selectable

#### Scenario: Unsafe or unavailable
- **WHEN** a path is absolute, traverses parents, uses a link, differs in case, is missing, filtered, a file or ownerless, or a different declaration is invalid
- **THEN** preparation fails before native work without consulting the original tree

### Requirement: Stable custom identity

An allowed unlisted directory SHALL receive a deterministic ID based on language and canonical relative path, independent of revision and enumeration. It SHALL retain the owner's facts and selected path for replay and reporting and acquire no declaration gates. Any collision with a declared or discovered ID SHALL fail before execution.

#### Scenario: Reuse across runs
- **WHEN** two separate assessments select different unlisted packages below a named service
- **THEN** each runs the same common definition in its own directory with a distinct ID and no service checks
- **AND** selecting the first again preserves its ID without adding it to the list

#### Scenario: Conflicting declaration
- **WHEN** an unrelated declaration uses the generated ID
- **THEN** selection fails without running its commands

#### Scenario: Discovered module outside declarations
- **WHEN** only service1 is declared, custom selection is enabled and tools/tool2 is discovered as go:tools/tool2
- **THEN** selecting tools/tool2 by path succeeds as custom:go:tools/tool2 with its own module facts and only shared groups
- **AND** the discovered ID stays outside ID selection and does not collide with the custom ID

### Requirement: Confirm execution activity
The engine SHALL publish serialized progress for the first successful mutation application per scenario and each confirmed gate command start. Each gate event SHALL identify the gate and its scenario or baseline scope. Existing completion events and evaluation semantics SHALL be preserved.

#### Scenario: Mutation replay
- **WHEN** a mutation is applied for validation and replayed for two gates
- **THEN** one application event precedes the two distinct gate starts and each start precedes its completion

#### Scenario: Failed preparation or launch
- **WHEN** mutation application fails or a gate command cannot start
- **THEN** no success signal is published for the failed operation
- **AND** a recorded gate failure remains visible without a fictitious start

#### Scenario: Slow baseline
- **WHEN** a baseline command starts and remains running
- **THEN** subscribers receive its start before it exits without a scenario ID
