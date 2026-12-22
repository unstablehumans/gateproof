# web-assessment-execution Specification

## Purpose

Let users start one reviewed Online Assessment, follow it across interruptions
and open retained results during the owning session.

## Requirements

### Requirement: Acknowledge native execution before launch

Online Assessment SHALL require explicit acknowledgment for the current
complete review and a separate launch action. It SHALL warn that gates run
directly under the host account without container isolation, can access
that account's resources and require trusted projects and environments
without production access. It SHALL submit only the exact reviewed request
with acknowledgment and prevent duplicate submissions.

#### Scenario: Confirm a review
- **WHEN** validation confirms an explicitly chosen target, gates, scenarios and a prospective ID
- **THEN** the warning and initially unchecked acknowledgment appear beside the review
- **AND** neither validation nor acknowledgment starts a run and launch is unavailable without acknowledgment

#### Scenario: Invalidate consent
- **WHEN** the review is invalidated, replaced or repeated, even with identical inputs
- **THEN** prior consent cannot be used and any fresh review requires fresh acknowledgment
- **AND** discovery, incomplete or conflicting reviews and pending setup operations cannot launch

#### Scenario: Submit once
- **WHEN** the user launches an acknowledged review and repeats the action while it is pending
- **THEN** one request carries the bound ID, catalog version, native acknowledgment and reviewed URL, SHA, target and configuration
- **AND** repository references, explicit YAML including line endings, and presence and content of selection overrides are preserved without sending the ref or revalidating

### Requirement: Resolve launch outcomes

The UI SHALL distinguish acceptance, definitive rejection and uncertain
delivery. It SHALL check status by the original ID after uncertain delivery
and SHALL never automatically repeat launch. A retry SHALL require an
explicit action and the same reviewed request and ID in the live session before the review cutoff.

#### Scenario: Launch accepted or replayed
- **WHEN** launch returns an accepted or existing assessment snapshot
- **THEN** the UI follows that assessment and discards the launch payload
- **AND** no new review, ID or assessment is requested

#### Scenario: Temporary refusal
- **WHEN** launch returns QUEUE_FULL or SERVICE_UNAVAILABLE
- **THEN** distinct localized feedback offers an explicit identical retry only while the review remains valid
- **AND** no progress, automatic submission or subscription follows the refusal

#### Scenario: Invalid or obsolete request
- **WHEN** launch rejects the request, policy, configuration, selection, language, target or acknowledgment, reports STALE_SETUP or cannot find the binding
- **THEN** the user sees safe guidance for the cause and can return to setup
- **AND** the rejected binding cannot launch again and stale setup requires inspection and review again

#### Scenario: Lost response after acceptance
- **WHEN** launch loses its response or receives an unusable success response and status finds the run
- **THEN** the UI recovers the actual state and offers the same actions as after normal acceptance without another launch

#### Scenario: Acceptance still unknown
- **WHEN** the status check following uncertain delivery returns 404 or fails temporarily
- **THEN** the UI explains that the run might still start and offers another status check
- **AND** only an explicit identical retry is possible while the review is valid and the original request is still in memory

#### Scenario: Late response after the review cutoff
- **WHEN** the review expires before a refusal or uncertain status check returns
- **THEN** the UI discards the retry payload and offers no launch retry
- **AND** a late 404 after uncertain delivery still allows ID-only status checks while a definitive refusal directs the user back to setup

### Requirement: Present assessment progress and masked output

The UI SHALL show the assessment ID, canonical state, completed and total scenario counts, the active scenarios
and current gate when supplied, separate baseline results and bounded
service-masked log summaries. It SHALL preserve supplied facts without
evaluating gates, inferring detection, predicting completion or fabricating
missing data. It SHALL omit session terminology, expiry dates and timers.

#### Scenario: Follow an active run
- **WHEN** the service advances through QUEUED, PREPARING, BASELINE, RUNNING and FINALIZING
- **THEN** the stage and counts track the run, current work clears when absent and zero totals produce no invented rate
- **AND** an empty baseline is distinguishable from a successful baseline

