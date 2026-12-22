# web-report-overview Specification

## Purpose

Let a reviewer understand the scope, outcomes and limitations of one
assessment before inspecting individual scenarios.

## Requirements

### Requirement: Read an existing assessment in Online Assessment

Report SHALL open within Online Assessment using an existing session.
The view SHALL identify loading, pending, unavailable and ready states
distinctly. It SHALL read a report only when the assessment declares one
available. Opening a report SHALL NOT start a session or assessment.

#### Scenario: Open a retained report
- **WHEN** a user opens an available assessment report in its owning session
- **THEN** Online Assessment is current among exactly two primary destinations
- **AND** loading gives way to that report with its own fixed result date and time zone labeled Available until or Доступен до, with no countdown or session wording

#### Scenario: No report requested
- **WHEN** a user opens Home, the empty Online Assessment section or a malformed report location
- **THEN** the shell issues no API request and never echoes malformed input

#### Scenario: Report is pending or unavailable
- **WHEN** status indicates pending or unavailable
- **THEN** the corresponding explanation appears without fetching a report or displaying metrics
- **AND** a report read returning REPORT_PENDING or REPORT_UNAVAILABLE yields the corresponding explanation too

#### Scenario: Reload with another run in the same browser
- **WHEN** an earlier report is opened after setup expiry and a later report is also retained
- **THEN** the earlier report uses its own terminal deadline independently of the later report and the setup timestamp

### Requirement: Assessment identity and scope

The overview SHALL identify the assessment, terminal state, schema, engine
and catalog versions, duration with units, assessed revision, target ID,
language, path, supplied target facts, profile and reported scenario count.
It SHALL preserve technical values independently of UI preferences.

#### Scenario: Resolved revision and target
- **WHEN** a report includes a full revision, a nested target and separate declared and verified toolchain facts
- **THEN** the entire revision and target path are readable and the facts remain separately labeled
- **AND** the reported profile, count, versions and elapsed time belong to the same assessment

#### Scenario: Sparse target information
- **WHEN** a report supplies an unfamiliar language identifier, no metadata and an empty revision
- **THEN** the identifier remains intact and no toolchain version or revision is invented

### Requirement: Baseline outcomes

The overview SHALL present baseline gate names, success, blocking, timeout
when supplied and exit codes separately from mutation outcomes. It SHALL
preserve baseline failure even without a retained report. An exit code,
gate failure or blocking flag alone SHALL NOT count as defect detection.

#### Scenario: Stopped before mutation
- **WHEN** a BASELINE_FAILED assessment supplies a failed gate and no retained report
- **THEN** the view shows the terminal state, individual baseline results and why scenarios did not run
- **AND** no scenario effectiveness or escape results appear, even if a BASELINE_FAILED document is supplied instead

#### Scenario: Baseline facts stay independent
- **WHEN** a baseline gate has a nonzero exit code with successful true and blocking false
- **THEN** the view preserves all three values without assigning a scenario verdict

#### Scenario: Missing baseline outcomes
- **WHEN** an interrupted assessment has an empty baseline
- **THEN** the view reports no recorded baseline outcomes without claiming a pass

### Requirement: Supplied metrics and categories

The overview SHALL show evaluated, applicable and individual counts for
BLOCKED, DETECTED, MISSED, NOT_APPLICABLE, INVALID, INCONCLUSIVE, ERROR,
TIMEOUT and CANCELLED alongside detection, prevention, miss and escape
rates and scenario coverage. It SHALL apply the same rules to each
supplied category. It SHALL NOT compute metrics, aggregate scenarios,
infer applicability or assign a maturity score. It SHALL explain the
limits of command blocking and catalog coverage.

#### Scenario: Default synthetic report
- **WHEN** the report supplies two evaluated and applicable scenarios, one DETECTED, one MISSED and zero BLOCKED
- **AND** the respective detection, prevention, miss, escape and coverage ratios are 0.5, 0, 0.5, 1 and 1
- **THEN** the counts and rates of 50%, 0%, 50%, 100% and 100% are visible together
- **AND** the guidance rules out interpreting blocking as proof of merge or deployment prevention or coverage as proof of security

#### Scenario: Valid zero and unavailable rate
- **WHEN** a retained CANCELLED report has zero evaluated, one applicable, one cancelled, unavailable effectiveness rates and available coverage of zero
- **THEN** effectiveness rates show N/A regardless of placeholder values and coverage shows 0% alongside the counts
- **AND** no missing scenario is filled in as a miss

#### Scenario: Distinct category summaries
- **WHEN** two category summaries have different counts and rates including an unavailable rate
- **THEN** each category shows its own supplied values and availability independently of the overall metrics

#### Scenario: Category summary omitted or empty
- **WHEN** category summaries are absent despite scenarios having category identifiers
- **THEN** the overview indicates unavailable summaries without reconstructing rows
- **AND** an explicitly empty list instead indicates no category entries

### Requirement: Independent completeness indicators

The overview SHALL distinguish explicit incomplete, explicit complete and
unspecified report completeness. It SHALL identify explicitly incomplete
scenarios with their supplied verdicts. It SHALL NOT infer completeness
from state, coverage, gate data or missing flags.

#### Scenario: Confirmed result with incomplete checks
- **WHEN** a COMPLETED report has 100% coverage, incomplete true and an explicitly incomplete DETECTED scenario
- **THEN** the state, coverage, report warning, scenario ID, DETECTED and scenario warning remain visible together
- **AND** the scenario warning remains visible even outside the high and critical summary

