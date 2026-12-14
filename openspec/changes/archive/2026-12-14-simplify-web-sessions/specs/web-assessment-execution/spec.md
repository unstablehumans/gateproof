## MODIFIED Requirements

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
