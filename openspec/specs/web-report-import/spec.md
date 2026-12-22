# web-report-import Specification

## Purpose

Let reviewers inspect a saved GateProof JSON report privately in the
browser with the same analysis tools used for online results.

## Requirements

### Requirement: Open a single local file

The import view SHALL explain that one saved GateProof JSON file is read
locally, stays in memory and must be reopened after leaving or refreshing.
It SHALL offer a keyboard-accessible file picker and a visible drop area
with equivalent validation. File names, extensions and MIME types SHALL
NOT determine validity.

#### Scenario: Use either input
- **WHEN** the reviewer selects a valid report or drops the same file with an empty MIME type
- **THEN** both paths announce progress and open the same clearly labeled local report
- **AND** the browser stays in the application without navigating to the dropped file

#### Scenario: Reject an ambiguous drop
- **WHEN** the reviewer drops multiple files, a directory, text or a URL
- **THEN** the view requests one file without opening any item or following a link

#### Scenario: Cancel, retry or replace
- **WHEN** the reviewer cancels the picker
- **THEN** the previous state remains unchanged without an error
- **WHEN** the reviewer submits another input, including the same file again
- **THEN** previous results, filters, details and errors clear before validation
- **AND** only the latest attempt can publish a result or error, even if earlier work finishes later

### Requirement: Read supported saved reports

The reader SHALL accept the public saved CLI and Web JSON forms for
schemas 1 and 2, including JSON downloaded from a standalone HTML report.
It SHALL preserve the version, recorded facts, order and availability.
The recorded output format SHALL NOT select a different parser.

#### Scenario: Inspect a saved CLI report
- **WHEN** a valid schema 2 file records a non-UUID assessment ID, a timeout of 10800000000000001 ns, an output limit of 9223372036854775807 and a minimum of 79.95000000000000001 percent
- **THEN** identity, limits and threshold remain exact and the recorded decision and reason appear without a new comparison

#### Scenario: Reopen a Web or HTML download
- **WHEN** the reviewer opens a Web JSON download or JSON saved from standalone CLI or Web HTML, including schema 2 with selection.format equal to html
- **THEN** the local view shows the supplied document even after the original online result expires
- **AND** selecting the HTML page itself or declaring html in schema 1 fails safely

#### Scenario: Preserve legacy facts without exposing private fields
- **WHEN** a schema 1 CLI report lacks gate verdicts, attribution, completeness and grouped summaries
- **THEN** those facts remain unavailable, while supplied verdicts, counts, locations and recommendations remain inspectable
- **AND** private metadata, executable directories, free-form errors, validation messages and legacy evidence rule, source and message content stay hidden

#### Scenario: Preserve Web extensions to schema 1
- **WHEN** a Web schema 1 download supplies gate verdicts, attribution, completeness, categories or high and critical summaries
- **THEN** the view preserves those explicit facts under schema 1 with the same legacy privacy rules

### Requirement: Validate before display

The reader SHALL accept at most 64 MiB of valid UTF-8 containing exactly
one JSON object. It SHALL limit nesting and rendering work, reject
duplicate keys after decoding escapes, and check the entire document
against its declared version before showing any report content. It SHALL
reject invalid types, missing required fields, unknown fields, unsupported
states or verdicts, invalid numeric values and unsafe public data.

#### Scenario: Reject malformed input
- **WHEN** the input is empty, truncated, invalid UTF-8, concatenated, wrapped in an array, too deeply nested or repeats a nested key using an escape
- **THEN** the reader rejects it without showing a partial report or falling back to another reader

#### Scenario: Reject a damaged or unsupported report
- **WHEN** a file declares an unknown version, lacks required data, includes raw command arguments, claims an invalid verdict, overflows a limit or supplies an out-of-range rate that rounds to one
- **THEN** the reader rejects the whole file without guessing a compatible schema
- **AND** the same applies to schema 2 evidence attributed to a missing gate or a gate with only a timeout

#### Scenario: Bound file and display work
- **WHEN** a file exceeds 64 MiB by one byte
- **THEN** it is rejected before reading its contents and the size limit is explained
- **WHEN** an otherwise valid file is exactly 64 MiB including trailing JSON whitespace
- **THEN** the size check permits it
- **WHEN** a sparse report would exceed the display budget through its cell count or repeated gate labels
- **THEN** the view explains the display limit without constructing the matrix or silently truncating it

#### Scenario: Recover without leaking input
- **WHEN** a read fails or the input exceeds a limit, contains malformed JSON, uses an unsupported version or violates the report contract
- **THEN** an accessible localized message distinguishes the cause and explains how to retry with a supported JSON file
- **AND** no file name, path, supplied value, key, parser diagnostic or stack trace appears in the message or logs
- **AND** a subsequent valid selection works without a reload

