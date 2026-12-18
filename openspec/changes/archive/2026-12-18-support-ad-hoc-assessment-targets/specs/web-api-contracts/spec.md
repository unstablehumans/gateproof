## ADDED Requirements

### Requirement: Opt into directory review

API v1 Setup SHALL accept optional `target_preview: true` and at most one nonempty `target_id` or `target_path`. Path requires opt-in. Launch SHALL require exactly one selector and the reviewed Setup. Legacy requests SHALL retain the closed Review shape. Extended Review SHALL include computed `allow_custom_targets` and unchanged eligible `targets`, plus `target_preview` details only for a resolved choice.

#### Scenario: Discovery and selection
- **WHEN** validation opts in without a selector
- **THEN** it returns permission and candidates without target_id, preview or assessment_id
- **AND** resolving a path or ID returns target_id and a preview containing the resolved Target, project_root, applicable manifest and ordered gates with name and directory matching gate_names

#### Scenario: Legacy validation
- **WHEN** a caller omits opt-in and uses no selector or an ID
- **THEN** validation and corresponding ID launch remain compatible with the original strict v1 schemas

#### Scenario: Malformed setup
- **WHEN** either endpoint receives conflicting, empty or null selectors, a path without opt-in, false opt-in, client permission or client-computed preview data
- **THEN** it returns 400 BAD_REQUEST

#### Scenario: Path diagnostics
- **WHEN** a well-formed path request is restricted, ambiguous or unavailable
- **THEN** validation returns 422 AMBIGUOUS_TARGET with field target_path and a safe reason without host locations or command details
