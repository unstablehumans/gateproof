# Spec Delta

## MODIFIED Requirements

### Requirement: Validate the current configuration

Only an explicit validation action SHALL send the inspected URL, resolved
revision, active configuration and chosen target ID if present through
the session-bound Web API. The UI SHALL omit the requested ref and omit
selection unless the user explicitly overrides it. It SHALL accept only
a current valid response, prevent duplicate submissions and distinguish
validation from launch. It SHALL NOT create or access a run, start
commands or determine policy or results.

#### Scenario: Validate the default
- **WHEN** a user validates a repository source after inspecting a branch and choosing a target
- **THEN** the body references the captured configuration at the full resolved SHA and carries that target ID without YAML
- **AND** moving the branch does not cause a new lookup

#### Scenario: Validate a replacement
- **WHEN** a user validates explicit YAML without a target
- **THEN** the request supplies that entire document instead of the repository reference and omits the target
- **AND** a valid discovery response without a prospective assessment ID remains usable

#### Scenario: Validation pending or complete
- **WHEN** a validation is pending and the user repeats the action
- **THEN** progress is announced and no duplicate request begins
- **AND** a successful response reports the configuration check without displaying a prospective ID or promising launch readiness

#### Scenario: Override just the selection
- **WHEN** the user validates a repository reference or explicit document with an active scenario override
- **THEN** the request includes the chosen profile and active filters as a separate selection replacing only the configuration's selection
- **AND** the same source, unchanged explicit text when present, pinned revision and optional target rules apply