#### Scenario: Concurrent active scenarios
- **WHEN** the service reports several active scenarios during RUNNING
- **THEN** the UI presents every supplied active scenario with the counts and does not infer outcomes or an order beyond the supplied list

#### Scenario: Baseline fails
- **WHEN** status confirms BASELINE_FAILED with failed baseline gates and no completed scenarios
- **THEN** the UI explains why scenarios did not run and shows baseline names, success, blocking, exit codes and supplied timeout flags separately
- **AND** no mutation outcome or detection claim appears even without a retained report

#### Scenario: Bounded log tail
- **WHEN** log summaries arrive during execution or a recovered snapshot replaces the tail
- **THEN** the user sees at most the latest 100 summaries in order, with levels and explicit empty or truncated states as applicable
- **AND** replay does not duplicate entries and multiline or over-512-character messages cannot enter the display

### Requirement: Recover live progress

The UI SHALL follow one active assessment from the authoritative status
sequence over the same-origin event stream. It SHALL ignore duplicates,
discard invalid updates and read fresh status before resuming after loss
of continuity. It SHALL bound automatic recovery, expose connection
failures and stop streaming at termination or access loss.

#### Scenario: Events between status and subscription
- **WHEN** the snapshot ends at sequence 8 and replay delivers 9 before live event 10 with a duplicate 9
- **THEN** the UI accounts for both new updates once and never regresses to an older snapshot

#### Scenario: Stream interrupted
- **WHEN** the stream disconnects, resets, skips a sequence or supplies malformed data, a mismatched event ID or a foreign assessment
- **THEN** the UI closes it, indicates recovery and checks status for the current assessment
- **AND** only a valid active snapshot allows resubscription after its sequence

#### Scenario: Repeated failure
- **WHEN** status is temporarily unavailable, inconsistent or invalid, or the stream repeatedly fails to make progress
- **THEN** the UI stops automatic attempts within a finite bound and offers an explicit status retry
- **AND** stale information cannot appear live or authorize a report transition

#### Scenario: Status lags a notification
- **WHEN** a status read requested after event 9 still returns sequence 8
- **THEN** the UI treats it as inconsistent and offers manual recovery without a loop of status requests

#### Scenario: Access lost on repeated disconnect
- **WHEN** the stream fails again without progress and a fresh status check returns 401 or 404 for the previously visible run
- **THEN** the UI clears the run and stops tracking, even when no automatic reconnect remains
- **AND** the user sees localized guidance about lost access or a missing assessment without session terminology

#### Scenario: Terminal notification
- **WHEN** a terminal event arrives
- **THEN** the UI closes the stream and requests final status before announcing an outcome or enabling a report
- **AND** late events and older reads cannot change a confirmed terminal snapshot

### Requirement: Request cancellation without assuming the outcome

The UI SHALL offer cancellation for an active assessment, suppress duplicate
requests while pending and continue tracking the actual state. It SHALL
never infer cancellation from a request, a disconnect or leaving the page.

#### Scenario: Cancellation accepted
- **WHEN** the user requests cancellation repeatedly and the service returns an active snapshot
- **THEN** only one cancellation request is sent while awaiting confirmation and progress remains visible
- **AND** only a confirmed CANCELLED state is presented as cancellation

#### Scenario: Completion wins
- **WHEN** finalization finishes first or cancellation returns an already terminal snapshot
- **THEN** the actual terminal outcome and report availability prevail and cancellation is no longer offered

#### Scenario: Cancellation fails
- **WHEN** cancellation is refused or its response is lost without loss of access
- **THEN** safe feedback distinguishes the failure from termination and the UI checks status without repeating cancellation
- **AND** an active run remains observable and the user can explicitly retry cancellation

### Requirement: Recover only within the owning session

A valid execution location SHALL support refresh by ID in Online Assessment
without bootstrapping a session or replaying a mutation. The UI SHALL
respect each terminal result deadline, isolate runs and clear protected data when access
ends. It SHALL keep only the ID in the execution path and persist no
assessment data in application storage or history state.

#### Scenario: Open or reload a run
- **WHEN** the user opens a valid execution link, refreshes after submitting launch or returns through history
- **THEN** the UI reads the existing session and owned status, resumes active progress or shows the terminal result
- **AND** no draft, consent, retry payload or cached protected display is restored

