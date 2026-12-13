# web-report-analysis Specification

## Purpose

Help reviewers locate individual scenarios and compare what each gate
reported without losing the assessment context or overstating detection.

## Requirements

### Requirement: Analysis within an available report

Online Assessment SHALL present analysis alongside the overview for the
same authorized report, including retained partial results. It SHALL
exclude analysis for BASELINE_FAILED and whenever no validated report is
available. An empty scenario list SHALL have a distinct explanation.

#### Scenario: Interrupted run with retained results
- **WHEN** a CANCELLED report contains one scenario from a selection of two
- **THEN** analysis shows only the retained scenario alongside the terminal state and original overview
- **AND** the missing scenario contributes no row or verdict

#### Scenario: No scenario entries
- **WHEN** a retained FAILED report has an empty scenario list
- **THEN** the view explains that no scenarios were reported without offering filters or indicating a filter mismatch

#### Scenario: Stopped or unavailable
- **WHEN** baseline failed with or without a report, a read is pending, denied or invalid, or the report is unavailable
- **THEN** the corresponding overview state appears without analysis controls, scenario rows or matrix cells

### Requirement: Scenario table

The table SHALL preserve every reported scenario in source order before
filtering. Each row SHALL show ID, version, localized description, category,
severity and scenario verdict. An explicit incomplete warning SHALL remain
separate from the verdict. The view SHALL NOT infer completeness or merge
entries by ID.

#### Scenario: Results outside the overview summaries
- **WHEN** the report omits category and escape summaries and includes BLOCKED, DETECTED, MISSED, NOT_APPLICABLE, INVALID, INCONCLUSIVE, ERROR, TIMEOUT and CANCELLED
- **THEN** all nine rows are readable with their supplied verdicts, including scenarios without gates

#### Scenario: Repeated identifier
- **WHEN** two entries share an ID but have different versions, descriptions, verdicts and gates
- **THEN** the table and matrix retain their separate identities, order and own gate associations even after filtering

#### Scenario: Explicit incompleteness
- **WHEN** one DETECTED scenario has incomplete true, a second has false and a third omits the flag
- **THEN** all three retain DETECTED and only the first has an incomplete warning
- **AND** no missing flag is presented as proof of completeness

### Requirement: Scenario × Gate matrix

The matrix SHALL identify each row by scenario and show its own verdict
and explicit incomplete warning separately from gate outcomes. Columns
SHALL use distinct exact gate names from scenario runs in first appearance
order across the full report. Each cell SHALL use only the verdict of a
unique matching run within its row. Baseline results SHALL remain separate.

#### Scenario: Mixed detection and timeout
- **WHEN** the default mock returns REL-001 and REL-002
- **THEN** REL-001 shows DETECTED and incomplete with vet DETECTED and unit TIMEOUT
- **AND** REL-002 shows MISSED with vet MISSED and unit MISSED

#### Scenario: Uneven or reordered gate lists
- **WHEN** one scenario lists vet and unit, another lists unit, vet and scan, and baseline alone lists setup
- **THEN** columns are vet, unit and scan in that order, with the second row's verdicts under the correct names
- **AND** the first row has no recorded run for scan and setup contributes no column

#### Scenario: No gate runs anywhere
- **WHEN** a report contains scenarios and every scenario has an empty gate list
- **THEN** the table remains usable, the matrix explains that no scenario gates were reported and gate filtering is unavailable

### Requirement: Unavailable gate outcomes

The matrix SHALL distinguish a missing run, a recorded run without a
verdict and multiple runs with the same name in one scenario. It SHALL
give each a localized explanation without assigning a verdict. It SHALL
NOT derive a result from exit code, success, blocking, timeout, findings,
evidence, the scenario verdict or other rows.

#### Scenario: Missing provisional verdict
- **WHEN** a recorded gate lacks a verdict despite a nonzero exit, blocking flag and findings
- **THEN** its cell says the verdict is unavailable even if the scenario is BLOCKED

