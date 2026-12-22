# web-api-contracts Specification

## Purpose

Define the versioned Web exchanges and verification guarantees shared by
the typed client, mock API and future assessment backend.

## Requirements

### Requirement: Versioned Web contract

The Web API SHALL describe all session, discovery, configuration, assessment,
event and report operations under a versioned path in a machine-readable
contract. Each operation SHALL identify its inputs, security requirements,
success responses and applicable errors. API versioning SHALL remain
independent of report, catalog and configuration versions.

#### Scenario: Offline consumption
- **WHEN** a contributor resolves the contract with network access disabled
- **THEN** all references resolve locally and each operation has a unique identifier
- **AND** the contract identifies the JSON data schema for each stream message

#### Scenario: Typed calls
- **WHEN** a consumer builds a request with a missing required field or an unsupported selection profile
- **THEN** strict type checking rejects the call
- **AND** importing the client alone sends no requests and opens no streams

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

### Requirement: Project and configuration review

The contract SHALL support registered languages, the built-in versioned
catalog, authorized Git inspection, target discovery, command-free template
retrieval and validation of versioned YAML. It SHALL expose effective
selection and server limits for review, including the effective scenario
concurrency. Inspection and validation SHALL have no execution side effects.

#### Scenario: Pinned source and target
- **WHEN** an authorized public or pre-approved private repository is inspected with a branch, tag or SHA
- **THEN** the result identifies the resolved commit, target candidates and repository configuration availability
- **AND** launch binds one eligible target to that revision or fails if the reviewed input is stale

#### Scenario: Explicit input and selection
- **WHEN** an explicit document and selection override are supplied alongside a repository default
- **THEN** validation uses only the explicit document with the requested profile, category and ID filters replacing its selection
- **AND** the response identifies the effective scenario IDs, catalog version and capped limits

#### Scenario: Language capabilities change
- **WHEN** an example adds another registered language identifier
- **THEN** capability and target records accept it without changing their schemas
- **AND** an unsupported target has an explicit error code

#### Scenario: Rejected inputs
- **WHEN** a request includes a forbidden source, embedded credential, disallowed command, malformed YAML or ambiguous launch target
- **THEN** the contract defines a rejection with no queued assessment or fallback to another configuration

#### Scenario: Effective scenario concurrency
- **WHEN** review resolves limits for launch under an operator policy that sets the scenario concurrency to four
- **THEN** the response reports four as the effective scenario concurrency and a launched run executes with that limit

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

### Requirement: Recoverable event stream

The event contract SHALL define ordered assessment-scoped progress and
masked log messages, cursor precedence, bounded replay and a reset signal.
A REST snapshot SHALL remain authoritative after refresh, loss of continuity
or termination.

#### Scenario: Subscribe after reading status
- **WHEN** status includes sequence 8 and an event arrives before the stream opens with cursor 8
- **THEN** replay starts at 9 and continues into live delivery without a gap

#### Scenario: Reconnect after partial replay
- **WHEN** the initial cursor is 8 and the browser reconnects with last event ID 11
- **THEN** replay resumes after 11 and previously applied sequences are ignored

#### Scenario: Invalid continuity
- **WHEN** a cursor has expired, a sequence is skipped or a message is malformed or belongs to a different assessment
- **THEN** the contract directs the consumer to discard the invalid update and obtain fresh status before resuming

#### Scenario: Stream ends
- **WHEN** a terminal event arrives or the connection fails
- **THEN** the contract directs the consumer to check REST status and stop reconnecting on termination or lost access

### Requirement: Shared report semantics

The Web contract SHALL use one versioned report document for display and
JSON download. It SHALL preserve shared assessment facts, evaluation,
evidence, recommendations and metrics. Unconfirmed fields SHALL be marked
provisional. The client SHALL preserve supplied results without deriving
verdicts, applicability, completeness or rates.

#### Scenario: Report identity and details
- **WHEN** a complete synthetic report is read and downloaded
- **THEN** both uses share assessment identity, versions, revision, target facts, settings, duration, baseline, scenarios, gate results, validation, evidence and recommendations
- **AND** scenario and gate identities support matrix and evidence lookup where attribution is supplied

#### Scenario: Incomplete detection
- **WHEN** one gate supplies matching evidence without blocking and another times out
- **THEN** the example preserves DETECTED alongside incomplete coverage and the gate timeout
- **AND** a failing exit code alone supplies no detection evidence

#### Scenario: Unavailable metrics
- **WHEN** an example contains an unavailable effectiveness rate and a valid zero coverage rate
- **THEN** the client preserves the distinction and the absolute counts
- **AND** missing provisional category or high and critical summaries stay unavailable

### Requirement: Safe and localizable exchanges

The contract SHALL provide stable error codes and safe location diagnostics.
Reports, events, diagnostics and client error messages SHALL exclude
credentials, gate arguments, raw command output and unredacted input.
Technical identifiers, states and verdicts SHALL remain locale-independent.

#### Scenario: Sensitive validation error
- **WHEN** an invalid document includes a synthetic sensitive value
- **THEN** the error example identifies the offending location and reason without echoing the value or source line

#### Scenario: Unexpected response
- **WHEN** a transport fails or returns an unexpected HTML error containing a synthetic sensitive value
- **THEN** the client exposes a safe failure without response text or raw exception details

### Requirement: Reproducible contract checks

Web verification SHALL cover contract-only changes and fail on invalid
references, schema or example mismatches and stale generated types.
Checks SHALL use synthetic data without requiring a live server or Go build.

#### Scenario: Valid examples
- **WHEN** the checked-in request, response, error and framed stream examples are verified offline with installed dependencies
- **THEN** each conforms to its declared operation or event schema and regenerated types match the committed output

