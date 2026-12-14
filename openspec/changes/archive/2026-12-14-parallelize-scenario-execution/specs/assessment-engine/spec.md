# Spec Delta

## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Per-scenario isolation

Each scenario SHALL start from a clean baseline state of the workspace, and files introduced by one scenario's mutation SHALL NOT be present when another scenario runs.

#### Scenario: No leakage between scenarios

- **WHEN** scenarios run concurrently or one runs after another on the same source
- **THEN** each scenario's workspace contains no files introduced by any other scenario's mutation

### Requirement: Progress events

The engine SHALL emit progress events for state changes, scenario starts and completions, and gate completions, consumable by interfaces without coupling them to engine internals. Events SHALL be emitted one at a time, and a subscriber SHALL never be invoked concurrently with itself.

#### Scenario: Scenario completion emits event

- **WHEN** a scenario run completes
- **THEN** subscribers receive a progress event identifying the scenario and its outcome

#### Scenario: Serialized emission under concurrency

- **WHEN** several scenarios run concurrently and each emits events
- **THEN** every subscriber receives the events one at a time in a single total order, each event identifying its scenario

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