#### Scenario: Partial and ambiguous results
- **WHEN** one scenario has two vet entries, another has none and a third has a single vet ERROR
- **THEN** the vet column distinguishes ambiguous runs, no recorded run and ERROR respectively
- **AND** no cell is silently treated as MISSED or NOT_APPLICABLE

### Requirement: Shared filters

The table and matrix SHALL share one ordered list of rows matching all
active filters. Each filter SHALL allow one exact value or all values,
initially all, using options from the full scenario list. Status SHALL match
the scenario verdict. Category and severity SHALL match scenario fields.
Gate SHALL match the presence of a named scenario run and restrict the
matrix to that column. Other filters SHALL preserve the column set.

#### Scenario: Combine all dimensions
- **WHEN** a reviewer selects DETECTED, REL, high and unit in the default mock
- **THEN** both views show only REL-001 and the unit column shows TIMEOUT
- **AND** the status options are DETECTED and MISSED alongside the option to show all
- **AND** overall detection remains 50%, scenario coverage 100% and both original escapes remain listed

#### Scenario: Gate presence and exact names
- **WHEN** a reviewer selects `vet` among rows with a `vet` run without a verdict, repeated `vet` runs, only `Vet` or no runs
- **THEN** only the first two rows remain with unavailable and ambiguous outcomes respectively
- **AND** `Vet` remains a separate option and baseline-only names never appear

### Requirement: Filter feedback and recovery

Analysis SHALL communicate the number of matching rows and total reported
rows independently of selection size and assessment metrics. Filtering
SHALL leave the entire overview unchanged. A single reset action SHALL
restore all rows and columns. A zero-match state SHALL retain operable
filters and explain how to recover.

#### Scenario: Conflicting selections
- **WHEN** DETECTED exists only in REL and the reviewer chooses DETECTED and QLT in a two-row report
- **THEN** the result indicates zero of two, explains that no scenarios match and shows no stale rows
- **AND** all original options remain available and resetting restores both rows and every gate column

#### Scenario: Nonempty subset with sparse gates
- **WHEN** a category filter leaves one of three reported scenarios and it has no runs
- **THEN** both views identify that scenario, the count is one of three and all original gate columns indicate no recorded run

### Requirement: Local and session-bound interaction

Analysis SHALL use only the current report in memory. Filter and preference
changes SHALL require no requests. The view SHALL discard analysis and
filters on departure, replacement or known access loss. It SHALL render
untrusted text literally and keep row data and filters out of URLs, logs,
error messages and persistent storage.

#### Scenario: Replace or expire a filtered report
- **WHEN** a filtered report expires or the reviewer navigates away
- **THEN** rows, cells, options and selections disappear and late responses cannot restore them
- **AND** the next authorized report opens unfiltered with only its own values

#### Scenario: Hostile inputs
- **WHEN** scenario descriptions, categories and gate names contain markup, URL-like text or translation keys
- **THEN** they remain literal data and create no links, resources or executable elements
- **AND** filtering and reset cause no requests or disclosure of report values

### Requirement: Accessible bilingual analysis

Analysis SHALL support EN/RU and both themes, keyboard operation, visible
focus, localized control names and accessible result feedback. It SHALL
keep row and column associations understandable, preserve technical codes
and distinguish outcomes without color. All data SHALL remain readable
from 320 CSS pixels without page-level horizontal scrolling.

#### Scenario: Operate filters by keyboard
- **WHEN** a keyboard user selects filters, reaches zero matches and resets
- **THEN** the updated count and empty state are announced without moving focus away from the initiating control
- **AND** every filter and reset remains reachable without a focus trap

#### Scenario: Switch preferences
- **WHEN** a filtered report changes language and theme
- **THEN** labels, accessible names, descriptions and availability messages follow the locale
- **AND** focus, selections, matching rows, IDs, category codes, severity, gate names and verdicts are preserved

#### Scenario: Wide matrix at narrow width
- **WHEN** a reviewer opens a Russian report with many gates and long identifiers at 320 CSS pixels
- **THEN** each value is readable with its scenario and corresponding field or gate, including by keyboard
- **AND** controls, labels, focus indicators and statuses remain visible without overlap or lost content
