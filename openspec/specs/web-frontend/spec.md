# web-frontend Specification

## Purpose

Allow contributors to build, run and verify the GateProof browser application independently of the assessment backend and CLI.

## Requirements

### Requirement: Independent Web development

The documented Web development, build and test commands SHALL work from a clean checkout with the declared Web prerequisites alone. The entry page SHALL identify GateProof in the browser title and a visible top-level heading inside the main landmark.

#### Scenario: Local development without the Go stack
- **WHEN** a contributor installs the declared Web dependencies and starts the development server without Go, a backend or assessment tools
- **THEN** the local root page displays the GateProof heading and title
- **AND** the contributor can run the Web checks and produce the static build

### Requirement: Reproducible dependency installation

The Web package SHALL record toolchain versions and a dependency lockfile. The installation used for verification SHALL reject dependency declarations that disagree with the lockfile without silently updating it.

#### Scenario: Clean installation
- **WHEN** a contributor installs dependencies using the documented verification command on a clean checkout
- **THEN** installation succeeds and leaves tracked dependency files unchanged

#### Scenario: Stale dependency lock
- **WHEN** the declared version of a direct dependency disagrees with the committed lockfile
- **THEN** the verification install exits unsuccessfully and leaves the lockfile unchanged

### Requirement: Self-contained static entry page

The production build SHALL provide an entry document and all runtime assets needed to render it from a single static origin. Loading the initial application shell SHALL require no assessment service, external resources, credentials or telemetry.

#### Scenario: Static host with no backend
- **WHEN** only the output directory is served at the origin root and a fresh browser opens and reloads the page
- **THEN** the application renders its heading each time with no missing assets or uncaught errors
- **AND** the browser requests only files from that static origin

### Requirement: Independent Web verification

Changes to the Web package or its CI workflow SHALL trigger a distinct Web check. It SHALL verify dependency consistency, formatting, lint, type safety, component behavior, production build and browser startup. Failure of any stage SHALL fail the check.

#### Scenario: Web change passes
- **WHEN** a pull request changes the Web package and all Web verification stages pass
- **THEN** the Web check reports success independently of the Go check

#### Scenario: Verification rejects a regression
- **WHEN** a Web change introduces a type error or the built page fails to mount
- **THEN** the affected verification stage fails and the Web check cannot report success

### Requirement: CLI independence

The Go build and tests SHALL work from a clean checkout without a Web
toolchain, installed Web dependencies, SPA build output or local asset
generation. The CLI MAY include a versioned standalone report viewer
from the same Web presentation sources. Web verification SHALL detect
a stale viewer. Local installation and build of the Web package SHALL
preserve the Go checks.

#### Scenario: Go-only checkout
- **WHEN** a contributor builds and tests the Go project with its existing prerequisites and no Web setup
- **THEN** the Go commands succeed without installing frontend dependencies or generating Web assets
- **AND** the resulting CLI supports HTML scan output without companion files

#### Scenario: Both tracks in one checkout
- **WHEN** a contributor repeats the Go checks after installing Web dependencies and building the SPA
- **THEN** the same Go checks pass without changes to the Go module files or test exclusions

#### Scenario: Viewer drift
- **WHEN** a change to the shared report changes the offline build without refreshing the packaged viewer or the packaged copy alone is edited
- **THEN** Web verification fails until the packaged viewer matches the reproducible build from the reviewed sources

### Requirement: Local review of the product application

The primary documented manual review workflow SHALL use `pnpm dev:mock`
from the Web package with synthetic inputs on loopback. Contributors
SHALL be able to exercise the implemented screens through the application
and its existing mock API without a public site. The application SHALL
have no separate review UI, sample selector or alternate synthetic transport.

#### Scenario: Exercise assessment setup locally
- **WHEN** a contributor follows the English or Russian instructions from a clean Web install
- **THEN** they can open Home, enter Online Assessment, inspect a synthetic source, select a target and validate repository or explicit configuration
- **AND** they can exercise file input, editing, a template and safe diagnostics without contacting a repository or running project commands

#### Scenario: Explore both kinds of report
- **WHEN** a contributor follows the local walkthrough
- **THEN** the clearly labeled Demo Report works independently of any session, with filters and evidence but no access deadline or JSON action
- **AND** the existing mock API walkthrough provides a session-bound report with authorized JSON download

