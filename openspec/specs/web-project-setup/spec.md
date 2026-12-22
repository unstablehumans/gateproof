# web-project-setup Specification

## Purpose

Help users confirm the resolved Git revision and repository configuration
status, then select one supported project target for Online Assessment.

## Requirements

### Requirement: Explicit Git source entry

Online Assessment SHALL let a user open project setup from its empty
state, enter an HTTPS Git URL for a public or pre-authorized private
repository and optionally specify a branch, tag or commit SHA. Opening,
editing or reloading setup SHALL require no API access. The UI SHALL
explain the allowed sources and server-managed credentials and SHALL
provide no credential or local path input.

#### Scenario: Open setup on a static host
- **WHEN** a user navigates to Online Assessment and opens project setup
- **THEN** the empty entry leads to labeled URL and optional ref controls in the same section
- **AND** no session, inspection or assessment request has been made

#### Scenario: Reject invalid input before transmission
- **WHEN** a user submits a missing or malformed URL, local path, non-HTTPS URL or URL containing user information, a query or a fragment
- **THEN** a localized field error identifies the correction without repeating the value
- **AND** no request or navigation occurs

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

### Requirement: Select one discovered project target

The UI SHALL show each candidate's exact ID, language ID and relative
path for the inspected revision. Only a uniquely identified candidate
with a language advertised by the current capabilities SHALL be
selectable. The user SHALL be able to choose exactly one such target.
Selection SHALL remain a draft pending subsequent configuration review.

#### Scenario: Choose between candidates
- **WHEN** inspection returns multiple supported targets
- **THEN** no target is initially selected
- **AND** choosing a second target replaces the first and preserves the same resolved revision without a new request

#### Scenario: A single target in a newly advertised language
- **WHEN** capabilities include a previously unknown language and inspection returns one target with that language
- **THEN** the user can select the target by its supplied identity without a language-specific UI change

#### Scenario: No candidates or unsupported languages
- **WHEN** inspection returns no targets or a target whose language is absent from capabilities
- **THEN** the UI distinguishes no targets from unsupported language and offers no choice for the missing or unsupported target
- **AND** other uniquely identified supported candidates remain selectable

#### Scenario: Repeated target identity
- **WHEN** two candidates have the same ID even with different paths or languages
- **THEN** the UI explains the ambiguity and neither candidate can be selected by that ID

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

### Requirement: Safe failures and private data

The UI SHALL distinguish rejected requests, policy denial, unsupported
language, temporary service failure and unexpected failures using localized
guidance. It SHALL keep input and inspection data out of addresses, history
state, application storage, logs and telemetry. It SHALL treat supplied
strings as text and SHALL NOT expose response bodies or exception details
in errors.

#### Scenario: Server refuses inspection
- **WHEN** the API returns BAD_REQUEST, POLICY_DENIED or UNSUPPORTED_LANGUAGE
- **THEN** the user sees the corresponding safe explanation with no retained result or fallback source
- **AND** the user can correct the source and explicitly submit again

#### Scenario: Service or response failure
- **WHEN** a current setup step fails with SERVICE_UNAVAILABLE, a malformed response or a transport error without loss of access
- **THEN** the UI stops the sequence, distinguishes temporary unavailability from a generic failure and offers a manual retry
- **AND** no result or automatic retry appears

#### Scenario: Untrusted content
- **WHEN** a candidate has a markup-like label or a failed response contains sensitive details
- **THEN** the label appears literally without creating elements or requests and the failure reveals no sensitive details

### Requirement: Accessible bilingual setup

The UI SHALL support keyboard operation, visible focus, accessible
labels and status announcements in EN/RU and both themes. It SHALL
preserve technical values and setup state during preference changes and
remain usable from 320 CSS pixels without clipping, overlap or horizontal
page scrolling.

#### Scenario: Complete setup by keyboard
- **WHEN** the user opens the form, corrects an invalid field, submits and chooses a target by keyboard
- **THEN** controls have visible focus, errors are associated with fields and loading, success and failure are communicated without relying on color
- **AND** the selected target is identifiable by assistive technology

#### Scenario: Change preferences at a narrow width
- **WHEN** the user switches locale and theme at 320 CSS pixels after selecting a target with long identifiers
- **THEN** labels and guidance update in place while the source, full revision and target remain readable and unchanged
- **AND** focus stays on the preference control and no additional requests occur

### Requirement: Recovery guidance for recurring inspection access loss

When a current capabilities or inspection request loses access, setup SHALL give EN/RU guidance for both an explicit retry and a recurring failure. It SHALL avoid session terminology and claims about the cause of the failure.

#### Scenario: Inspection still fails after retry
- **WHEN** a current capabilities or inspection request returns 401 on the initial attempt or after an explicit retry
- **THEN** the localized message suggests entering the repository URL again and trying a separate browser profile if the problem persists
- **AND** the draft is cleared without automatically repeating the request or disclosing the submitted URL

#### Scenario: Obsolete failure
- **WHEN** a superseded inspection returns 401 after the user edits the source
- **THEN** the current draft remains intact and no recovery message appears for the obsolete request
