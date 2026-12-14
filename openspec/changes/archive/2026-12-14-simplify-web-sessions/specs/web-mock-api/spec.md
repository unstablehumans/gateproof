## MODIFIED Requirements

### Requirement: Session lifetime and ownership

The mock SHALL enforce the v1 mutation and session rules, independent setup and result lifetimes and
non-cacheable responses. It SHALL isolate bindings, assessments, event
history and reports by session and release them when access ends.

#### Scenario: Refresh and resume
- **WHEN** explicit bootstrap creates a session with 201 and the browser reloads before expiry
- **THEN** session lookup returns 200 without renewal and repeat bootstrap renews only setup
- **AND** status by owned ID reflects progress even while the page was disconnected

#### Scenario: Mutation refused
- **WHEN** a mutation including bootstrap lacks the exact trusted Origin or required request header
- **THEN** it returns 403 POLICY_DENIED with no side effect

#### Scenario: Unknown or foreign ID
- **WHEN** a live session uses an unknown or foreign ID for launch, status, cancellation, events or report
- **THEN** it receives the same 404 NOT_FOUND before any resource state or stream data is disclosed

#### Scenario: End, expiry or session loss
- **WHEN** a session ends with 204, has no remaining setup, work or results or is lost on restart
- **THEN** its streams close and its scheduled work and retained data are discarded
- **AND** protected calls including new subscriptions and downloads return 401 SESSION_UNAVAILABLE until explicit bootstrap
- **AND** a new session cannot recover the old resources

#### Scenario: Exercise both exports
- **WHEN** a reviewer selects a synthetic full or partial schema 2 case
- **THEN** fresh authorized reads support both JSON and HTML export with the same identity and data
- **AND** existing schema 1 cases remain available for legacy JSON checks

#### Scenario: Advance the synthetic clock
- **WHEN** setup lapses during a run and two retained outcomes later expire at separate instants
- **THEN** the run survives setup expiry and each outcome disappears at its own cutoff
- **AND** an expired ID returns 404 while another result keeps the owner live and protected reads return 401 after final owner cleanup

### Requirement: Consistent progress and termination

Each run SHALL advance independently of polling and subscriptions. Status
SHALL expose authoritative state, baseline, progress, masked log tail,
sequence, expiry only at termination and report availability. Each run SHALL have one stable
terminal outcome.

#### Scenario: Successful progression
- **WHEN** a successful run advances from QUEUED through PREPARING, BASELINE, RUNNING and FINALIZING to COMPLETED
- **THEN** progress agrees with the reviewed scenarios, current work and emitted events at each step
- **AND** completed counts never decrease or exceed the total

#### Scenario: Failed baseline
- **WHEN** a baseline gate fails
- **THEN** BASELINE_FAILED retains the separate baseline results with zero completed scenarios
- **AND** no mutation scenario starts or appears in the report

#### Scenario: Interrupted work
- **WHEN** a run reaches FAILED or TIMEOUT
- **THEN** its status retains progress through interruption and declares final report availability
- **AND** no later scheduled success or scenario event changes the outcome

#### Scenario: Cancellation races completion
- **WHEN** cancellation is requested repeatedly during active work
- **THEN** each active response returns 202 with the actual state until cancellation is confirmed or completion wins
- **AND** confirmation yields CANCELLED and cancellation after any terminal outcome returns 200 with the unchanged snapshot
