## ADDED Requirements

### Requirement: Shared report context

For schema 2 the Web report SHALL identify the reported project, source
kind, root or nested target, environment, limitations and effective
configuration. It SHALL preserve the distinction between the ordered
selection and actual results and expose cleanup failure independently.

#### Scenario: Assessed repository
- **WHEN** a schema 2 report describes the root with an empty target path
- **THEN** the view identifies the root and displays the actual revision, project name, kind, execution environment and supplied limitations
- **AND** the user can inspect effective filters, limits, ordered scenario inventory with applicability and safe gate policies without command arguments

#### Scenario: Partial result or cleanup error
- **WHEN** some selected scenarios have no result or cleanup failed
- **THEN** no result or measurement is invented for unstarted work
- **AND** an explicit cleanup failure remains visible regardless of the scenario verdicts

#### Scenario: Safe compatibility
- **WHEN** a user switches language, theme or viewport or reads a version 1 document
- **THEN** technical values stay intact, missing facts are not inferred and the controls remain keyboard accessible from 320 CSS pixels