#### Scenario: Ordinary application has no synthetic bypass
- **WHEN** someone opens an old case link, sets browser flags or uses a known sample ID in ordinary development or the production build
- **THEN** only normal application routing and access rules apply
- **AND** no review controls, prefilled synthetic input, fake API responses or fallback to demo data appear

### Requirement: Product verification without publication

Web verification SHALL exercise the product directly and preserve
automated coverage of its supported behavior, failure cases and access
boundaries. Web UI changes SHALL include Playwright checks, visual
inspection of actual screenshots and independent review by someone who
did not implement the change. These checks SHALL require no public URL
or deployment credentials.

#### Scenario: Review a screen change
- **WHEN** a contributor changes a screen or its visible states
- **THEN** product tests cover those states, including failure and recovery, with isolated synthetic inputs where needed
- **AND** reviewers receive results for keyboard use, EN/RU, both themes, layouts from 320 CSS pixels and inspected screenshots
- **AND** review findings are corrected and rechecked before completion

#### Scenario: A product regression fails verification
- **WHEN** a Web PR breaks a protected read, editor interaction or report filter covered by a browser test
- **THEN** the independent Web check fails without publishing assets or requiring a deployed environment

### Requirement: No hosted review deployment

The Web package SHALL produce a single product application. The repository
SHALL have GitHub Pages disabled. Its automation SHALL NOT build, upload,
publish or probe a separate review site or request deployment privileges
for one.

#### Scenario: Merge with the review site retired
- **WHEN** a Web or documentation change reaches main after retirement
- **THEN** no review site is produced or deployed and no public smoke test runs
- **AND** the repository has no configured Pages site

#### Scenario: Retirement is incomplete
- **WHEN** a publication path remains, the repository still reports an enabled site or its setting cannot be verified
- **THEN** retirement cannot be recorded as complete
- **AND** a local build or an unreachable URL alone is insufficient evidence of shutdown

### Requirement: Trusted production shell

The trusted Go service SHALL optionally serve the built SPA and versioned
API on a single loopback origin. It SHALL preserve independent CLI and
Web builds, restrict asset access and exclude mocks.

#### Scenario: Production startup
- **WHEN** an operator supplies the built SPA and the user opens Home or reloads a hash route
- **THEN** the browser loads local assets and can call the same-origin API without a separate frontend service

#### Scenario: Boundary violations
- **WHEN** assets are unsafe or missing, a host is untrusted or a request attempts to read unrelated files
- **THEN** the service fails startup or refuses the request without exposing files or substituting HTML for API errors
- **AND** omitting the assets option preserves API-only operation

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

### Requirement: Localized in-product help

Web SHALL provide a visible Help link in the header and contextual links
for project setup, configuration, scenarios, execution and report interpretation.
Help SHALL use fixed local destinations in the active language and keep
the application and private inputs in the original tab.

#### Scenario: Consult help mid-task
- **WHEN** a keyboard user follows a contextual link from an edited draft, a run or a report
- **THEN** the relevant section opens in the current language with Web instructions visible even after a CLI selection
- **AND** the destination contains no project, draft, run or report data and receives neither opener nor referrer

#### Scenario: Return from unavailable help
- **WHEN** a help page cannot load
- **THEN** the original screen remains operable with its state intact and no assessment action is triggered

### Requirement: Deliver trusted documentation assets

The combined Web distribution SHALL include the built guides in
`web/dist/docs/`. The trusted service SHALL serve these under `/docs/`
from a bounded validated snapshot while preserving independent builds,
API-only operation, existing SPA validation and the SPA security policy.

#### Scenario: Read help from a packaged build
- **WHEN** the service starts with the combined output and a user opens help in English or Russian
- **THEN** GET and HEAD work for the corresponding pages and assets with correct content types, local search works, and application and API routes remain distinct

#### Scenario: Reject unsafe content and requests
- **WHEN** the bundle has unsafe paths, linked files, unsupported types or excessive content, or requests use an untrusted host, disallowed method, traversal or unknown route
- **THEN** startup or the request fails without leaking unrelated files, serving a fallback page or weakening application protections
