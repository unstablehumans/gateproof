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
