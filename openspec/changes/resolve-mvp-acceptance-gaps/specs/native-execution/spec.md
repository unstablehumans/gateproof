## ADDED Requirements

### Requirement: Local assessment containment

Native assessment SHALL exclude ambient descriptors from probes and gates
and SHALL prevent scratch or cache writes to the original local project.

#### Scenario: Inherited descriptor
- **WHEN** the CLI inherits a nonstandard open handle
- **THEN** no native tool inherits the handle and the normal result is unaffected

#### Scenario: Unsafe local storage
- **WHEN** the configured temporary directory lies inside the original or a writable cache overlaps it directly or through a link
- **THEN** execution fails before writes to the original, including creation of missing descendants
- **AND** safe external cache reuse and independent temporary allocations still work
