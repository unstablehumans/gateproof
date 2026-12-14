## ADDED Requirements

### Requirement: Repeatable browser verification

Web contributors SHALL be able to run the standalone browser journeys
individually, together, repeatedly and concurrently with bounded workers.
Each case SHALL own its mutable state and release acquired resources on
success and failure. Verification SHALL preserve separate production,
mock and trusted live evidence.

#### Scenario: Repeat against one mock server
- **WHEN** the setup and configuration journeys run twice in one invocation with a fresh mock server and the existing 32-session limit
- **THEN** every case passes without exhausting sessions or restarting the server between repeats

#### Scenario: A second browser visits a protected URL
- **WHEN** a different session opens the owner's active run or retained report
- **THEN** the foreign browser sees the missing-resource state without protected data or download actions
- **AND** the owner retains access until revocation or expiry

#### Scenario: A case fails after allocating resources
- **WHEN** a check fails with an active mock session, additional browser context or intercepted request
- **THEN** teardown releases the owned resources and surfaces cleanup failures alongside the original failure
- **AND** the next case starts with independent cookies, storage, requests and output files

#### Scenario: Run standalone and live checks separately
- **WHEN** a contributor runs the ordinary Web check with no Go service or credentials
- **THEN** the built application and the loopback mock are verified separately, including checks that the static build cannot provide the mock API
- **AND** the trusted suite requires its explicit Go harness and cannot pass using synthetic API responses in place of the live backend

#### Scenario: Recover from repository policy denial in both live browsers
- **WHEN** the pinned GitHub page journey in Chromium and WebKit encounters a repository policy refusal
- **THEN** the check verifies HTTP 403 with `POLICY_DENIED`, explicit replacement and a fresh successful validation
- **AND** no launch request occurs through acknowledgment of native execution and exactly one follows the separate Launch action
- **AND** after report reload each format requires a fresh authorized read and the JSON embedded in the HTML matches the complete JSON download

### Requirement: Browser evidence for failure and recovery

The Web check SHALL verify the following journeys through the product UI
with observable request and file outcomes. A failure of a protected read,
authorization, recovery, keyboard or accessibility check SHALL fail the run.

#### Scenario: Keep a draft and recover from stale setup
- **WHEN** the user declines a YAML replacement or selects a malformed UTF-8 file
- **THEN** the draft survives without submission or disclosure and a valid replacement can be validated
- **WHEN** validation subsequently reports stale setup
- **THEN** Git inputs remain available for inspection, the previous review cannot launch and a fresh review requires fresh consent

#### Scenario: Retry a temporary launch refusal
- **WHEN** the queue refuses an acknowledged launch of a reviewed file with scenario overrides
- **THEN** no automatic retry or progress subscription occurs
- **AND** an explicit keyboard retry submits the same ID and reviewed payload exactly once and follows the accepted run

#### Scenario: Recover from uncertain delivery
- **WHEN** a launch response is lost, the status read cannot yet find the run and the user reloads
- **THEN** recovery reads by the original ID, never resubmits or offers the discarded retry payload, and can show the run when status becomes available

#### Scenario: Completion wins after interrupted cancellation
- **WHEN** a cancel response is lost while the assessment is active
- **THEN** the browser checks status without repeating cancellation or declaring the run cancelled
- **AND** if the service reports completion the user sees that outcome and can open the available report

#### Scenario: Recover from export failure and respect revocation
- **WHEN** an HTML download of a schema 2 report receives a temporary failure
- **THEN** no file is saved until an explicit retry makes a fresh authorized read and saves the complete document
- **WHEN** a subsequent protected download returns 401 or 404 with an unreadable body
- **THEN** no additional file is saved, both actions and protected content disappear and no replacement session starts

#### Scenario: Recover locally from an invalid replacement
- **WHEN** a user replaces a displayed local report with a JSON document containing a duplicate key or invalid UTF-8
- **THEN** the previous result disappears, the error discloses no file content or name, and a valid file can be opened again by keyboard
- **AND** the operation works offline without contacting a service or persisting the document

### Requirement: Comparable browser verification results

Changes to browser scheduling SHALL include reproducible measurements
and preserve all existing scenario, security, accessibility and visual
checks. Verification SHALL distinguish the cost of additional coverage
from changes in the time to run the same journeys.

#### Scenario: Evaluate a scheduling change
- **WHEN** a contributor proposes a different worker count or parallel grouping
- **THEN** reviewers receive comparable repeated timings, worker counts, failures, retries, skipped cases and a mapping of the original checks to the new suite
- **AND** faster runs with lost checks, new instability or weaker isolation are rejected
