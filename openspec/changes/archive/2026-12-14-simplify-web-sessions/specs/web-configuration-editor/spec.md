## MODIFIED Requirements

### Requirement: Bind work to the active setup

The UI SHALL invalidate obsolete operations and feedback on edits,
replacement, target changes or navigation. It SHALL honor the current inspection
deadline, stop protected work on access loss, and prevent late
file reads or responses from modifying a newer draft.

#### Scenario: Replace inputs
- **WHEN** the user changes the document, configuration source or target while awaiting a file, template or validation
- **THEN** the superseded operation cannot overwrite text, publish a result or clear newer data even on HTTP 401
- **AND** reverting an edit does not restore a previous validation

#### Scenario: Replace the inspected project
- **WHEN** the user edits the Git URL or ref, inspects again, leaves setup, reloads or returns from browser history
- **THEN** the previous configuration, files, selection and feedback are discarded and no delayed work restores them

#### Scenario: Access ends
- **WHEN** the setup window expires or a current template or validation request returns HTTP 401 even with malformed JSON, unexpected content type or invalid structure
- **THEN** the entire project and configuration draft is cleared and localized guidance explains how to inspect again without session terminology
- **AND** no new session, replay or automatic recovery begins
