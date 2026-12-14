## MODIFIED Requirements

### Requirement: Session-bound inspection

Only an explicit valid submission SHALL initiate inspection. The UI SHALL
automatically create or resume a same-origin Web session for each inspection, obtain current language
capabilities and inspect the submitted source through the Web API. It
SHALL present the full resolved revision and repository configuration
availability. It SHALL NOT contact Git directly, retrieve YAML, validate
configuration or initiate an assessment.

#### Scenario: Inspect the repository default
- **WHEN** the user submits a valid URL with the ref left blank
- **THEN** inspection omits the ref and shows the returned commit SHA
- **AND** absence of repository configuration is indicated separately from an inspection failure

#### Scenario: Resolve an explicit ref
- **WHEN** the user inspects an authorized repository by branch, tag or commit SHA
- **THEN** inspection supplies that ref and the given URL in the request body
- **AND** the response identifies the resolved SHA independently of the requested ref and indicates whether repository configuration exists

#### Scenario: Repeat an action while busy
- **WHEN** an inspection is pending and the user tries to submit the same source again
- **THEN** the pending state is announced and no duplicate operation begins

#### Scenario: Invisible setup
- **WHEN** a user inspects a project or inspects again in EN or RU
- **THEN** setup needs no session controls, countdown, expiry label or session terminology
- **AND** the user still chooses the target, validates, acknowledges the warning and launches explicitly

### Requirement: Invalidate stale inspection state

Inspection data and selection SHALL belong only to the current source,
request and session. The UI SHALL clear obsolete results immediately
and SHALL prevent delayed responses from restoring them. It SHALL
stop protected work and clear the draft on access loss. HTTP 401 on a
current protected request SHALL take precedence over response format errors.

#### Scenario: Edit or inspect again
- **WHEN** the user edits either field or submits another inspection after receiving results
- **THEN** the previous revision, configuration indicator, candidates and selection disappear
- **AND** reverting an edit does not restore the old inspection

#### Scenario: A superseded response arrives
- **WHEN** a previous request completes, even with HTTP 401, after an edit, replacement request or departure from setup
- **THEN** it cannot update the current view, trigger another request or restore a selection

#### Scenario: Access ends
- **WHEN** the current setup deadline passes or the current capabilities or inspection request returns HTTP 401, even with malformed JSON, an unexpected content type or an invalid error structure
- **THEN** source fields, capabilities, results and selection are cleared and localized guidance suggests inspecting the project again without mentioning sessions
- **AND** no session is silently recreated and no request is replayed

#### Scenario: Return to the page
- **WHEN** the user leaves setup and returns, reloads or restores the page from browser history
- **THEN** no prior draft or result reappears and no inspection starts automatically