#### Scenario: Omitted flags
- **WHEN** a retained interrupted report omits both completeness flags
- **THEN** its terminal state and available results remain visible with report completeness unknown
- **AND** no scenario receives an inferred flag

#### Scenario: Explicit complete result
- **WHEN** the report supplies incomplete false
- **THEN** the overview distinguishes that explicit result from unknown completeness

### Requirement: High and critical escapes

The overview SHALL show the supplied high and critical evaluated count,
escape rate and listed IDs. It SHALL distinguish MISSED from DETECTED
using the corresponding scenario severity, verdict and supplied incomplete
indicator. It SHALL NOT decide membership or calculate the rate.

#### Scenario: Two kinds of escape
- **WHEN** the summary lists a high DETECTED scenario with incomplete checks and a critical MISSED scenario in a different order from the report scenarios
- **THEN** each ID shows its own severity and verdict, only the flagged result shows incomplete and the critical miss is separately identifiable

#### Scenario: Summary absent or empty
- **WHEN** the summary is omitted
- **THEN** the overview indicates unavailable data even if high severity scenarios exist
- **AND** a supplied empty list instead shows no listed escapes with the supplied evaluated count and either N/A or the available rate

#### Scenario: Unresolved reference
- **WHEN** a listed ID has no unique scenario match
- **THEN** the ID remains visible with details unavailable and no invented severity or outcome

### Requirement: Safe session-bound display

The view SHALL discard protected data on known access loss, expiry or
departure. It SHALL reject mismatched or invalid responses, render supplied
labels as literal text and keep report data out of persistent application
storage, logs and error messages.

#### Scenario: Expiry or lost access
- **WHEN** the displayed deadline passes or a protected read returns 401
- **THEN** protected content disappears and localized guidance explains that the result is no longer available without referring to sessions without automatic bootstrap
- **AND** an outstanding response cannot restore that content

#### Scenario: Assessment changes while loading
- **WHEN** a user opens another report before the previous read finishes
- **THEN** only the current assessment can contribute data or errors to the view

#### Scenario: Missing or foreign assessment
- **WHEN** the session requests an unknown or foreign assessment
- **THEN** both produce the same localized missing result without disclosing assessment details

#### Scenario: Unsafe or failed read
- **WHEN** a response has a different assessment ID or terminal state, violates the schema, exposes an unexpected error body or fails in transit
- **THEN** a safe localized error replaces the loading state without prior data, payload text or raw exceptions

#### Scenario: Untrusted technical label
- **WHEN** a gate name contains markup-like characters
- **THEN** they render literally without creating elements or requests
- **AND** no report payload, raw diagnostic, gate argument or log is persisted or logged

### Requirement: Accessible bilingual overview

The overview SHALL support English and Russian in both themes with the
shell's keyboard, contrast and focus behavior. It SHALL present outcomes
using visible text and non-color cues, with accessible names and localized
feedback. It SHALL remain readable from 320 CSS pixels.

#### Scenario: Change preferences in place
- **WHEN** a keyboard user changes language and theme while viewing a report
- **THEN** labels and accessible names update while focus, report identity, identifiers, verdicts and numeric meaning are preserved without another read

#### Scenario: Narrow layout
- **WHEN** the report is viewed in Russian at 320 CSS pixels with long identifiers
- **THEN** the user can read every value with its label without clipping, overlap or horizontal page scrolling
- **AND** keyboard focus remains visible and outcomes can be distinguished without color

### Requirement: Shared report context

For schema 2 the Web report SHALL identify the reported project, source
kind, root or nested target, environment, limitations and effective
configuration. It SHALL preserve the distinction between the ordered
selection and actual results and expose cleanup failure independently.

#### Scenario: Assessed repository
- **WHEN** a schema 2 report describes the root with an empty target path
- **THEN** the view identifies the root and displays the actual revision, project name, kind, execution environment and supplied limitations
- **AND** the user can inspect effective filters, limits, ordered scenario inventory with applicability and safe gate policies without command arguments

#### Scenario: Partial result or cleanup error
- **WHEN** some selected scenarios have no result or cleanup failed
- **THEN** no result or measurement is invented for unstarted work
- **AND** an explicit cleanup failure remains visible regardless of the scenario verdicts

#### Scenario: Safe compatibility
- **WHEN** a user switches language, theme or viewport or reads a version 1 document
- **THEN** technical values stay intact, missing facts are not inferred and the controls remain keyboard accessible from 320 CSS pixels

### Requirement: Observed demand in Overview
Online and imported Report Overview SHALL show both observed peaks with accessible localized units and coverage, explaining shared RSS and the possibility of missed spikes.

#### Scenario: Different coverage
- **WHEN** memory has gaps and disk has a valid zero
- **THEN** the memory peak is labeled partial and disk shows zero independently of assessment completeness

#### Scenario: No data
- **WHEN** an older report lacks measurements or a metric was never observed
- **THEN** Overview indicates unavailability without implying zero

### Requirement: Observed disk peak disclosure
Online and imported Overview SHALL keep the summary compact and provide keyboard-accessible EN/RU details at the observed total disk peak in both themes from 320 CSS pixels.

#### Scenario: Explain a sampled peak
- **WHEN** the reader opens details for a partial peak
- **THEN** all seven categories show accessible exact bytes with the peak context, coverage and explanation of other

#### Scenario: Missing versus zero
- **WHEN** one report has only a peak total and another includes all-zero details
- **THEN** the first preserves its total with details unavailable and the second displays measured zeros
