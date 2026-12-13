# web-ui-preview Specification

## Purpose

Let reviewers explore the implemented GateProof Web interface with
synthetic data at a public static URL without operating an assessment service.

## Requirements

### Requirement: Interactive review of the current application

UI Preview SHALL reuse the implemented Web screens, shared components,
navigation and design system. Every view SHALL visibly identify the preview
and its synthetic data. Reviewers SHALL be able to select every implemented
screen and distinct visible state without developer tools or setup.

#### Scenario: Explore a fresh site
- **WHEN** a reviewer opens the published root in a fresh browser
- **THEN** Home shows the GateProof verdict key and a synthetic preview notice
- **AND** Online Assessment opens its empty state and remains current when a report is selected
- **AND** Home and Online Assessment remain the only primary destinations

#### Scenario: Revisit a selection
- **WHEN** a reviewer selects a report, copies its URL, reloads or uses Back and Forward
- **THEN** the displayed case, selector and active section agree with the location
- **AND** a fresh browser can open that same case directly under the Pages project path with all assets loaded

#### Scenario: Unsupported location
- **WHEN** a reviewer opens a malformed or unknown route
- **THEN** the shell returns to Home without echoing the input
- **AND** an unknown well-formed report ID instead shows the localized missing state

### Requirement: Reproducible report states

The preview SHALL expose the W05a report states independently of timing.
It SHALL preserve the supplied technical facts, baseline, verdicts,
completeness, metrics and provisional field availability. It SHALL NOT
derive assessment outcomes or imply that an actual gate ran.

#### Scenario: Compare completed outcomes
- **WHEN** a reviewer switches between complete and incomplete completed reports
- **THEN** the completeness indicator follows each report independently of scenario coverage
- **AND** the incomplete sample shows DETECTED with an incomplete check, MISSED, 50% detection and 100% scenario coverage

#### Scenario: Inspect partial and sparse data
- **WHEN** a reviewer opens a retained CANCELLED report
- **THEN** effectiveness shows N/A, coverage shows 0% and omitted completeness is unknown
- **AND** other selectable variants distinguish omitted from empty summaries, separate categories, no escapes, unresolved IDs and incomplete checks outside the escape list

#### Scenario: Inspect a terminal snapshot
- **WHEN** the selected case is FAILED, TIMEOUT or CANCELLED without a report
- **THEN** the state, unavailable report message and supplied baseline or empty baseline are visible without effectiveness panels
- **AND** BASELINE_FAILED explains the stop before mutation and suppresses scenario summaries even when a document exists

#### Scenario: Switch away from transient or failed reads
- **WHEN** the reviewer selects loading, pending, expired, missing or failed read in turn
- **THEN** each distinct localized state remains inspectable without racing a timer
- **AND** switching cases clears the previous result and no late response restores it
- **AND** selecting a valid report works again without a page reload

### Requirement: Accessible bilingual controls

The preview SHALL support EN/RU and light/dark across all cases, including
preview controls, accessible names and errors. It SHALL retain the shell's
keyboard, contrast, responsive layout and preference behavior.

#### Scenario: Change preferences without losing context
- **WHEN** a keyboard user changes language and theme on a selected report
- **THEN** visible copy, accessible names, document language and theme update in place
- **AND** focus stays on the control and the selected case and technical values are preserved

#### Scenario: Use a narrow viewport
- **WHEN** a reviewer uses either locale and theme at 320 CSS pixels
- **THEN** navigation, skip link, controls and content remain operable without clipping, overlap or horizontal page scrolling
- **AND** focus is visible and statuses have text and non-color cues

### Requirement: Static and synthetic operation

The preview SHALL need only its own static files. It SHALL NOT contact
an API, event stream, external resource, repository or analytics service,
start an assessment, run commands, collect credentials or install a worker.
It SHALL keep report data in memory and persist only UI preferences.

#### Scenario: No services available
- **WHEN** a reviewer visits every case on a static server without a backend
- **THEN** only files under the site's static base are requested and all states remain usable
- **AND** no session cookie, report payload or diagnostic is written to application storage or logs

#### Scenario: Invalid input or unexpected operation
- **WHEN** a case receives an unexpected request, invalid response or unrecognized identifier
- **THEN** it fails safely without network fallback, private details or stale results
- **AND** markup-like technical values remain literal text and cannot trigger resource loads

### Requirement: Independent production build

