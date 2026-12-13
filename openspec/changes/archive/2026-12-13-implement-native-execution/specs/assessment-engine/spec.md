# Spec Delta

## ADDED Requirements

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

### Requirement: Cleanup before terminal status
The engine SHALL attempt cleanup of all acquired resources before emitting a terminal status. Failure to stop supervised processes or release owned storage SHALL halt new work, retain partial results and surface a cleanup error. Cancellation or assessment timeout SHALL preserve its primary cause. Otherwise a cleanup failure SHALL end the assessment in FAILED.

#### Scenario: Cleanup fails after a successful run
- **WHEN** the final workspace cannot be removed after successful gates
- **THEN** the final state is FAILED with a cleanup diagnostic and no COMPLETED event is emitted

#### Scenario: Cleanup fails during cancellation
- **WHEN** a gate is cancelled and releasing its working copy fails
- **THEN** remaining resources still receive cleanup attempts and the terminal result records both CANCELLED and the cleanup error
