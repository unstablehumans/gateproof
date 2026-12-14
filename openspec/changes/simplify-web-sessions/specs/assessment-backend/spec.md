## MODIFIED Requirements

### Requirement: Trusted API and bounded sessions

The service SHALL implement the Web API v1 operations, error and access
contracts on a trusted loopback origin. It SHALL bound requests, sessions
and concurrent work, keep credentials private and emit safe structured logs.

#### Scenario: Bootstrap and refresh
- **WHEN** an authorized browser bootstraps and refreshes
- **THEN** the host-only HttpOnly strict cookie grants a bounded setup window and access to capabilities, translated catalog and command-free template

#### Scenario: Invalid caller
- **WHEN** the host is wrong, a mutation lacks the trusted origin or required header, or a request is malformed or too large
- **THEN** the service rejects it before side effects without echoing private data

#### Scenario: Session loss
- **WHEN** a session is explicitly revoked or lost on restart
- **THEN** streams close, queued and running work is cancelled, temporary data is released and protected calls with the old cookie return 401

#### Scenario: Abandoned owner
- **WHEN** setup expires with no launch, active job or retained result
- **THEN** unused reviews and the owner are released without a browser request and protected reads return 401

### Requirement: Recoverable progress and report ownership

The backend SHALL provide session-bound status, cancellation, SSE and
shared report JSON. It SHALL preserve the engine outcome and exclude
raw output, secrets and command arguments from responses and logs.

#### Scenario: Recovery
- **WHEN** a browser subscribes after a snapshot or reconnects with Last-Event-ID
- **THEN** ordered events continue after the effective cursor with header precedence, or reset if outside retained history
- **AND** status provides baseline, progress, bounded masked logs, sequence and a result deadline only after termination

#### Scenario: Terminal transition
- **WHEN** completion or interruption is confirmed
- **THEN** terminal status distinguishes available full or partial schema 2 JSON from an unavailable report
- **AND** pending and unavailable reads have distinct conflicts and repeated authorized downloads return the same document

#### Scenario: Foreign ID
- **WHEN** another session attempts status, events, cancellation, replay or report access by ID
- **THEN** the response is indistinguishable from an unknown ID and the owner retains control

## ADDED Requirements

### Requirement: Independent execution and result retention

Setup expiry SHALL NOT interrupt an authorized launch or run. Execution
timeouts and cancellation SHALL remain effective. Each terminal snapshot
and any report SHALL expire independently after report_retention_seconds
(1–86400, default 86400) from termination. The service SHALL enforce
expiry on access and admission and reclaim expired data without traffic.

#### Scenario: Slow launch at the setup boundary
- **WHEN** a valid launch starts before setup expires and the cutoff passes during acquisition, queueing or active execution
- **THEN** the job remains observable and cancellable by its owner and can finish normally without a connected browser
- **AND** a spent execution budget still gives TIMEOUT including acquisition and queue time

#### Scenario: Reservation and cleanup
- **WHEN** a launch holds a valid review and the original cutoff passes before atomic admission
- **THEN** pruning and another setup cannot invalidate its reservation or create a second one
- **AND** concurrent identical requests share the decision with one 202 and subsequent 200 responses on acceptance

#### Scenario: Concurrent submissions
- **WHEN** identical submissions race with setup expiry or revocation during launch
- **THEN** at most one job starts and no new admission occurs after revocation
- **AND** rejection or failure releases temporary resources and leaves no unbounded owner

#### Scenario: Two results and ongoing work
- **WHEN** A terminates at 10:00 UTC and B at 10:30 UTC with default retention and another job is running at 10:00 UTC the next day
- **THEN** A is inaccessible even between cleanup ticks, B remains accessible for 30 minutes and the active run continues
- **AND** repeated downloads, status checks, replays, cancellation and new launches cannot extend A or B

#### Scenario: Every terminal path
- **WHEN** a run reaches COMPLETED, BASELINE_FAILED, FAILED, CANCELLED or TIMEOUT, including cancellation while queued
- **THEN** its deadline is assigned once even without a report and source data is released independently
- **AND** expired status, logs, events, report and replay data release capacity without evicting live results

#### Scenario: Limits
- **WHEN** retention of zero or 86401 seconds is supplied
- **THEN** startup fails safely
- **AND** accepted configurations retain bounded owners, reviews, jobs and queue capacity
