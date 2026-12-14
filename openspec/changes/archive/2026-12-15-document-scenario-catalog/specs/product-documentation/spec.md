# Spec Delta

## ADDED Requirements

### Requirement: Browse built-in scenarios

The documentation SHALL let readers in both languages find every current
scenario by ID or category. Each entry SHALL expose its version, category,
severity, optional status, CWE when present, implementation, applicability,
defect, expected evidence and remediation.

#### Scenario: Follow an ID from a result
- **WHEN** a reader searches or opens a scenario link and changes language
- **THEN** the same ID is available with equivalent facts and localized explanations
- **AND** the reader can locate the scenario in the product and return to selection or gate configuration

#### Scenario: Check a proposed explanation
- **WHEN** a scenario has an unmet requirement or a gate reports an unrelated finding
- **THEN** reviewed examples distinguish applicability, a matching finding and insufficient evidence
- **AND** readers can identify a code fix and a way to check the gate

### Requirement: Reproducible catalog publication

Published scenario facts SHALL be generated deterministically from the
built-in catalog and verifiable against the current product. The static
site SHALL remain usable without a CLI or external data service.

#### Scenario: Regenerate without manual transcription
- **WHEN** a maintainer refreshes and compares both languages from the same build
- **THEN** the outputs agree with the built-in catalog, retain reviewed prose and produce no changes on a second run

#### Scenario: Reject stale or unsafe data
- **WHEN** inputs drift, an ID or translation is missing, the format is unknown or generated values are edited
- **THEN** verification reports the mismatch and provides a recovery path
- **AND** generated text cannot introduce executable markup or expose private mutation data
