# web-evidence-details Specification

## Purpose

Help reviewers inspect each scenario’s gate runs, findings and recommendations
and download the complete report while their session permits access.

## Requirements

### Requirement: Inspect one reported scenario

Online Assessment SHALL let a reviewer open and close details for each
visible scenario in the current analysis, including retained partial
results. Details SHALL preserve the row identity, version, verdict and
explicit incomplete warning. They SHALL use the entire selected scenario
without changing filters, overview or matrix results.

#### Scenario: Inspect a filtered detection
- **WHEN** a reviewer filters the default report to DETECTED and unit and opens REL-001
- **THEN** the details identify the incomplete DETECTED scenario and show both vet and unit
- **AND** the matrix still shows only unit and closing the details leaves the filters and overview intact

#### Scenario: Disambiguate repeated IDs
- **WHEN** two entries share an ID and version but have different runs, evidence and recommendations
- **THEN** opening the second row shows only its own details and original row number
- **AND** filtering it out removes those details and resetting filters does not reopen them on another row

#### Scenario: No inspectable rows
- **WHEN** an assessment has no validated report, baseline failed with or without a report, no scenarios were retained or no row matches
- **THEN** no scenario detail controls or previous details appear

### Requirement: Individual gate results

Details SHALL present each recorded scenario gate run in report order,
including repeated names. Each run SHALL identify its name, executable,
exit code, duration with units, success, blocking, finding count, available
version, timeout and termination facts and whether an error was reported.
Only an explicit gate verdict SHALL supply a gate outcome. The client
SHALL NOT infer detection, blocking, completeness, applicability or metrics.

#### Scenario: Detection alongside execution failure
- **WHEN** vet succeeds with one finding and DETECTED while unit has exit code -1, a timeout and TIMEOUT
- **THEN** the view shows each set of facts with its own verdict and both supplied blocking flags
- **AND** the failure contributes no additional evidence

#### Scenario: Repeated gate and missing verdict
- **WHEN** two runs share a name and only the second supplies a verdict
- **THEN** both runs remain distinguishable in order, even while the matrix cell is ambiguous
- **AND** the first shows an unavailable verdict despite a nonzero exit, blocking flag or positive finding count

#### Scenario: Interrupted or absent runs
- **WHEN** a CANCELLED scenario has a run with no timeout flag or tool version
- **THEN** the view makes no assertion about that timeout or version
- **AND** an empty gate list instead explains that there were no recorded runs, independently of the baseline

### Requirement: Evidence attribution and recommendations

Details SHALL preserve every supplied scenario finding in order with its
file, line, rule, message, severity, source and supplied gate name. They
SHALL attribute a finding to an individual run only when its explicit
gate name matches exactly one run in the same scenario. They SHALL show
the supplied recommendation in the active locale independently of gate
or evidence availability.

#### Scenario: Identified finding
- **WHEN** the default REL-001 finding names vet and reports services/api/sample.go at line 4
- **THEN** the view associates the finding with vet and shows rule sample, severity high, source go-vet and the supplied message
- **AND** the English recommendation is “Check the returned error.”

#### Scenario: Unresolved attribution
- **WHEN** findings omit a gate name, name only a baseline gate, differ in case from a run or match two runs
- **THEN** all remain visible once at scenario level with supplied names preserved and missing, unmatched or ambiguous attribution explained
- **AND** source, position, executable, finding counts and other scenarios cannot establish attribution

#### Scenario: Sparse finding and empty evidence
- **WHEN** a finding has line 0, severity unknown and empty file or rule text
- **THEN** zero and unknown are preserved and missing text is identified without inventing a location or rule
- **AND** a separate scenario with no evidence explicitly says so and still shows its own recommendation without inferring a miss

### Requirement: Download the full authorized report

The report SHALL offer JSON for validated reports and standalone HTML
alongside it for schema 2, only before the result deadline. Each explicit download SHALL require a fresh
authorized report read. The saved or embedded JSON SHALL equal the displayed report
as a complete document, irrespective of filtering, open details, theme
or UI language. A snapshot alone SHALL NOT be downloadable.

#### Scenario: Legacy report
- **WHEN** a validated schema 1 report is open
- **THEN** JSON remains available and the viewer offers no incompatible HTML action

#### Scenario: Save while filtered
- **WHEN** a reviewer filters to one of two scenarios, switches to Russian and requests either format
- **THEN** the standalone or embedded JSON parses to the same versioned report with both scenarios, original order, both languages, baseline, settings, evidence, recommendations and unchanged metrics
- **AND** the file contains no UI state, session credentials, gate arguments or raw command output

#### Scenario: Retained document
- **WHEN** a partial CANCELLED or BASELINE_FAILED document is available
- **THEN** download preserves exactly the supplied data, including absent optional fields and unavailable rates
- **AND** a pending, unavailable, invalid, missing or expired report offers no download

