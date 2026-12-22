# assessment-backend Specification

## Purpose

Define trusted Web assessment execution, access control, lifecycle and resource ownership.

## Requirements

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

### Requirement: Execution-free review and atomic launch

The backend SHALL inspect authorized revisions and validate effective
setup using shared rules without running commands. It SHALL require a
live owned review, identical permitted setup and explicit native
acknowledgment to enqueue at most once.

#### Scenario: Review
- **WHEN** a repository or explicit configuration and optional selection are reviewed
- **THEN** the response identifies eligible targets, effective scenarios, gate names, capped limits and catalog version
- **AND** only a runnable single target gets a prospective ID

#### Scenario: Rejected input
- **WHEN** the language, target, configuration, command arguments, selection or acknowledgment is invalid
- **THEN** the corresponding safe API error prevents launch without fallback

#### Scenario: Stale or denied
- **WHEN** a reviewed input, SHA availability, catalog or limit changes
- **THEN** a permitted change requires fresh review with 409 and a policy denial takes precedence with 403

#### Scenario: Concurrent replay and saturation
- **WHEN** identical launches race for one reviewed ID
- **THEN** one accepted job returns 202 and its replays return 200 without duplication
- **AND** other work exceeding capacity returns 429 without starting or losing a valid review

### Requirement: Separate supervised execution

Only a separate runner process SHALL run the shared engine's native
probes and gates. It SHALL enforce exact command approvals, private
workspaces, time and output limits, warning and cleanup. The scheduler
SHALL cap active and pending runs and discard source data after use.

#### Scenario: Trusted execution
- **WHEN** a job starts
- **THEN** only the pinned tree and authorized execution inputs reach the runner, without host, Git or browser credentials
- **AND** failed baseline prevents mutation and produces separate baseline results

#### Scenario: Interruption and failure
- **WHEN** cancellation, timeout, server loss or runner failure interrupts work
- **THEN** remaining work stops, owned processes and files are cleaned up and no failure is reported as successful defect detection
- **AND** repeated cancellation preserves the actual state and a cleanup failure remains observable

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

### Requirement: End-to-end execution budget and supervision

The service SHALL validate explicit configuration before acquisition,
use one captured launch tree and count acquisition and queue time against
the effective assessment timeout. Command supervision SHALL survive
abrupt loss of the server or runner.

#### Scenario: Slow acquisition
- **WHEN** acquisition and queue time consume the effective budget of an admitted run
- **THEN** it ends in TIMEOUT without starting a native command

#### Scenario: Abrupt loss
- **WHEN** the server or runner is killed during a gate with a child
- **THEN** the supervising processes stop the gate group and confirm termination before releasing its scratch space

### Requirement: Request body boundaries

The service SHALL reject bodies on bodyless operations and incorrect
declared JSON media types before processing requests.

#### Scenario: Malformed cancellation
- **WHEN** cancellation includes a nonempty or unknown length body
- **THEN** the request fails and the active assessment continues

#### Scenario: JSON operation
- **WHEN** a client declares a conflicting or unsupported media type on an operation expecting JSON
- **THEN** the request is rejected without side effects while valid JSON requests remain supported

### Requirement: Browser-compatible trusted loopback session

The service SHALL honor the API v1 HTTP exception only on its exact
trusted IPv4 loopback listener without TLS. Session creation and
revocation SHALL retain the existing host-only HttpOnly strict cookie
scope and all caller checks. TLS SHALL always use Secure.

#### Scenario: WebKit starts a local session
- **WHEN** a browser bootstraps on the configured plain loopback origin
- **THEN** its cookie is usable for capabilities, refresh and inspection
- **AND** revocation removes the grant and the next protected read fails

#### Scenario: Invalid caller or transport
- **WHEN** an untrusted authority or cross-origin mutation requests a session
- **THEN** no cookie or access is granted
- **AND** forwarded headers cannot relax cookie security

### Requirement: Approved GitHub repository page

The service SHALL recognize a GitHub repository page spelling of an
approved clone throughout setup without changing the fetch destination,
permissions, credentials or identity checks.

#### Scenario: Paste an approved page
- **WHEN** a user supplies the simple HTTPS github.com owner and repository page with optional trailing slash
- **THEN** an exact policy entry takes priority and otherwise only the matching approved .git entry can be used
- **AND** the submitted setup remains bound to the reviewed SHA for launch

#### Scenario: Unapproved or ambiguous page
- **WHEN** an input differs by owner, repository, host, port, escaped path, credentials or extra URL components without exact approval
- **THEN** access is denied before acquisition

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

