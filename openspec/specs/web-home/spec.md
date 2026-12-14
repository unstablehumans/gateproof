# web-home Specification

## Purpose

Help visitors understand how GateProof evaluates existing quality gates,
inspect a public Demo Report and enter Online Assessment.

## Requirements

### Requirement: Explain the purpose and method on Home

Home SHALL identify GateProof and explain how a team can learn which
known defects its existing quality gates detect, block or miss. It SHALL
describe deterministic injection into a temporary copy, the baseline
prerequisite, independent gate runs, evidence and recommendations. It
SHALL preserve the verdict key and explain limits on interpretation.

#### Scenario: Understand the question before choosing an action
- **WHEN** a visitor opens Home on a static host
- **THEN** GateProof appears in the browser title and the main level-one heading
- **AND** the visitor can learn that a passing project check alone does not establish which defects that check would catch
- **AND** the page describes evaluating the team's existing checks without modifying the original project or replacing those checks

#### Scenario: Follow the method
- **WHEN** a visitor reads how GateProof assesses a project
- **THEN** the explanation starts with the original baseline and says that a failed baseline stops assessment before injecting defects
- **AND** each scenario starts from a clean copy with one known, validated defect and the configured gates run independently
- **AND** matching evidence supports detection and the report supplies findings and recommendations

#### Scenario: Interpret the verdict key
- **WHEN** a visitor compares BLOCKED, DETECTED and MISSED
- **THEN** the key distinguishes evidence with a confirmed blocking result, detection without confirmed blocking and a reliable miss
- **AND** a failure or timeout alone establishes neither detection nor a miss
- **AND** the page explains that blocking criteria do not prove merge prevention and scenario coverage does not prove project security

### Requirement: Choose an assessment or a demonstration

Home SHALL offer distinct, directly actionable choices to enter Online
Assessment and view a clearly labeled Demo Report. Home and Online
Assessment SHALL remain the only primary destinations. Both choices
SHALL work with only static assets and without starting any operation
on a project.

#### Scenario: Enter Online Assessment
- **WHEN** a visitor activates the assessment action on Home
- **THEN** Online Assessment is current and presents its existing empty entry with access to project setup
- **AND** navigation supplies no repository, configuration or selection and issues no API requests

#### Scenario: Open and revisit the demo
- **WHEN** a visitor activates the demo action, follows its direct link or reloads it
- **THEN** Online Assessment is current and the main heading identifies a Demo Report
- **AND** visible text explains that the example is fictional and no assessment ran
- **AND** the visitor can return to Home or enter Online Assessment through the normal navigation

#### Scenario: Navigate through history
- **WHEN** a visitor follows Home to the demo and uses Back and Forward
- **THEN** the current navigation indicator and visible content agree at each step
- **AND** the demo label remains clear on every visit

### Requirement: Inspect a fixed public example

The Demo Report SHALL use the regular overview, scenario analysis and
evidence views with one self-contained example. It SHALL show supplied
scope, baseline, metrics, category and escape summaries, completeness,
verdicts, findings and recommendations. The client SHALL NOT compute
business metrics, verdicts or evidence of detection.

#### Scenario: Compare a detection and a miss
- **WHEN** the visitor examines the demo
- **THEN** the matrix and scenario table show a confirmed DETECTED result with incomplete checks and a separate MISSED scenario
- **AND** a gate timeout stays distinct from the gate with matching evidence
- **AND** the incomplete warning remains visible alongside the supplied rates and counts

#### Scenario: Inspect evidence under a gate filter
- **WHEN** the visitor filters to DETECTED and the timed-out gate and opens the retained row
- **THEN** the matrix shows the filtered gate while details include both runs, the finding attributed to the detecting gate and the localized recommendation
- **AND** the expanded details visibly identify the example as a demo and the whole-report summaries remain unchanged

#### Scenario: Recover from an empty filter result
- **WHEN** the visitor combines filters with no matches
- **THEN** the shared empty state offers filter reset and no stale details
- **AND** resetting restores both scenarios without requesting data

### Requirement: Separate public content from protected reports

Home and the demo SHALL require only local static assets. They SHALL
NOT read or change sessions, load a user report, simulate API responses,
start assessments or contact external services. The demo SHALL NOT
expose a session deadline, download or a link into a protected report.
The application SHALL persist only existing UI preferences.

#### Scenario: Open the demo with untrusted input
- **WHEN** a visitor supplies a report ID, repository or payload in query parameters or storage while opening the demo
- **THEN** only the fixed example appears without echoing the input
- **AND** no access deadline, JSON action, session request or file is produced

#### Scenario: Open a protected location
- **WHEN** a visitor without access opens a well-formed protected report link, including one using the example's identifier
- **THEN** the existing session and authorization rules apply and the result is the corresponding session or missing state
- **AND** neither the demo nor a cached report appears as a fallback

#### Scenario: Reject an unsupported location
- **WHEN** a visitor opens an unrecognized demo subpath or a malformed assessment report link
- **THEN** the application recovers to Home without displaying the supplied input, contacting an API or opening the demo

#### Scenario: Change report contexts
- **WHEN** a visitor leaves an authorized report for the demo during a protected read or download
- **THEN** the demo contains no protected content, previous filter state or download feedback
- **AND** late responses cannot alter the demo or deliver a file
- **AND** revisiting the assessment report requires fresh authorized reads and restores its own deadline and download rules

### Requirement: Accessible bilingual Home and demo

Home and the demo SHALL use the shared design system, localized EN/RU
content, keyboard navigation and both themes from 320 CSS pixels.
Technical identifiers and verdicts SHALL keep their canonical values.

#### Scenario: Operate the public views by keyboard
- **WHEN** a keyboard user skips to main, selects a Home action and navigates to the demo
- **THEN** the destination has a visible focus target, a descriptive heading and named, keyboard-operable controls
- **AND** the user can filter, expand and collapse details and return to Home without a focus trap

#### Scenario: Switch preferences in context
- **WHEN** a visitor changes language or theme on Home or in a filtered demo with details open
- **THEN** content, accessible names, document language and presentation follow the preferences in place
- **AND** the current destination, active filters, expanded row, technical values and focus on the initiating preference control are preserved

#### Scenario: Read on a narrow screen
- **WHEN** either view is used at 320 CSS pixels in either language and theme
- **THEN** all actions, explanations, labels and report values remain readable without clipping, overlap or horizontal page scrolling
- **AND** statuses include text and non-color cues and focus remains visible

### Requirement: Enter local report import from Home

Home SHALL offer a distinct localized action to open a saved JSON report
alongside the demo and assessment actions. It SHALL lead to an empty
local import view within Online Assessment using static assets alone.
Home and Online Assessment SHALL remain the only primary destinations.

#### Scenario: Start from a static site
- **WHEN** a visitor activates the local report action on Home by keyboard
- **THEN** Online Assessment is current and focus moves to main content with a descriptive heading and the file controls
- **AND** no report, project, session or assessment is requested

#### Scenario: Return to the existing choices
- **WHEN** a visitor goes back to Home after inspecting a file
- **THEN** the original assessment action still opens empty setup and the demo action still opens the labeled fixed example
- **AND** neither action inherits any file information
