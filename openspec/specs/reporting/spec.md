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