### Requirement: Temporary review storage
Inspection, review and launch revalidation SHALL release all temporary captures before returning unless ownership passes atomically to one admitted job. Review records SHALL retain no source tree.

#### Scenario: Abandoned review
- **WHEN** a user inspects or reviews a repository and never launches
- **THEN** only bounded review metadata survives the request

#### Scenario: Rejected launch
- **WHEN** revision or effective inputs disagree, authorization fails, admission is full or the reservation is lost
- **THEN** the request releases its acquisition and review data, surfaces cleanup failures and leaves no unowned launch tree

### Requirement: Admitted snapshot ownership
The admitted job SHALL own the revalidated capture through queueing and supervised execution. Runner handoff SHALL preserve identity without serializing source payloads or credentials or fetching again. Release SHALL precede public terminal status and remain independent of report retention.

#### Scenario: Duplicate launch
- **WHEN** identical concurrent launch requests succeed
- **THEN** one job owns one capture and its runner reads exactly the reviewed revision and effective inputs

#### Scenario: Pending job ends
- **WHEN** cancellation, deadline, owner cancellation on expiry or shutdown removes queued work
- **THEN** cleanup runs once without starting a runner and any failure remains observable alongside the terminal cause

#### Scenario: Setup cutoff passes
- **WHEN** setup expires while a valid reserved launch or admitted run remains live
- **THEN** the capture remains available under the existing execution deadline until its last authorized use

#### Scenario: Runner exits
- **WHEN** the runner completes, fails to start, rejects a substituted snapshot or disconnects
- **THEN** supervision and owned storage cleanup finish or report bounded failure before terminal publication and cleanup failure precludes success

### Requirement: Scope after inspection

Initial Web inspection SHALL remain configuration-neutral and report provisional targets and default availability. Validation SHALL use the inspected SHA and exactly one document. Explicit YAML SHALL replace the default before acquisition. Repository review SHALL resolve settings before extraction. Review SHALL offer only targets resolved by the same scoped binding rules as CLI preparation.

#### Scenario: Explicit recovery
- **WHEN** a repository with invalid YAML is successfully inspected and the user supplies a valid replacement
- **THEN** review applies only the replacement and discovery without a target returns scoped candidates without a launch ID

#### Scenario: Target outside selection
- **WHEN** the preliminary choice is absent from otherwise valid scoped candidates
- **THEN** validation returns AMBIGUOUS_TARGET and permits rediscovery without the choice

#### Scenario: Required input omitted
- **WHEN** validation encounters an unmet explicit include or an excluded active default
- **THEN** it returns INVALID_CONFIG without exposing raw paths or granting launch

#### Scenario: Configured service after inspection
- **WHEN** inspection lists the root and nested modules and repository or replacement YAML declares only `api` at `service1` under the root module
- **THEN** validation without a choice returns only `api` at `service1` without launch authorization
- **AND** selecting that ID validates its effective gates against the pinned revision

#### Scenario: Concealed module
- **WHEN** a configured service could have a nearer manifest hidden by source selection
- **THEN** review rejects the configuration without disclosing host paths or permitting launch

### Requirement: Scoped launch binding

Launch SHALL revalidate the owned setup, pinned SHA, active document, scope and selected content alongside existing policy and effective settings. It SHALL hand only the matching launch snapshot to the supervised runner once. Failure SHALL release temporary storage without execution.

#### Scenario: Ref moves
- **WHEN** the inspected branch advances before validation or launch
- **THEN** both use the inspected SHA or fail closed without following the branch

#### Scenario: Equivalent visible review
- **WHEN** scope, configuration or selected content changes while visible target and gate names stay identical
- **THEN** launch rejects the mismatch without admission and requires fresh review

#### Scenario: Reviewed run
- **WHEN** unchanged scoped input is admitted and the original source becomes unavailable
- **THEN** the runner uses the accepted files and configuration without reacquisition or expansion of scope

#### Scenario: Revalidate service identity
- **WHEN** launching a reviewed directory target
- **THEN** the runner receives the same configured ID, directory, owning module context and effective gates for the bound snapshot or launch fails before execution

### Requirement: Continuous Web storage ownership
Inspection and review SHALL each budget and release their temporary capture and discovery trees. Launch SHALL preserve one trusted run budget across revalidation, admission, queue, runner and final disposal. Borrowing the accepted snapshot SHALL neither reset capacity nor duplicate its charge. Job-local caches SHALL count until removed.

