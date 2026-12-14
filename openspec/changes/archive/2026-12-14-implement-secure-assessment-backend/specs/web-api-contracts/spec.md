## ADDED Requirements

### Requirement: Schema 2 report compatibility

The API contract and typed client SHALL accept shared Web assessment
reports in schema 2 while preserving schema 1 examples. They SHALL
preserve supplied facts without recalculation.

#### Scenario: Live format
- **WHEN** complete and interrupted schema 2 documents cross the Web boundary
- **THEN** identity, environment, limitations, effective settings, inventory, gate outcomes, evidence, completeness and all provided summaries survive reading and export
- **AND** an empty root target path and unavailable rates retain their meaning

#### Scenario: Invalid document
- **WHEN** a schema 2 document omits mandatory data, contains an unsupported field or claims an unknown version
- **THEN** verification rejects it without treating it as a valid legacy document
