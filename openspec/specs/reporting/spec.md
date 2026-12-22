# reporting Specification

## Purpose

The versioned assessment report shared by all interfaces: what one report
contains, how the terminal renders it, and how JSON serializes it.

## Requirements

### Requirement: Report identity

Each assessment report SHALL carry a unique assessment identifier and a report
schema version, alongside the engine and catalog versions used for the run.

#### Scenario: Unique assessment identity

- **WHEN** two assessments of the same project and configuration complete
- **THEN** their reports carry different assessment identifiers

#### Scenario: Versions are recorded

- **WHEN** a report is produced
- **THEN** it records the report schema version, the engine version and the catalog version

### Requirement: Report content

A report SHALL capture the assessed revision identity, the selected target's
language, path and toolchain facts, the effective profile and limits, the
baseline gate outcomes, each scenario's result with verdict, reason,
validation outcome, gate runs, evidence findings and recommendations, the
metrics, explicit completeness information and the run duration. Gate
arguments SHALL NOT appear in the report.

#### Scenario: Full result is captured

- **WHEN** a report is built from a completed assessment
- **THEN** it contains the baseline outcomes, every scenario with its verdict, gate runs, evidence findings, recommendations and the metrics

#### Scenario: Gate arguments are excluded

- **WHEN** a gate argument carries a synthetic secret value
- **THEN** the report contains no gate arguments and the value does not appear anywhere in the report

#### Scenario: Incompleteness is visible

- **WHEN** scenarios end inconclusive, invalid, erroneous, timed out or cancelled
- **THEN** the report lists those scenarios distinctly with their outcomes

#### Scenario: Target facts are captured

- **WHEN** the assessed target declares a Go version and the toolchain reports a verified version
- **THEN** the report records the target's language, path and both version facts distinguishably

### Requirement: Terminal rendering

The terminal rendering SHALL be human-readable in the active locale, with
statuses, verdicts and identifiers rendered locale-independently. Unblocked
high and critical severity scenarios SHALL be surfaced distinctly. Rates with
zero denominators SHALL render as N/A, and absolute counts SHALL accompany
every rate.

#### Scenario: Bilingual rendering

- **WHEN** the report is rendered with Russian selected
- **THEN** labels are Russian while verdicts such as BLOCKED and scenario identifiers remain unchanged

#### Scenario: High severity escapes are surfaced

- **WHEN** a high or critical severity scenario is detected or missed without blocking
- **THEN** the terminal report surfaces it distinctly from other outcomes

#### Scenario: Rates with zero denominators

- **WHEN** no scenario is evaluated
- **THEN** the effectiveness rates render as N/A rather than zero

### Requirement: JSON serialization

The report SHALL serialize to one JSON document that round-trips the model
without loss, with locale-independent contract values and no gate arguments.

#### Scenario: JSON round-trip

- **WHEN** a report is serialized to JSON and parsed back
- **THEN** the parsed report equals the original model

#### Scenario: Stable contract values

- **WHEN** the report is serialized with Russian selected
- **THEN** verdicts, statuses and identifiers remain in their canonical form

### Requirement: Shared report schema 2

New assessments SHALL emit schema 2 with existing report content plus safe
project identity and source kind, effective configuration and execution
environment, the ordered selection with versions and applicability,
attributed evidence, bilingual descriptions and recommendations, safe errors
and limitations. Unknown facts SHALL stay unavailable. Terminal and JSON
SHALL share this document.

#### Scenario: Effective settings
- **WHEN** a Git assessment overrides selection, locale and format and the host caps limits
- **THEN** the report records Git identity and actual SHA, selected target, effective filters, ordered scenario versions, capped settings and effective gates in execution order
- **AND** verified versions remain distinct from declared facts and unavailable versions

#### Scenario: Baseline failure
- **WHEN** baseline fails after preparation
- **THEN** the report records the selected inventory, failed baseline and incomplete state with no fabricated scenario outcomes

#### Scenario: Preparation failure
- **WHEN** a run ends before a target or tool version is known
- **THEN** the partial report retains its identity, terminal cause and known facts without implying successful preparation

### Requirement: Explicit matrix and summaries

The contract SHALL carry `scenarios[].gates[].verdict` for each recorded
scenario gate, `scenarios[].evidence[].gate_name` for every matched finding,
`scenarios[].incomplete`, report `incomplete`, `categories` with category
and metrics, and `high_critical` with escape `scenario_ids`, `evaluated` and
`escape_rate`. It SHALL expose the evaluator's values directly. A requested
threshold SHALL include its result and reason. Missing runs SHALL be
distinguishable from executed gates and baseline runs.

#### Scenario: Matrix is lossless
- **WHEN** a scenario contains one detecting gate and one timed out gate
- **THEN** JSON and terminal agree on both gate verdicts, the matched finding's exact gate, the scenario verdict and incomplete flags
- **AND** no baseline entry contributes a scenario verdict

#### Scenario: Coverage and CI
- **WHEN** a scan ends early with known applicable scenarios still pending
- **THEN** the document preserves their contribution to coverage and an unconfirmed requested threshold with the cause

### Requirement: Safe public projection

Reports, progress and diagnostics SHALL exclude raw arguments, patterns,
environment values, credentials, command streams, raw configuration and
untrusted free-form diagnostics. Evidence SHALL be evaluated before safe
projection. The projection SHALL preserve usable location and match
identity without publishing captured message bodies. Terminal output SHALL
neutralize embedded control sequences, including in saved data.