#### Scenario: Review and rejected launch
- **WHEN** review finishes, setup expires before admission or launch fails revalidation or admission
- **THEN** temporary storage is cleaned, failures are surfaced safely and no execution tree is retained for reuse

#### Scenario: Queue cancellation
- **WHEN** an accepted job waits beyond setup expiry
- **THEN** its snapshot remains charged and available until cancellation or execution
- **AND** cancellation in the queue disposes of it without starting a runner

#### Scenario: Runner pressure or loss
- **WHEN** job cache growth exhausts capacity or the runner exits unexpectedly
- **THEN** the backend stops supervised work, reconciles residual allocations and cleans the owned job before terminal publication
- **AND** resource and cleanup failures remain distinguishable without exposing paths, credentials or other sessions

### Requirement: Enforce reviewed directory selection

The backend SHALL derive permission, target, owner and effective gates from the active document and pinned snapshot at validation and again before admission. Only a resolved explicit choice with authorized bound gates and valid settings SHALL receive a launch identity. The runner SHALL independently verify the handed-off snapshot and reproduce the reviewed operation before native work.

#### Scenario: Replacement and direct requests
- **WHEN** repository YAML allows extra paths but explicit YAML declares targets and omits permission
- **THEN** a direct unlisted path request fails under the replacement even if previously allowed
- **AND** an exact permitted choice still requires server source and command approval

#### Scenario: Changed operation
- **WHEN** launch changes selector kind even for the same target, or revalidation changes source, document, permission, owner, identity, ordered commands, directories, scenarios, catalog or limits
- **THEN** the backend refuses admission and releases acquired resources
- **AND** identical authorized retries retain existing idempotency

#### Scenario: Runner disagreement
- **WHEN** the runner finds a different snapshot, selector, target, module, effective settings or gate plan despite identical gate names
- **THEN** it fails closed before toolchain, dependencies or gates without fetching a replacement

#### Scenario: Unauthorized common command
- **WHEN** a permitted custom directory binds a common command outside server policy
- **THEN** review and direct launch deny execution even with native acknowledgment

### Requirement: Maintain authoritative execution activity
The service SHALL maintain active gate associations independently of log retention and publish timestamped masked summaries for confirmed preparation, baseline, scenario and gate starts and finishes, mutation application, cleanup and report availability. It SHALL preserve owner-only access and record gate outcomes separately from scenario verdicts.

#### Scenario: Parallel completion
- **WHEN** two active scenarios run the same gate and one finishes the gate
- **THEN** only its association clears and the other survives even after 100 subsequent summaries

#### Scenario: Interrupted or failed run
- **WHEN** cancellation, timeout, baseline failure or runner loss terminates work
- **THEN** terminal status contains no active work and no invented successful completion
- **AND** report availability is logged only when a report is retained

#### Scenario: Untrusted output
- **WHEN** a process emits secrets, paths or control characters or fails to start
- **THEN** summaries expose only bounded public facts without command lines, streams or raw errors
- **AND** another session cannot read them

### Requirement: Continuous private assessment totals
The backend SHALL preserve one assessment's observations from launch acquisition across admission, queueing, runner supervision and final cleanup. Only the authorized owner SHALL receive aggregates. Collection SHALL stay local and follow existing expiry and shutdown rules.

#### Scenario: Ownership transfer
- **WHEN** launch acquisition peaks above later runner disk use and the client retries launch
- **THEN** the accepted run retains the early peak once without mixing review, rejected launch or other job data
- **AND** cleanup observations can still raise it before report publication

#### Scenario: Interrupted run
- **WHEN** queued cancellation, timeout, runner loss or cleanup failure ends a run
- **THEN** current values clear and any available partial report retains valid peaks with gaps identified
- **AND** late updates cannot resurrect activity or create a missing report

#### Scenario: Access denied
- **WHEN** another session requests totals or retained access expires
- **THEN** no measurements are disclosed
- **AND** even authorized responses contain no process identities, arguments, paths or raw errors from collection

### Requirement: Job-bound disk composition
The backend SHALL bind current and retained disk details to the authorized assessment from acquisition through cleanup.

#### Scenario: Concurrent dispatch
- **WHEN** a job peaks during acquisition while another job grows a private cache
- **THEN** only the first job's acquisition composition accompanies its peak after runner handoff

#### Scenario: Interrupted run
- **WHEN** cancellation or timeout ends a run with a prior peak
- **THEN** terminal status contains no current details and any partial report retains the matching peak details

#### Scenario: Access loss
- **WHEN** another session requests the snapshot or report
- **THEN** no totals or breakdown leak