#### Scenario: Invalid location
- **WHEN** a malformed execution location is opened
- **THEN** the shell returns Home without requests or echoing the input

#### Scenario: Foreign or missing run
- **WHEN** a valid ID with no local launch attempt returns 404
- **THEN** the same safe missing state appears for foreign and unknown assessments without automatic recovery or demo fallback

#### Scenario: Access ends
- **WHEN** the terminal result deadline passes even in a hidden tab or a current protected call returns HTTP 401 even with an unreadable body
- **THEN** the UI removes protected data and actions, closes streams, stops pending work and explains access loss
- **AND** no late completion, automatic retry or session replacement restores access

#### Scenario: Change context
- **WHEN** the user leaves execution, hides the page for history restoration or switches to another assessment
- **THEN** obsolete operations and subscriptions stop and protected content cannot reappear from browser cache
- **AND** delayed responses including 401 and stream callbacks cannot affect the new context or start further work

#### Scenario: Untrusted content
- **WHEN** service labels or masked summaries contain markup or an error contains a synthetic private value
- **THEN** valid labels and summaries appear literally without new elements or requests and errors reveal no input, raw output, body or exception
- **AND** no credentials, setup, logs or results are copied into addresses, history state, storage, console or telemetry

#### Scenario: Setup expires during delivery
- **WHEN** the setup deadline passes during a valid launch, uncertain delivery, progress or reconnect
- **THEN** the UI can check the original ID and follow the run without creating a session or repeating launch
- **AND** an expired review never permits another submission

#### Scenario: Terminal cutoff
- **WHEN** the owner reloads after setup expiry while a terminal snapshot is retained
- **THEN** execution uses the returned result deadline and clears protected state at that cutoff even if other runs remain

### Requirement: Open retained results

The UI SHALL distinguish COMPLETED, BASELINE_FAILED, FAILED, CANCELLED
and TIMEOUT and use confirmed report availability independently of the
outcome. It SHALL offer the existing protected Report within Online
Assessment only for retained results, preserving session enforcement.

#### Scenario: Full or partial report
- **WHEN** a completed or interrupted run has an available report and the user opens it
- **THEN** the existing report for the same ID performs its authorized reads and preserves supplied completeness and download rules

#### Scenario: Pending or unavailable report
- **WHEN** a report is pending during execution or unavailable at termination
- **THEN** the corresponding explanation appears without a report request, link or invented results
- **AND** terminal progress and recorded baseline facts remain readable until departure or access loss

### Requirement: Accessible bilingual execution

The UI SHALL support keyboard operation, visible focus, accessible names,
non-color status cues and localized announcements in EN/RU and both themes.
It SHALL preserve technical values and remain usable from 320 CSS pixels
without clipping, overlap or horizontal page scrolling.

#### Scenario: Operate by keyboard
- **WHEN** a keyboard user acknowledges, launches, recovers, requests cancellation or opens a report
- **THEN** controls and feedback are reachable and identifiable and stage changes are announced without moving focus for each event or reading every log line

#### Scenario: Change preferences during execution
- **WHEN** the user changes language or theme with long technical values at 320 CSS pixels
- **THEN** labels and guidance update in place with focus on the preference control
- **AND** the action preserves consent or live progress as applicable without repeating requests or restarting the subscription

### Requirement: Live Online Assessment

The production SPA SHALL complete Online Assessment against the trusted
service and separate runner for public and approved private Git sources
with no simulated assessment, execution or API response.

#### Scenario: Real launch and recovery
- **WHEN** a user inspects an approved Git revision, selects a target, reviews valid YAML and selection, acknowledges native execution and launches
- **THEN** the real service pins the commit and the browser follows baseline, progress and masked output through terminal status with access to the retained report
- **AND** refreshing during the run recovers the same assessment without a second launch

#### Scenario: Private project
- **WHEN** the server reads an approved private repository requiring read-only authentication
- **THEN** anonymous access fails and the authorized run succeeds without exposing Git credentials to the browser or gates

#### Scenario: Refusal and recovery
- **WHEN** source authorization or configuration validation fails
- **THEN** the user can correct the input before execution and the rejected input starts no job

