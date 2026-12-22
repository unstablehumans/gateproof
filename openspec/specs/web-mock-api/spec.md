# web-mock-api Specification

## Purpose

Let Web contributors exercise reproducible assessment flows through the
versioned API in development and tests before the backend is available.

## Requirements

### Requirement: Explicit local simulation

The Web mock SHALL serve all Web API v1 operations only in explicitly
enabled loopback development and isolated tests. It SHALL use synthetic
data exclusively. Production builds and preview SHALL exclude mock
handlers, fixtures and activation mechanisms.

#### Scenario: Opt in without a backend
- **WHEN** a contributor starts the documented mock mode with installed Web dependencies
- **THEN** the existing client and same-origin event stream can exercise a complete assessment without Go, credentials or external services
- **AND** opening the existing shell alone creates no session or run

#### Scenario: Mock disabled
- **WHEN** ordinary development starts or a production artifact is built and previewed even with the mock case selected
- **THEN** neither ordinary development nor preview serves mock API responses
- **AND** the production output contains no mock modules, fixture assets or worker

#### Scenario: Unexpected input
- **WHEN** a request supplies an unknown source, arbitrary command text or unmatched API path
- **THEN** the mock performs no outbound request, redirect, project access or command execution
- **AND** no unrecognized input starts a run

### Requirement: Reproducible contract checks

The mock SHALL support repeatable cases with controlled time and isolated
state. Web verification SHALL check fixture data and the resulting HTTP
and SSE exchanges against the current Web contract offline.

#### Scenario: Repeat a case
- **WHEN** two fresh test instances receive the same case, clock, identifier inputs and actions
- **THEN** assessment IDs, snapshots, sequences, reports and errors agree
- **AND** advancing or disposing one instance cannot change the other

#### Scenario: Contract drift
- **WHEN** a test independently introduces an invalid fixture field, disallowed operation and error pairing, mismatched event ID or inconsistent report identity
- **THEN** each defect fails verification without changing the contract or generated files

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

### Requirement: Synthetic setup and review

The mock SHALL expose capabilities, a versioned catalog with EN/RU text,
a command-free template and documented Git and configuration cases.
Reviews SHALL reflect the chosen fixture inputs and effective settings
without performing an assessment.

#### Scenario: Source discovery
- **WHEN** a supported public or pre-authorized private fixture is inspected by branch, tag or commit
- **THEN** it returns the pinned revision, candidate targets with registered language IDs and repository configuration availability
- **AND** a review with multiple unresolved candidates returns no prospective assessment ID

#### Scenario: Launch-ready review
- **WHEN** a supported repository or explicit configuration resolves to one eligible target with gates and scenarios
- **THEN** review returns the target, gate names, selected IDs, catalog version, effective selection and capped limits
- **AND** explicit YAML replaces the repository default and a selection override replaces only the selection
- **AND** each ready review supplies a fresh session-bound ID whose status remains 404 until acceptance

#### Scenario: Rejected setup
- **WHEN** a fixture represents policy denial, unsupported language, invalid YAML or invalid selection
- **THEN** the appropriate 403 or 422 code and safe diagnostics are returned without fallback, launch binding or execution

### Requirement: Reviewed launch and recovery

The mock SHALL accept at most one run per reviewed ID with an explicit
target and native acknowledgment. It SHALL recheck policy, pinned inputs
and effective settings before acceptance.

#### Scenario: Lost acceptance
- **WHEN** the first launch is accepted with 202 but the response is lost
- **THEN** status and cancellation work with the prospective ID
- **AND** an identical explicit retry returns 200 with the current snapshot and creates no second run

#### Scenario: Review no longer matches
- **WHEN** a permitted launch changes the reviewed revision, target, configuration, selection, catalog version or effective limits
- **THEN** it returns 409 STALE_SETUP without scheduling work
- **AND** a policy denial takes precedence over staleness and returns 403 POLICY_DENIED

#### Scenario: Refused launch
- **WHEN** the mock receives a launch without acknowledgment, simulates a full queue or simulates temporary service loss before acceptance
- **THEN** it returns 422 ACK_REQUIRED, 429 QUEUE_FULL or 503 SERVICE_UNAVAILABLE respectively
- **AND** no run starts or retries automatically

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

### Requirement: Ordered replay and recovery

The mock SHALL serve bounded, assessment-scoped SSE replay followed by
live events. It SHALL use v1 framing, cursor precedence and reset semantics
and maintain consistency with REST status.

#### Scenario: Subscribe across a race
- **WHEN** status shows sequence 8 and event 9 occurs before subscription with after=8
- **THEN** delivery starts at 9 and continues contiguously with decimal IDs equal to payload sequences
- **AND** heartbeat comments leave the sequence unchanged

#### Scenario: Reconnect
- **WHEN** a disconnected client sends Last-Event-ID 11 with the original after=8 and event 12 is retained
- **THEN** replay resumes at 12 and a terminal event leads to an identical final state and sequence on status read

#### Scenario: Cursor cannot be served
- **WHEN** a valid cursor falls outside retained history or ahead of current status
- **THEN** the mock sends a reset without an ID and closes the stream
- **AND** a fresh snapshot supplies the current cursor for recovery

