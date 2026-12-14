## MODIFIED Requirements

### Requirement: Session-bound access

The contract SHALL require a live same-origin session for all operations
except explicit bootstrap. It SHALL specify bounded lifetime, protection
against cross-origin mutations, non-cacheable responses and uniform access
checks for status, cancellation, events and reports. Session credentials
SHALL stay out of URLs and application storage.

#### Scenario: Refresh in the same session
- **WHEN** the current session is read again before expiry
- **THEN** no deadline is extended and an owned assessment can be recovered by ID
- **AND** reading session status never creates a new session

#### Scenario: Access ends
- **WHEN** the session ends, expires or is lost on restart
- **THEN** the contract requires streams to close and subsequent protected calls including JSON download to return 401
- **AND** it specifies cancellation of outstanding work and cleanup of temporary data

#### Scenario: Foreign assessment
- **WHEN** a valid session requests an expired or foreign assessment by ID
- **THEN** every assessment-specific operation specifies the same 404 response as for an unknown ID

#### Scenario: Cross-origin mutation
- **WHEN** a launch or session change lacks the required origin or request header
- **THEN** the contract specifies rejection before any side effect

#### Scenario: Automatic ownership for explicit inspection
- **WHEN** POST /session creates or resumes the owner before inspection
- **THEN** it returns 201 or 200 respectively with a fresh setup_expires_at UTC timestamp and preserves all existing result deadlines
- **AND** GET /session reports that setup timestamp even if it has passed while the owner has work or results

#### Scenario: Setup ends while results remain
- **WHEN** a live owner requests capabilities, catalog, inspection, template or validation after its setup cutoff
- **THEN** the service returns 409 STALE_SETUP without renewal and earlier results remain accessible
- **AND** a delayed setup response cannot issue a binding past the original request cutoff even after renewal in another tab

#### Scenario: Expired review
- **WHEN** another inspection renews setup after a prospective ID reaches its own cutoff
- **THEN** the old unused ID cannot authorize a launch and a retained accepted ID remains recoverable

### Requirement: Assessment lifecycle

The contract SHALL define asynchronous creation after native execution
acknowledgment, status and cancellation. Status SHALL distinguish all
shared assessment states and expose baseline, progress as the ordered set
of active scenarios with completed and total scenario counts, bounded
masked logs, terminal result expiry, sequence and report availability. A cancellation
request SHALL preserve the actual state until termination is confirmed.

#### Scenario: Reviewed configuration changes
- **WHEN** validation resolves one target and all inputs for launch
- **THEN** it returns a session-bound prospective assessment ID without creating a run
- **AND** a permitted change to the YAML, selection or effective limits before launch requires 409 and a new review

#### Scenario: Launch and queue refusal
- **WHEN** a reviewed launch is accepted
- **THEN** the caller receives 202 with an assessment ID and initial snapshot
- **AND** missing acknowledgment and queue saturation have distinct failure responses without automatic launch retries

#### Scenario: Launch response is lost
- **WHEN** an accepted launch loses its response
- **THEN** the caller can retrieve status and request cancellation using the previously issued ID
- **AND** an identical explicit retry returns the existing snapshot without queueing another run

#### Scenario: Baseline failure
- **WHEN** the baseline fails
- **THEN** the terminal snapshot identifies BASELINE_FAILED with separate baseline outcomes and no mutation results

#### Scenario: Multiple active scenarios
- **WHEN** a running assessment reports three scenarios in flight and two completed
- **THEN** status lists the three active scenario IDs in selection order with completed and total counts that track completions

#### Scenario: Cancellation races completion
- **WHEN** cancellation is repeated after the run has already terminated
- **THEN** the response preserves the terminal outcome and report availability

#### Scenario: Interrupted run
- **WHEN** a run ends in FAILED, CANCELLED or TIMEOUT
- **THEN** the snapshot distinguishes an available partial report from an unavailable report
- **AND** requesting a pending or unavailable report returns a conflict with a distinct reason

#### Scenario: Result deadline
- **WHEN** a launch, status, replay or cancellation response carries a snapshot
- **THEN** expires_at is absent during work and required as a fixed UTC timestamp on every terminal snapshot
- **AND** contract checks reject an active result deadline or missing terminal deadline
