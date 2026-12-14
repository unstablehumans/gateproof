## ADDED Requirements

### Requirement: Standalone Web Report presentation

An HTML scan SHALL deliver a single file that opens and reloads locally
offline. The report body SHALL match Web Report for the same public
schema 2 data, language, theme, viewport and interaction state. It SHALL
preserve the recorded assessment, ordering, unknowns, completeness,
limitations and any threshold decision without recalculating outcomes.
The header SHALL identify a local report without a demo label, session
expiry or online navigation.

#### Scenario: Compare the same assessment

- **WHEN** a reviewer opens the same completed report in Web and in the exported file
- **THEN** the layout, typography, colors, status, scope, baseline, settings, global and category metrics, severe escapes, matrix and scenario table agree
- **AND** corresponding rows expose the same per-gate outcomes, attributed evidence, validation and localized recommendations

#### Scenario: Filter and inspect

- **WHEN** the reviewer combines status, category, severity and gate filters, expands a matching row and clears the filters
- **THEN** table, matrix, detail selection and reset follow Web behavior without changing the assessment totals or losing original row order

#### Scenario: Local preferences and accessibility

- **WHEN** the reviewer opens a Russian scan at 320 CSS pixels and switches language and theme with the keyboard
- **THEN** the initial language is Russian and EN/RU labels and both themes work with visible focus, readable contrast and no page-level horizontal scrolling
- **AND** filters, open details and canonical technical values survive the switches and statuses remain distinguishable without color

#### Scenario: Incomplete results

- **WHEN** a report contains missing runs, unavailable ratios, cleanup failure or interrupted scenarios
- **THEN** the file preserves the warnings, missing cells, N/A values and recorded outcomes without inventing verdicts

#### Scenario: Failed baseline

- **WHEN** a BASELINE_FAILED report is opened
- **THEN** the baseline and stop reason remain visible and scenario effectiveness, filters and analysis are absent

### Requirement: Local JSON download

The HTML report SHALL let the user save the full original public JSON
offline. The saved reader SHALL accept `html` as the recorded format in
otherwise valid schema 2 reports. Schema 1 and other validation rules
SHALL remain unchanged.

#### Scenario: Recover the report after filtering

- **WHEN** a user filters down to one row, changes locale and downloads JSON from HTML
- **THEN** the document retains the original ID, html format, locale, all rows, evidence and exact threshold value without UI state
- **AND** `gateproof report FILE` reads the JSON offline and exits 0 even for a recorded failed assessment

#### Scenario: Invalid format metadata

- **WHEN** a saved schema 1 report declares html or a schema 2 report declares an unknown format
- **THEN** the reader rejects it with empty stdout and a safe diagnostic

### Requirement: Safe self-contained HTML

The file SHALL contain only trusted viewer resources and the safe public
report projection. All report strings SHALL remain inert. Opening,
reloading, interacting and saving JSON SHALL require no adjacent assets,
service, network requests, credentials or persistent browser storage.
The local viewer SHALL NOT provide an alternative access path to hosted
reports.

#### Scenario: Move and reload

- **WHEN** the file alone is moved to an empty directory and opened and reloaded via a file URL with networking and storage unavailable
- **THEN** the full report, filters, themes, languages, details and download work without external requests or browser errors

#### Scenario: Untrusted text and private data

- **WHEN** public names contain closing script tags, markup, quotes, URLs and Unicode and private arguments and raw logs contain synthetic markers
- **THEN** names display literally without creating executable content, links, extra elements or requests
- **AND** the private markers are absent from the HTML source, decoded data, displayed report and download

#### Scenario: Unreadable embedded data

- **WHEN** the viewer loads but its report data is missing or malformed
- **THEN** a safe localized message replaces results and download without exposing raw data or attempting a remote read
