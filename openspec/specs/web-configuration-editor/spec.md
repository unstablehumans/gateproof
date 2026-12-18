# web-configuration-editor Specification

## Purpose

Help users validate a repository configuration by reference or prepare and
validate a replacement YAML document for an inspected project. Explain
diagnostics and show eligible targets before scenario selection.

## Requirements

### Requirement: Choose one configuration source

Online Assessment SHALL offer configuration after successful inspection,
even without a selected target. It SHALL default to the captured root
`.gateproof.yaml` by reference when available, keep its contents on the
server and permit a single explicit replacement. It SHALL report absence
and SHALL NOT merge sources or silently substitute another document.

#### Scenario: Repository configuration exists
- **WHEN** inspection indicates that the repository has a configuration
- **THEN** the repository source is selected and its purpose is explained without fetching, displaying or validating its contents
- **AND** choosing an explicit source starts with a separate editor

#### Scenario: No repository configuration
- **WHEN** the inspected revision has no repository configuration
- **THEN** the user sees the absence, cannot choose the unavailable source and can supply explicit YAML
- **AND** no template or other document is applied automatically

#### Scenario: Switch sources
- **WHEN** the user switches between a replacement and the available repository source
- **THEN** only the active source can be validated and the previous result is cleared
- **AND** switching back within the same inspection restores the explicit text without sending it

### Requirement: Prepare an explicit YAML document

The UI SHALL support direct multiline editing, one locally chosen UTF-8
file and a command-free version 1 template requested from the Web API.
It SHALL make replacement explicit, allow editing after import, reject
blank documents or those exceeding 1 MiB before validation and reject
unreadable or malformed UTF-8 uploads. It SHALL preserve the draft on
cancellation or failed replacement and SHALL NOT execute or interpret YAML.

#### Scenario: Load a file
- **WHEN** the user confirms loading a readable, nonblank UTF-8 document within the size limit
- **THEN** it replaces the editor text and remains editable without an upload request or automatic validation
- **AND** validation without edits preserves the original text including CRLF and any final newline

#### Scenario: Correct the document
- **WHEN** the user types or pastes multiline text or edits an imported document
- **THEN** validation uses the complete current editor text with its indentation and trailing whitespace intact
- **AND** a blank or oversized value produces a localized correction without a request or fallback

#### Scenario: Cancel or fail a file replacement
- **WHEN** a file choice is cancelled or the file is unreadable, invalid UTF-8, blank or larger than 1 MiB
- **THEN** the previous text remains intact and no file data is sent
- **AND** failures identify the correction without revealing a file name, path or contents

#### Scenario: Request a template
- **WHEN** the user explicitly requests the template during the active inspection
- **THEN** a successful response supplies editable YAML without writing files or starting validation
- **AND** a recoverable failure leaves the existing text available for correction or retry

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

### Requirement: Explain validation failures safely

The UI SHALL distinguish invalid configuration, invalid selection,
unsupported language, ambiguous target, policy denial, rejected request,
stale setup, service unavailability and unexpected failures. It SHALL
present only validated diagnostic fields and reasons with supplied
one-based locations and localized explanations. It SHALL keep input and
results in memory only, outside URLs, history state, logs and telemetry.

#### Scenario: Correct YAML
- **WHEN** validation rejects YAML with multiple safe diagnostics
- **THEN** guidance includes each field, reason and any available line or column without inventing missing coordinates
- **AND** the error never repeats YAML lines, secrets, arguments or exception text and the document can be corrected and resubmitted

#### Scenario: Recover without substitution
- **WHEN** the server rejects an input or policy, or a request fails through unavailability, transport or an invalid response without access loss
- **THEN** the user sees a safe explanation even without diagnostics, retains the inspected project and draft and can explicitly retry
- **AND** no success, raw response, fallback, execution or automatic retry follows

#### Scenario: Stale revision
- **WHEN** validation returns STALE_SETUP
- **THEN** the user is directed to inspect again and cannot reuse obsolete inspection or validation data
- **AND** the Git URL and ref remain available for correction without an automatic request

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

### Requirement: Accessible bilingual editing

The editor SHALL support keyboard operation, visible focus, accessible
names, associated errors and status announcements in EN/RU and both
themes. Technical values SHALL remain literal. Controls and feedback
SHALL be usable from 320 CSS pixels without clipping, overlap or
horizontal page scrolling.

#### Scenario: Work by keyboard
- **WHEN** a keyboard user chooses a source, edits multiline text, validates and corrects an error
- **THEN** the user can reach and leave every control, enter new lines and identify pending, success and failure states without relying on color

#### Scenario: Change preferences with a long document
- **WHEN** the user switches theme and language at 320 CSS pixels with long YAML lines and a diagnostic
- **THEN** labels and guidance update in place with focus retained on the preference control
- **AND** the document, target, technical identifiers and locations stay unchanged without new requests or interpreted markup

### Requirement: Recover from repository policy denial

The editor SHALL let a user explicitly load the documented two-scenario
go vet example for a selected repository-root Go target after repository
configuration policy denial without a scenario override. It SHALL explain
the scope in both languages and retain all server checks.

#### Scenario: Explicitly choose an example
- **WHEN** the user chooses the example and confirms replacing any nonempty draft
- **THEN** the example is editable and unvalidated with no automatic request or launch
- **AND** a fresh successful review, trust acknowledgment and launch action are required

#### Scenario: Preserve the draft or reject the replacement
- **WHEN** the user cancels replacement or the target or selection is ineligible
- **THEN** no automatic substitution occurs
- **AND** if the example itself is denied, the user can edit it and execution stays unavailable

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