### Requirement: Inspect recorded results with Web Report

The local view SHALL reuse Web Report scope, configuration, baseline,
metrics, categories, high and critical escapes, limitations, matrix,
scenario table, filters and details where available. It SHALL NOT
recompute metrics, outcomes, evidence, completeness or recommendations
from the file, current catalog or filter selection.

#### Scenario: Filter and inspect an incomplete detection
- **WHEN** a reviewer combines status, category, severity and gate filters to select an incomplete DETECTED row with a timed-out gate
- **THEN** the matrix shows the chosen gate and the table retains the recorded verdict and warning
- **AND** details show all recorded runs, the finding attributed to the detecting gate and the localized recommendation
- **AND** zero matches clear hidden details, reset restores the rows and whole-report summaries never change

#### Scenario: Inspect an interrupted run
- **WHEN** a CANCELLED, TIMEOUT or FAILED report retains a subset of selected scenarios, including a gap in inventory order
- **THEN** only recorded rows appear in report order with the terminal cause, supplied partial counts and incomplete indicators
- **AND** a missing run stays distinct from a run without a verdict, an unavailable rate stays N/A and an available zero stays zero

#### Scenario: Distinguish partial counts from missing data
- **WHEN** schema 2 supplies a partial count of one overall, zero for one category and no partial count for another
- **THEN** the view shows one and zero in their respective summaries without assigning a count to the other category

#### Scenario: Stop before analysis
- **WHEN** a BASELINE_FAILED report is opened
- **THEN** baseline outcomes and the stop explanation appear without effectiveness results or scenario analysis
- **WHEN** a preparation failure has no baseline runs or scenario rows
- **THEN** the view explains the missing results without filters or an inferred pass or miss

### Requirement: Isolate local content and lifetime

Import SHALL work with the static application alone. No import action
SHALL transmit file data or metadata, contact an API, start an assessment,
resolve references or execute supplied content. The application SHALL
keep the file, report and interaction state out of URLs, history state,
logs, telemetry and persistent or session storage. Only existing UI
preferences MAY persist.

#### Scenario: Treat supplied text as inert
- **WHEN** a valid report contains markup, script fragments, URLs or command-like text in display fields
- **THEN** the view renders them as text without active links, resource loads, file access or execution
- **AND** with networking and browser storage denied after the import page loads, the first drop, retry, filtering, inspection and close all work

#### Scenario: Keep local and hosted identities separate
- **WHEN** a local assessment ID matches a demo or protected report
- **THEN** the local view has no demo label, hosted deadline, download actions or link derived from that ID
- **AND** navigating to the demo shows only the fixed example and opening a protected link still requires fresh authorization
- **AND** late reads or downloads from either context cannot affect the other

#### Scenario: Forget the document
- **WHEN** the reviewer closes the file, leaves the view, reloads or returns through browser history including a restored page
- **THEN** no imported data, selection, filters or pending result reappear
- **AND** reopening the import location with a supplied ID, URL or stored payload still requires an explicit file choice

### Requirement: Accessible bilingual import

The entire flow SHALL use EN/RU, both themes and the shared keyboard and
responsive behavior from 320 CSS pixels. The file SHALL NOT override UI
preferences.

#### Scenario: Review with a keyboard on a narrow screen
- **WHEN** the reviewer opens a file, recovers from an error, inspects details and closes the report by keyboard at 320 CSS pixels
- **THEN** named controls, visible focus, announced feedback and readable text remain available without a focus trap, page overflow or color-only cues
- **AND** close returns focus to the file choice

#### Scenario: Change preferences while inspecting
- **WHEN** the reviewer switches language or theme with filters and details open
- **THEN** labels, accessible names and localized content update in place while focus, technical values, filters and the expanded row remain stable

### Requirement: Local resource validation
The browser SHALL validate the shared schema 2 resource extension locally and preserve exact values and coverage without uploading or recomputing them.

#### Scenario: Offline round trip
- **WHEN** the reviewer opens JSON saved from CLI, Web or standalone HTML
- **THEN** Overview agrees with the recorded peaks and gaps and legacy reports still open

#### Scenario: Invalid extension
- **WHEN** the file contains an unsafe byte value, contradictory coverage or additional resource metadata
- **THEN** import rejects it locally and allows retry without stale values

### Requirement: Local peak breakdown checks
Browser import SHALL validate peak details locally under the shared report contract without uploading or recomputing them.

#### Scenario: Valid import
- **WHEN** a schema 2 file contains a partial disk peak and valid details
- **THEN** exact values and coverage reach Overview

#### Scenario: Invalid import
- **WHEN** a breakdown contains duplicate, missing or unknown keys, null, negative, fractional or unsafe counts, an absent peak or a sum mismatch
- **THEN** import rejects the file locally and permits retry with a valid legacy report
