## MODIFIED Requirements

### Requirement: Validate the current configuration

Only explicit validation SHALL send a draft for review. It SHALL send
the inspected URL, resolved revision, active configuration and chosen
target ID or path if present through the session-bound Web API, omitting the ref
and any selection unless explicitly overridden. Validation SHALL accept
only a current valid response, prevent duplicates and remain separate
from launch. Validation SHALL NOT create or access a run, start commands
or determine policy or results.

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

### Requirement: Reconcile project targets

The UI SHALL use the validation response for configuration-specific
candidates. It SHALL allow discovery without a target, require an
explicit choice and apply the same unique ID and language capability
checks as inspection. It SHALL NOT silently retain a changed identity,
substitute a different choice or confirm a conflicting result.

#### Scenario: A configuration changes the candidates
- **WHEN** validation without a target returns a different set, including a single server-resolved target
- **THEN** the returned IDs, languages and paths are shown without automatically selecting any target
- **AND** empty, duplicate and unsupported candidates have the same explanations and restrictions as in project inspection

#### Scenario: Confirm a selected identity
- **WHEN** a target chosen from the list is validated
- **THEN** confirmation requires the same resolved ID and one supported matching ID, language and path in the response
- **AND** a conflicting response clears the incompatible choice with an explanation and allows validation without a target

#### Scenario: Explicit file excludes the chosen target
- **WHEN** validation returns AMBIGUOUS_TARGET for a draft choice
- **THEN** the user can clear the choice and validate again to discover the configuration's candidates without losing the text

#### Scenario: Change target after discovery
- **WHEN** the user selects, clears or replaces a target
- **THEN** the current configuration text and candidates remain available, the previous validation status is removed and no request begins

## ADDED Requirements

### Requirement: Enter a directory for one review

The UI SHALL request extended validation, keep the list available and offer a labeled relative path input only with current server permission. List and path choices SHALL replace each other. Manual selection SHALL require explicit server validation. The UI SHALL support keyboard operation, EN/RU guidance and safe correction without losing the document.

#### Scenario: Manual selection
- **WHEN** validation permits extra paths and a user enters a directory
- **THEN** the ID choice clears and the next explicit validation submits only the path selector with the pinned setup
- **AND** choosing a list item clears the manual path

#### Scenario: Permission expires
- **WHEN** the user edits YAML, replaces the document, changes configuration source or changes revision
- **THEN** previous permission, manual selection, preview and launch readiness clear immediately and late responses cannot restore them
- **AND** a restricted response leaves list selection usable

#### Scenario: Resolve a path
- **WHEN** a response confirms the requested path and supported language with a unique matching eligible target
- **THEN** that identity is required even if custom selection is enabled
- **AND** an unlisted resolution is accepted only with permission, matching path and no conflicting listed ID

#### Scenario: Recover
- **WHEN** validation denies or cannot resolve a path
- **THEN** the UI explains how to clear the path and revalidate the current document without launch