#### Scenario: Synthetic markers
- **WHEN** synthetic secrets appear in arguments, pattern text, environment, tool messages, validation diagnostics or arbitrary target metadata
- **THEN** no such value reaches terminal, JSON, progress or diagnostics and matching still uses the original internal findings

#### Scenario: Message match with unrelated rule
- **WHEN** a finding matches a catalog message predicate but its rule contains a synthetic secret and its source is an absolute host executable
- **THEN** public evidence identifies the matched predicate and gate without the arbitrary rule or host path

#### Scenario: Untrusted display text
- **WHEN** a gate name or saved description includes line breaks or terminal escapes
- **THEN** untrusted text cannot inject progress lines, terminal commands or extra rows

### Requirement: Complete terminal presentation

Terminal output SHALL localize identity, settings, versions, duration,
state, baseline, scenario details, validation, gate results, evidence,
recommendations, errors and completeness. It SHALL show a Scenario × Gate
matrix, global and category summaries, high and critical escapes and any
threshold decision. It SHALL explain the limits of command blocking and
catalog coverage.

#### Scenario: Interpretation
- **WHEN** the report shows complete coverage and all scenarios blocked
- **THEN** it still explains that command blocking does not prove merge or deployment enforcement and catalog coverage does not prove security

#### Scenario: Sparse matrix
- **WHEN** a report has two effective gates and scenarios with different recorded gate sets
- **THEN** rows follow recorded scenario order, columns follow effective gate order and a missing run is distinct from MISSED and from a missing verdict

#### Scenario: Bilingual summaries
- **WHEN** the same report is displayed in English and Russian
- **THEN** all six global rates have localized labels and absolute counts, unavailable ratios show N/A, and canonical identifiers, counts and verdicts agree
- **AND** both DETECTED and MISSED high or critical escapes show their own verdicts, evidence where available and localized guidance

### Requirement: Versioned saved reports

A schema 2 document SHALL round-trip without loss. A saved schema 1 report
SHALL remain readable with its original version and recorded outcomes.
Absent details SHALL stay unavailable. Readers SHALL bound input, validate
one supported document before rendering and reject invalid structures or
unsupported versions without echoing content. No reader SHALL execute
instructions, resolve file references or recompute judgments from saved data.

#### Scenario: Legacy report
- **WHEN** a schema 1 file lacks gate verdicts, attribution, completeness and grouped metrics
- **THEN** the reader preserves supplied results, marks missing details unavailable and never infers them from exits or the current catalog

#### Scenario: Unsafe legacy details
- **WHEN** a schema 1 report carries synthetic markers in unapproved metadata, executable directories, rule, source, validation and evidence messages
- **THEN** both formats suppress those private details while retaining the legacy verdicts and counts

#### Scenario: Private data outside the current contract
- **WHEN** a schema 2 document adds arguments, raw streams or fields outside the public schema
- **THEN** the reader rejects it before producing output

#### Scenario: Current report
- **WHEN** a schema 2 report with partial results is saved and rendered again as JSON
- **THEN** the parsed document retains all original data including assessment ID, counts, verdicts and rate availability

#### Scenario: Invalid saved input
- **WHEN** input is oversized, truncated, duplicated at a key, concatenated with another document, missing required data or has an unsupported version or verdict
- **THEN** reading fails before any output and diagnostics omit the supplied contents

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

### Requirement: Shared observed resource peaks
New CLI and Web schema 2 reports, including partial reports, SHALL carry resource_usage with memory and disk objects containing coverage and optional peak_bytes. Coverage SHALL be sampled for uninterrupted observations, partial for observed peaks with known gaps and unavailable only without a peak. Peaks SHALL be exact integers from 0 to 9007199254740991 inclusive.

#### Scenario: Size boundary
- **WHEN** only the extension would push an otherwise valid document beyond an existing size limit
- **THEN** the producer preserves the report by omitting the extension and the reader treats usage as unavailable

#### Scenario: Preserve observations
- **WHEN** a partial report with measured zero memory and a partial disk peak passes through saved JSON, CLI report rendering to JSON and standalone HTML with embedded JSON download
- **THEN** the same byte values and coverage survive without current values or history
- **AND** offline presentation identifies sampled peaks and gaps in both languages

#### Scenario: Strict readers
- **WHEN** a report contains a negative, fractional or unsafe peak, mismatched coverage, missing metric, duplicate or unknown field, or a schema 1 resource extension
- **THEN** saved report validation rejects it without relaxing existing validation

#### Scenario: Existing reports
- **WHEN** a valid schema 1 or earlier schema 2 report has no observations
- **THEN** it remains readable without synthesized peaks or changes to interactive CLI progress

### Requirement: Portable disk peak composition
Full and partial CLI and Web schema 2 reports SHALL preserve available disk peak_breakdown under the disk breakdown contract through JSON export, saved rendering, standalone HTML and embedded JSON download. Offline HTML SHALL offer compact EN/RU on-demand details at the observed total peak without network access.

#### Scenario: Round trip after cleanup
- **WHEN** disk use falls before a partial report is saved and rendered offline
- **THEN** each representation retains the exact first peak composition and coverage without current values or history

#### Scenario: Size pressure
- **WHEN** only peak details would exceed the report size limit
- **THEN** the report keeps the aggregate and omits the details

#### Scenario: Strict saved validation
- **WHEN** a saved breakdown is malformed, duplicated, misplaced or present in schema 1
- **THEN** the saved reader rejects the file

#### Scenario: Legacy files
- **WHEN** valid earlier reports omit details or all usage
- **THEN** rendering succeeds without inventing categories or peaks
