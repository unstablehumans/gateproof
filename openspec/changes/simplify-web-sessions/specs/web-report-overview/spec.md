## MODIFIED Requirements

### Requirement: Read an existing assessment in Online Assessment

Report SHALL open within Online Assessment using an existing session.
The view SHALL identify loading, pending, unavailable and ready states
distinctly. It SHALL read a report only when the assessment declares one
available. Opening a report SHALL NOT start a session or assessment.

#### Scenario: Open a retained report
- **WHEN** a user opens an available assessment report in its owning session
- **THEN** Online Assessment is current among exactly two primary destinations
- **AND** loading gives way to that report with its own fixed result date and time zone labeled Available until or Доступен до, with no countdown or session wording

#### Scenario: No report requested
- **WHEN** a user opens Home, the empty Online Assessment section or a malformed report location
- **THEN** the shell issues no API request and never echoes malformed input

#### Scenario: Report is pending or unavailable
- **WHEN** status indicates pending or unavailable
- **THEN** the corresponding explanation appears without fetching a report or displaying metrics
- **AND** a report read returning REPORT_PENDING or REPORT_UNAVAILABLE yields the corresponding explanation too

#### Scenario: Reload with another run in the same browser
- **WHEN** an earlier report is opened after setup expiry and a later report is also retained
- **THEN** the earlier report uses its own terminal deadline independently of the later report and the setup timestamp

### Requirement: Safe session-bound display

The view SHALL discard protected data on known access loss, expiry or
departure. It SHALL reject mismatched or invalid responses, render supplied
labels as literal text and keep report data out of persistent application
storage, logs and error messages.

#### Scenario: Expiry or lost access
- **WHEN** the displayed deadline passes or a protected read returns 401
- **THEN** protected content disappears and localized guidance explains that the result is no longer available without referring to sessions without automatic bootstrap
- **AND** an outstanding response cannot restore that content

#### Scenario: Assessment changes while loading
- **WHEN** a user opens another report before the previous read finishes
- **THEN** only the current assessment can contribute data or errors to the view

#### Scenario: Missing or foreign assessment
- **WHEN** the session requests an unknown or foreign assessment
- **THEN** both produce the same localized missing result without disclosing assessment details

#### Scenario: Unsafe or failed read
- **WHEN** a response has a different assessment ID or terminal state, violates the schema, exposes an unexpected error body or fails in transit
- **THEN** a safe localized error replaces the loading state without prior data, payload text or raw exceptions

#### Scenario: Untrusted technical label
- **WHEN** a gate name contains markup-like characters
- **THEN** they render literally without creating elements or requests
- **AND** no report payload, raw diagnostic, gate argument or log is persisted or logged