#### Scenario: Regression detection
- **WHEN** a reference breaks, a required example field is removed, an event payload has an invalid kind or generated types are stale
- **THEN** each defect independently fails the Web check without rewriting committed files

### Requirement: Schema 2 report compatibility

The API contract and typed client SHALL accept shared Web assessment
reports in schema 2 while preserving schema 1 examples. They SHALL
preserve supplied facts without recalculation.

#### Scenario: Live format
- **WHEN** complete and interrupted schema 2 documents cross the Web boundary
- **THEN** identity, environment, limitations, effective settings, inventory, gate outcomes, evidence, completeness and all provided summaries survive reading and export
- **AND** an empty root target path and unavailable rates retain their meaning

#### Scenario: Invalid document
- **WHEN** a schema 2 document omits mandatory data, contains an unsupported field or claims an unknown version
- **THEN** verification rejects it without treating it as a valid legacy document

### Requirement: Partial positive verdicts

Schema 2 Web metrics SHALL accept and preserve the optional safe
nonnegative integer `partial` supplied by the shared report.

#### Scenario: Positive finding and incomplete gate
- **WHEN** a blocked scenario also has a timed out gate and the report supplies partial counts overall and by category
- **THEN** the browser displays the incomplete report and exports all supplied counts unchanged

#### Scenario: Invalid partial
- **WHEN** the field is negative, fractional or outside safe integer bounds
- **THEN** the Web contract rejects the document

### Requirement: Opt into directory review

API v1 Setup SHALL accept optional `target_preview: true` and at most one nonempty `target_id` or `target_path`. Path requires opt-in. Launch SHALL require exactly one selector and the reviewed Setup. Legacy requests SHALL retain the closed Review shape. Extended Review SHALL include computed `allow_custom_targets` and unchanged eligible `targets`, plus `target_preview` details only for a resolved choice.

#### Scenario: Discovery and selection
- **WHEN** validation opts in without a selector
- **THEN** it returns permission and candidates without target_id, preview or assessment_id
- **AND** resolving a path or ID returns target_id and a preview containing the resolved Target, project_root, applicable manifest and ordered gates with name and directory matching gate_names

#### Scenario: Legacy validation
- **WHEN** a caller omits opt-in and uses no selector or an ID
- **THEN** validation and corresponding ID launch remain compatible with the original strict v1 schemas

#### Scenario: Malformed setup
- **WHEN** either endpoint receives conflicting, empty or null selectors, a path without opt-in, false opt-in, client permission or client-computed preview data
- **THEN** it returns 400 BAD_REQUEST

#### Scenario: Path diagnostics
- **WHEN** a well-formed path request is restricted, ambiguous or unavailable
- **THEN** validation returns 422 AMBIGUOUS_TARGET with field target_path and a safe reason without host locations or command details

### Requirement: Recoverable scoped activity and timed log entries
The Web contract SHALL distinguish a baseline gate from concurrent scenario and gate pairs in snapshots. It SHALL define matching log records for snapshots and ordered events with a stable sequence, UTC timestamp, level, safe summary and typed facts for localization. Completion facts SHALL include recorded duration and outcome when available.

#### Scenario: Concurrent snapshot
- **WHEN** three scenarios are active and two run gates
- **THEN** the snapshot identifies both pairs and preserves the third active scenario without a gate
- **AND** validation rejects duplicate scenario assignments, inactive owners and terminal activity

#### Scenario: Replay boundary
- **WHEN** a log event is replayed after its entry appeared in status
- **THEN** both representations identify the same entry and timestamp even if other entries share that timestamp

#### Scenario: Malformed summary
- **WHEN** a timed entry has an invalid timestamp, negative duration or multiline message
- **THEN** contract validation rejects it

#### Scenario: Preserve existing consumers
- **WHEN** a client omits the activity opt-in on a snapshot or stream request
- **THEN** it receives the existing closed response shape with the same cursor ordering
- **AND** changing the presentation option does not change launch identity

### Requirement: Recoverable usage snapshot
API v1 SHALL expose resource_usage on status GET with activity=1 and resources=1. It SHALL carry a nonnegative safe integer revision and both report metrics extended with optional current_bytes under the same byte bounds. Revision SHALL increase on each published observation or gap independently of the event sequence. OpenAPI, examples and typed clients SHALL support this shape and the shared schema 2 report extension.

#### Scenario: Quiet gate
- **WHEN** two observations occur with no execution event
- **THEN** status returns the latest revision and peaks with unchanged sequence, log and replay capacity

#### Scenario: Closed projections
- **WHEN** either opt-in is missing
- **THEN** status retains its prior projection and SSE remains unchanged

#### Scenario: Invalid values
- **WHEN** current exceeds peak, terminal current is present or a resource object includes an unknown field
- **THEN** contract validation rejects the snapshot

### Requirement: Disk breakdown objects
API v1 SHALL allow optional resource_usage.disk.current_breakdown only on activity=1&resources=1 status and optional resource_usage.disk.peak_breakdown only in schema 2 reports. Each present object SHALL contain exactly acquisition_bytes, snapshot_bytes, workspace_bytes, dependency_cache_bytes, build_cache_bytes, temporary_bytes and other_bytes as nonnegative safe integers summing to the associated present current_bytes or peak_bytes. OpenAPI, examples and typed clients SHALL agree.

#### Scenario: Same total changes composition
- **WHEN** a newer observation redistributes bytes without changing the total
- **THEN** the revision advances and clients receive the new composition without SSE or log changes

#### Scenario: Invalid details
- **WHEN** details appear on memory, lack their total, contain extra or missing keys, unsafe values or a mismatched sum
- **THEN** validation rejects the payload while a valid total alone remains accepted
