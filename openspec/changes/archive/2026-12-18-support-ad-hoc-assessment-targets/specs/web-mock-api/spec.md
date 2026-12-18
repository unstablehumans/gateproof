## ADDED Requirements

### Requirement: Simulate directory reviews

The development mock SHALL provide deterministic contract-valid legacy and extended fixtures for repository and replacement validation, explicit path selection and launch. It SHALL preserve the reviewed selector and simulate server rejection without accessing real projects.

#### Scenario: Permission changes
- **WHEN** a fixture changes from discovery to a restricted declaration
- **THEN** the list and permission reflect the active document, the exact declaration keeps its gates and an unlisted child is rejected

#### Scenario: Review expires or changes
- **WHEN** a permitted child receives a preview and launch substitutes its generated ID or a different path
- **THEN** the mock refuses the changed setup and supports fresh validation