#### Scenario: Cancellation and cleanup
- **WHEN** the browser cancels active work and ends its session
- **THEN** the browser shows confirmed termination, protected recovery stops, and the service releases processes and source data

#### Scenario: Bilingual operation
- **WHEN** the live execution flow runs with EN and RU, both themes and desktop and mobile layouts
- **THEN** focus, labels, contrast and layout remain usable by keyboard from 320 CSS pixels

### Requirement: Launch the reviewed selector

After explicit acknowledgment the UI SHALL submit the exact reviewed Setup including preview opt-in and original selector. It SHALL NOT substitute a resolved ID for a path or supply computed permission, ownership or gates. Changed input or stale review SHALL invalidate acknowledgment and require fresh validation before a new launch.

#### Scenario: Exact or custom path
- **WHEN** an acknowledged path resolves to a named service or a generated identity
- **THEN** launch carries target_path alone as selector with the original assessment ID and catalog version

#### Scenario: Stale path
- **WHEN** the server rejects an obsolete preview
- **THEN** the UI withdraws launch readiness and offers review again without automatic resubmission

### Requirement: Follow current checks and inspect history
The execution view SHALL show the confirmed baseline gate or each active scenario with its own current gate when present. It SHALL show localized timestamped summaries in service order with recorded durations, gate outcomes and distinct scenario verdicts. Users SHALL be able to suspend automatic scrolling and resume following the latest entry by keyboard.

#### Scenario: Parallel work after reload
- **WHEN** a recovered snapshot contains two checks with the same name and a third scenario preparing
- **THEN** each check appears with its own scenario and the third has no inferred gate
- **AND** subsequent snapshots remove stale checks without duplicating history

#### Scenario: Inspect history
- **WHEN** the reader scrolls back and new records arrive
- **THEN** the view avoids forcing the reader to the end or moving keyboard focus
- **AND** resuming follows the newest entry and truncation remains visible when older entries expire

#### Scenario: Interpret execution facts
- **WHEN** a gate exits with code 1 before the scenario verdict arrives
- **THEN** the log shows the recorded gate outcome without claiming detection or a scenario error
- **AND** switching between EN and RU relabels retained summaries without restarting the run

### Requirement: Live resource totals
Web SHALL refresh current and observed peak memory and disk every second during active assessment, independently of logs, and restore them on refresh or reconnect. EN/RU labels and units SHALL remain readable in both themes at 320 CSS pixels without moving focus or announcing every tick.

#### Scenario: No progress events
- **WHEN** a gate runs silently for several seconds
- **THEN** totals refresh without changing log position or interrupting keyboard cancellation

#### Scenario: Recover after interruption
- **WHEN** connectivity drops and a newer snapshot arrives after reconnect at the same event sequence
- **THEN** stale current values are unavailable during disconnection and the newer totals and coverage replace them on recovery
- **AND** earlier responses cannot overwrite them

#### Scenario: Stop refreshing
- **WHEN** execution ends, access expires or the reader leaves the run
- **THEN** live refresh stops and no current reading leaks into another assessment

#### Scenario: Stalled observer or network
- **WHEN** a collection pass misses its next one-second deadline
- **THEN** the snapshot drops that metric's current value and preserves any peak with partial coverage
- **WHEN** status fails to advance for two seconds even if identical responses arrive
- **THEN** Web clears both current values until fresh observations arrive

### Requirement: Current disk disclosure
Web SHALL offer compact on-demand current categories beside live disk totals in EN/RU, accessible by keyboard in both themes from 320 CSS pixels. Updates SHALL preserve focus and expansion without announcing every tick.

#### Scenario: Refresh and reconnect
- **WHEN** a restored snapshot has newer resource revision at unchanged event sequence
- **THEN** current categories match the restored total and stale replies cannot replace them

#### Scenario: Expired or absent details
- **WHEN** the connection drops, current expires or a valid total arrives alone
- **THEN** old categories disappear and details read unavailable while any valid total remains visible

#### Scenario: Measured zero
- **WHEN** the user expands a measured zero breakdown
- **THEN** all seven categories including other display zero
