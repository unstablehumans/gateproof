## ADDED Requirements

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
