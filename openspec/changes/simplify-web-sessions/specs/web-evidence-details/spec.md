## MODIFIED Requirements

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

## ADDED Requirements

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