#### Scenario: Invalid cursor
- **WHEN** after is missing or invalid, or a supplied Last-Event-ID is malformed
- **THEN** the mock returns 400 BAD_REQUEST before starting the stream without falling back to another cursor

### Requirement: Session-bound report fixtures

The mock SHALL expose the same versioned JSON for display and download.
It SHALL publish retained results before terminal notification and preserve
the supplied evaluation, metrics and optional provisional fields without
inferring missing values.

#### Scenario: Completed report
- **WHEN** a completed report is retrieved twice in the owning session
- **THEN** both documents agree with the reviewed setup, assessment ID, baseline and final status
- **AND** they preserve supplied evidence, recommendations, gate attribution, categories, high or critical escapes and incomplete detection alongside a gate timeout

#### Scenario: Partial report
- **WHEN** an interrupted run retains partial results
- **THEN** the report is available at the terminal event with only the supplied results
- **AND** unavailable rates remain distinct from zero and absent provisional fields remain absent

#### Scenario: Report conflicts
- **WHEN** a caller requests a report during execution or after termination without a retained report
- **THEN** the mock returns 409 REPORT_PENDING or 409 REPORT_UNAVAILABLE respectively

### Requirement: Safe synthetic output

The mock SHALL keep session credentials out of URLs and application storage.
Diagnostics, logs, events and reports SHALL exclude submitted YAML, secrets,
gate arguments, raw output and exception details.

#### Scenario: Sensitive input
- **WHEN** rejected input contains a synthetic sensitive marker
- **THEN** only safe error codes and applicable field, reason and location metadata are exposed
- **AND** the marker is absent from responses, streams and development logs

#### Scenario: Bounded log tail
- **WHEN** more than 100 log summaries arrive
- **THEN** status keeps at most the latest 100 with truncation indicated
- **AND** each summary in status and events is masked, single-line and at most 512 characters

### Requirement: Simulate directory reviews

The development mock SHALL provide deterministic contract-valid legacy and extended fixtures for repository and replacement validation, explicit path selection and launch. It SHALL preserve the reviewed selector and simulate server rejection without accessing real projects.

#### Scenario: Permission changes
- **WHEN** a fixture changes from discovery to a restricted declaration
- **THEN** the list and permission reflect the active document, the exact declaration keeps its gates and an unlisted child is rejected

#### Scenario: Review expires or changes
- **WHEN** a permitted child receives a preview and launch substitutes its generated ID or a different path
- **THEN** the mock refuses the changed setup and supports fresh validation

### Requirement: Reproduce scoped execution activity
The mock SHALL supply deterministic contract-valid snapshots and replay for slow baseline, concurrent gates, failed launch of a gate and interrupted execution using synthetic data.

#### Scenario: Recover concurrent checks
- **WHEN** a client reconnects after baseline while two scenarios run the same check
- **THEN** recovered activity and timestamped log entries match uninterrupted observation at the same sequence

#### Scenario: Gate never starts
- **WHEN** the fixture simulates a command launch failure
- **THEN** the log describes the failure without presenting a running gate

#### Scenario: Stop during baseline
- **WHEN** cancellation is confirmed while a baseline check is active
- **THEN** terminal status clears that check and retains the bounded history

### Requirement: Reproducible usage fixtures
The development mock SHALL simulate independent per-run observations on the execution clock and matching report peaks.

#### Scenario: Detached reader
- **WHEN** a subscriber disconnects during a simulated spike and reconnects after usage falls
- **THEN** status shows the lower current total and retained peak without a new log entry

#### Scenario: Missing readings
- **WHEN** a fixture loses one metric then ends early
- **THEN** its partial report distinguishes retained observations from unavailable values and legacy fixtures remain usable

### Requirement: Independent local mock cookie

The development mock SHALL issue, read and expire only its own host-only HttpOnly SameSite=Strict cookie `gateproof_mock_session` at `/api/v1`, Secure over HTTPS. It SHALL ignore `gateproof_session` regardless of cookie order and leave it untouched.

#### Scenario: Switch services on one host
- **GIVEN** a browser profile without legacy cookies has inspected a synthetic project on the mock
- **WHEN** the user inspects an approved repository on gpweb on another port of the same host and returns to the running mock
- **THEN** real capabilities and inspection succeed and the expected target appears without clearing site data
- **AND** both original grants remain usable without another bootstrap

#### Scenario: Only a real cookie is present
- **WHEN** a protected mock read carries only a valid gpweb cookie
- **THEN** the mock returns 401 SESSION_UNAVAILABLE
- **AND** explicit mock bootstrap creates an independent grant without replacing the real cookie

#### Scenario: Revoke either grant
- **GIVEN** the same browser has both grants
- **WHEN** the user revokes access on either service
- **THEN** only that service's cookie is expired and its protected reads return 401
- **AND** the other service still accepts its original grant

### Requirement: Simulated disk composition
The development mock SHALL supply deterministic per-run disk details and detail loss under the real status and report contracts.

#### Scenario: Reconnect after a tie
- **WHEN** composition changes at equal peak and then total falls during disconnection
- **THEN** reconnected status reflects the lower current composition and the report retains the first maximum composition

#### Scenario: Aggregate only
- **WHEN** only detail collection fails
- **THEN** the mock returns valid disk bytes without current details