#### Scenario: Concurrent activation
- **WHEN** a second download in either format is requested during a pending read
- **THEN** the reviewer receives progress feedback and at most one read and one file result from the pending action

### Requirement: Fail safely on access loss or a changed report

The view SHALL prevent both downloads on access loss, expiry, departure, an
invalid or changed response or any failure. It SHALL discard protected
data on known access loss, expiry or departure. It SHALL NOT save a cached
copy on failure, start a new session or deliver late results.
For the current download before expiry, HTTP 401 and 404 SHALL take
precedence over response format and body validation errors.

#### Scenario: Revoked or foreign access
- **WHEN** the current download returns 401 or 404, including with malformed JSON, an unexpected Content-Type or an invalid error structure
- **THEN** no file is offered and the overview, analysis, details and download action disappear
- **AND** 401 shows localized guidance about lost access without session terminology and 404 gives the same missing message for foreign and unknown assessments
- **AND** neither result offers a retry against the old document

#### Scenario: Interrupted request
- **WHEN** the deadline passes, the user leaves, the page is hidden for history restoration or the assessment changes during download
- **THEN** a late response, including 401 or 404, cannot save a file, restore prior content or alter the next report
- **AND** restoring the page requires fresh authorized reads

#### Scenario: Report no longer matches
- **WHEN** the new response is pending, unavailable, malformed, mismatched by ID or state, or differs only in evidence
- **THEN** no file is issued and safe localized feedback replaces stale results
- **AND** a change in JSON object key order alone does not count as a different document

#### Scenario: Read or download initiation fails
- **WHEN** a network failure, temporary service error or local download preparation failure occurs
- **THEN** a safe localized message permits an explicit retry while access remains valid
- **AND** no automatic retry, raw exception, response body or previous file is presented

### Requirement: Safe and accessible details and actions

The view SHALL support keyboard operation, visible focus, accessible
names and feedback, EN/RU and both themes from 320 CSS pixels. It SHALL
display supplied strings as literal text, preserve technical values and
distinguish outcomes independently of color. It SHALL keep protected
data and detail selections out of application storage, logs and navigation
URLs apart from the existing assessment ID.

#### Scenario: Keyboard and preferences
- **WHEN** a keyboard user opens details, switches language and theme and closes details
- **THEN** the disclosure state and initiating focus are understandable, preference changes preserve the open row and all controls remain reachable
- **AND** labels, recommendation and accessible names update in place without requests or changes to technical facts

#### Scenario: Narrow and hostile content
- **WHEN** paths, tools, evidence or recommendations include long values, markup, URLs or translation keys at 320 CSS pixels
- **THEN** labels and content remain readable without clipping, overlap or page-level horizontal scrolling
- **AND** supplied text creates no executable elements, links, requests or additional persistence

### Requirement: Live report acceptance

The production browser flow SHALL provide session-bound analysis and
full JSON and offline HTML export of real assessments. The original and
embedded JSON SHALL remain compatible with offline CLI reading.

#### Scenario: Inspect and download
- **WHEN** the owner opens and reloads a real report, filters results and inspects a scenario
- **THEN** assessment identity, baseline, metrics, category, matrix verdict, evidence attribution and localized recommendation agree with the shared document
- **AND** each fresh authorized download preserves the entire report independent of filters or locale and the CLI reads the JSON after the session ends

#### Scenario: Access boundaries
- **WHEN** another session opens the same URL or the owner session expires or ends
- **THEN** the service denies protected reads and the browser offers no protected data or download after known access loss
- **AND** a report already displayed clears on its deadline without requiring a reload

#### Scenario: Live bilingual accessibility
- **WHEN** a reviewer inspects the real report in EN and RU, both themes, mobile and desktop
- **THEN** report controls, evidence, technical values, focus and contrast remain usable with keyboard navigation

### Requirement: Portable Web report

The owner SHALL be able to save an authorized schema 2 report as one
self-contained HTML file with the existing offline viewer, filters,
evidence, both languages and themes and full JSON recovery. The UI
SHALL explain that saved files outlive online access. Report data SHALL
remain inert and SHALL NOT supply code, links or remote resources.

#### Scenario: Save and reopen
- **WHEN** an owner downloads a filtered partial report as HTML and opens the file offline after server cleanup
- **THEN** the file shows the full report with its original facts, locale and format metadata, without session UI, online actions or external requests
- **AND** JSON extracted offline matches the authorized public document regardless of view preferences

#### Scenario: Hostile values
- **WHEN** report text includes script end tags, template markers, substitution tokens, markup, Unicode or URLs
- **THEN** the file displays literal text without introducing code, links, requests, credentials, sensitive logs or storage

#### Scenario: No authorized document
- **WHEN** a demo is open or the fresh report read fails, changes or loses access during export
- **THEN** no HTML file or cached fallback is delivered