Production and its normal preview command SHALL exclude preview-only
code, styles, data, assets, translations, controls and activation mechanisms.
The local mock SHALL remain restricted to explicit loopback development
and isolated tests. Production report access SHALL remain session-bound.

#### Scenario: Build in either order
- **WHEN** a contributor builds the preview and production in either order
- **THEN** their outputs remain separate and production contains no preview or mock material
- **AND** URL, storage, environment or mode changes cannot activate synthetic responses in production
- **AND** opening a sample link in production without access cannot display the sample report

#### Scenario: Detect contamination
- **WHEN** a preview import, lazy chunk, worker or copied fixture enters the production graph or output
- **THEN** verification fails before publication

### Requirement: Extendable and verified case coverage

Contributors SHALL have documented local build, review and extension steps.
Web checks SHALL verify the case inventory, both translations, valid synthetic
contracts and the expected visible outcome of each case.

#### Scenario: Extend a view
- **WHEN** a contributor adds a synthetic case for an existing screen following the instructions
- **THEN** the case is selectable and covered by browser verification without duplicating a product screen or changing deployment logic

#### Scenario: Incomplete case coverage
- **WHEN** a known screen or state lacks a case, a case key is duplicated, a translation is missing or a fixture violates its declared schema
- **THEN** the corresponding check fails before deployment

### Requirement: Automatic publication from main

GitHub Actions SHALL build and verify the preview for every push to main,
including every merge regardless of changed paths. Only verified preview
output from main SHALL be published to GitHub Pages. Deployment permissions
SHALL be confined to deployment. A stale run SHALL NOT replace a newer release.

#### Scenario: Merge without frontend edits
- **WHEN** a documentation-only change merges into main and verification succeeds
- **THEN** Actions publishes the tested static preview for that revision and reports its Pages URL

#### Scenario: Untrusted or unsuccessful build
- **WHEN** a workflow runs on a pull request or a required build or test fails
- **THEN** it cannot deploy and the existing public site remains unchanged

#### Scenario: Closely spaced merges
- **WHEN** two pushes to main arrive while a publication is in progress
- **THEN** both revisions receive verification and successful deployments are serialized
- **AND** rerunning an older revision cannot roll back the latest published site

### Requirement: Verify the deployed site

Each deployment SHALL be checked against its actual public URL in a browser
without backend stubs. The check SHALL identify the expected revision and
surface deployment or verification failures.

#### Scenario: Public preview is usable
- **WHEN** the deployed URL serves the expected revision
- **THEN** a fresh browser can open Home, navigate, reload a report directly and change theme and locale with no missing assets, runtime errors or backend requests

#### Scenario: Deployment is stale or broken
- **WHEN** the public URL remains unreachable, serves another revision, loses an asset or fails a required interaction after bounded retries
- **THEN** the workflow reports failure with the affected URL and expected revision

### Requirement: Interactive report analysis cases

UI Preview SHALL expose the shared report matrix, scenario table and
filters using selectable, deterministic synthetic reports. It SHALL
retain existing case links and cover mixed outcomes, sparse and ambiguous
gates, no gates and no scenarios. Reviewers SHALL be able to reach and
reset a zero-match state using the product controls in both languages and
themes without contacting a backend.

#### Scenario: Compare gates on an existing link
- **WHEN** a reviewer opens the published incomplete report link directly
- **THEN** the preview notice and case selection remain visible and REL-001 shows vet DETECTED and unit TIMEOUT
- **AND** choosing unit and DETECTED shows just REL-001 while the overview still includes REL-002

#### Scenario: Exercise sparse and empty cases
- **WHEN** the reviewer selects the partial cancellation case and then the additional analysis cases
- **THEN** the cancelled scenario retains CANCELLED and its recorded vet run has no supplied verdict
- **AND** the additional cases demonstrate missing and repeated gate runs, a report with scenarios but no gates and a retained report with no scenarios
- **AND** baseline failure and unavailable reports continue to omit analysis

#### Scenario: Recover from conflicting filters
- **WHEN** the reviewer chooses DETECTED and QLT in the multi-category case
- **THEN** both views show no matches and reset restores REL-001 and QLT-001
- **AND** switching locale or theme while filtered preserves the active selection

#### Scenario: Change case with filters active
- **WHEN** a reviewer filters one case, selects a different report and reloads its direct link
- **THEN** the new report starts unfiltered on selection and reload with its own rows and a matching case selector
- **AND** the review requires only the static preview assets and leaves no filter or report data in storage or the URL beyond the case location
