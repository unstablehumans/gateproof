# web-scenario-selection Specification

## Purpose

Help users choose built-in scenarios and check the effective settings for
an inspected project before starting an assessment.

## Requirements

### Requirement: Browse the built-in catalog

Online Assessment SHALL let the user request the versioned catalog after
inspection, even before choosing a target or validating YAML. It SHALL
use only the active session and the advertised profiles, categories and
entries. It SHALL distinguish applicability conditions from actual
applicability, which the engine determines.

#### Scenario: Open the catalog
- **WHEN** a user explicitly requests the catalog after inspection
- **THEN** the UI announces loading and obtains one catalog without sending project data, validating configuration or repeating inspection
- **AND** opening setup, inspecting, editing or repeating the action while pending causes no further catalog request

#### Scenario: Inspect a scenario
- **WHEN** the service supplies a new category and a scenario with an unfamiliar language
- **THEN** the user can read the catalog version, category, scenario ID and version, severity, optional status, language IDs, localized description and applicability conditions, and CWE when present
- **AND** neither language nor configured gates hide the entry or establish its applicability

#### Scenario: Catalog unavailable
- **WHEN** a request fails without access loss or returns malformed data, empty profiles, categories or scenarios, duplicate identifiers or a scenario outside the listed categories
- **THEN** a safe localized message distinguishes service unavailability from unusable data or transport failure and offers explicit retry
- **AND** the project and document remain usable without fabricated options or automatic validation

### Requirement: Choose a selection source

The UI SHALL default to the active configuration's selection and support
explicit replacement of its entire selection with an advertised profile
and optional filters. It SHALL explain the difference between inheriting
settings and choosing a profile. Selection controls SHALL leave the
document, candidates and target unchanged and cause no validation.

#### Scenario: Inherit the selection
- **WHEN** a user validates without opening the catalog or only browses it
- **THEN** the request omits selection even if the configuration uses a non-default profile
- **AND** the effective profile and filters come from the service

#### Scenario: Choose or switch profiles
- **WHEN** the user selects standard, extended or custom from the available profiles
- **THEN** the chosen profile explicitly replaces the configured selection, retaining any current override filters across profile changes
- **AND** the UI explains that standard omits optional entries, extended includes them and custom starts from all entries and requires an inclusion

#### Scenario: Restore configuration selection
- **WHEN** the user returns to the configuration's selection
- **THEN** all override filters and previous review results disappear and the next validation omits selection
- **AND** choosing a profile again starts without hidden filters

### Requirement: Include and exclude categories and scenarios

The UI SHALL support independent inclusion and exclusion of advertised
categories and scenario IDs. It SHALL explain that inclusions restrict the
profile by union and exclusions win. It SHALL submit only the user's
choices and rely on validation for the effective set.

#### Scenario: Combine a category and individual choices
- **WHEN** the user selects custom, includes REL and REL-001, excludes REL-002 and validates
- **THEN** the request carries both inclusions and the exclusion once each
- **AND** a response selecting only REL-001 shows it once, separately from the requested filters

#### Scenario: Remove a filter
- **WHEN** a user toggles individual IDs and categories on and off under standard or extended
- **THEN** the remaining include and exclude lists contain only the active choices without duplicates
- **AND** with all filters cleared the override contains only the chosen profile

#### Scenario: Custom has no inclusion
- **WHEN** a user attempts to validate custom with no included category or ID, even with exclusions
- **THEN** an associated correction explains the required inclusion without a request or substitution
- **AND** adding either kind of inclusion allows explicit validation

#### Scenario: Server rejects a selection
- **WHEN** exclusions remove all entries and the service returns INVALID_SELECTION
- **THEN** the UI preserves the draft, explains how to adjust it and shows no effective result
- **AND** the user can correct the filters and validate again without reinspection

### Requirement: Review effective settings

The UI SHALL show the current validated settings for the pinned revision
and active configuration source. It SHALL distinguish discovery and
incomplete setup from a review for one explicitly chosen, confirmed target.
It SHALL use the service's effective values without calculating selection,
applicability or policy. Review alone SHALL NOT launch or access an assessment.
The UI SHALL keep the prospective ID private until a separate,
acknowledged launch of that confirmed review.

#### Scenario: Review a confirmed target
- **WHEN** validation confirms the user's unique supported target with the same ID, language and path
- **THEN** the user can check the full SHA, source, target identity, catalog version, effective profile, inclusions, exclusions, scenario count and IDs, gate names, timeout and output byte limit with units
- **AND** the UI preserves returned order and exact limits, including fractional seconds, without revealing YAML or gate arguments in the summary

#### Scenario: Discover candidates
- **WHEN** the user validates without a target and the service resolves even a single candidate with a prospective ID
- **THEN** the UI presents discovery, leaves the choice empty and requires explicit selection and revalidation for a confirmed review
- **AND** a missing or conflicting resolution for a chosen target cannot produce a confirmed review

#### Scenario: Incomplete review
- **WHEN** a valid response has no gates, no scenarios or no prospective ID
- **THEN** available settings remain visible, empty lists and incomplete status are explicit and the user can edit and revalidate
- **AND** no success message claims that execution is ready or has begun

#### Scenario: Inconsistent review
- **WHEN** validation changes an explicitly submitted profile or filter membership, repeats a selected scenario ID or repeats a gate name
- **THEN** the UI rejects the review, discards any prospective ID and preserves the draft for manual retry
- **AND** a different filter order or omission of an empty list alone does not invalidate a review

#### Scenario: Review and catalog disagree
- **WHEN** the catalog and review have different versions or the review references an unknown profile, category or scenario in the loaded catalog, regardless of arrival order
- **THEN** the UI withdraws the conflicting review, explains the mismatch and offers explicit catalog reload and fresh validation
- **AND** an obsolete override cannot be submitted or silently replaced by configuration defaults

### Requirement: Keep the review current and private

The UI SHALL bind catalog, selection, review and pending work to the
current inspection and its own setup deadline. It SHALL discard obsolete
feedback and prevent superseded completions from affecting current
state. It SHALL keep setup data in memory only, outside URLs, history
state, storage, logs and telemetry.

#### Scenario: Revise the draft
- **WHEN** a user edits or replaces YAML, switches source, changes target, profile or filters, resets selection or requests another validation
- **THEN** the previous review and any prospective ID become unusable immediately, even after reverting an edit
- **AND** superseded data, diagnostics and HTTP 401 responses cannot overwrite or clear newer work

#### Scenario: Recover from rejection or stale inspection
- **WHEN** validation fails without access loss
- **THEN** safe diagnostics and manual retry remain available for recoverable failures without showing a prior review
- **AND** STALE_SETUP instead discards the inspection and all dependent data and retains the URL and ref for explicit reinspection

#### Scenario: Discard project state
- **WHEN** the user edits the Git URL or ref, inspects again, leaves setup, reloads or returns via browser history
- **THEN** the prior catalog, choices and review are discarded and no late operation restores them

#### Scenario: Lose access
- **WHEN** the current setup deadline passes or a current catalog or validation call receives HTTP 401 even with an unreadable body
- **THEN** the whole setup including Git inputs, document, catalog and review is cleared with localized guidance to inspect again without session terminology
- **AND** there is no automatic bootstrap, replay or retry

#### Scenario: Untrusted content
- **WHEN** a catalog or review contains markup-like text or a failed response includes a private value
- **THEN** supplied labels render literally without new elements or requests and errors expose no input values, raw responses or exceptions

### Requirement: Accessible bilingual selection and review

The UI SHALL support keyboard operation, visible focus, accessible names,
associated errors and status announcements in EN/RU and both themes. It
SHALL preserve technical values and remain usable from 320 CSS pixels
without clipping, overlap or horizontal page scrolling.

#### Scenario: Choose and correct by keyboard
- **WHEN** a keyboard user browses scenarios, changes filters, corrects an invalid selection and validates
- **THEN** every choice identifies its action and subject, selection is perceivable without color and the review and recovery controls are reachable

#### Scenario: Switch preferences
- **WHEN** the user changes language or theme with long catalog and review values at 320 CSS pixels
- **THEN** labels, descriptions, applicability text and feedback update in place with focus retained on the preference control
- **AND** the draft, review and technical values remain intact without additional requests

### Requirement: Review execution directories

Before launch the UI SHALL show the confirmed ID, language, target path, owning directory, applicable manifest and each effective gate name and working directory in server order for either selector. It SHALL reject incomplete or inconsistent execution context and discard stale previews on any change to reviewed input.

#### Scenario: Repository and target scopes
- **WHEN** a selected package has a repository check and a common check
- **THEN** the summary distinguishes their relative working directories and the governing manifest without exposing command arguments

#### Scenario: Inconsistent response
- **WHEN** an extended resolved response lacks a preview, conflicts with target_id or reorders gate names relative to the preview
- **THEN** the UI blocks confirmation and offers revalidation

#### Scenario: Pending override
- **WHEN** the path, target, profile or filters change during validation
- **THEN** the late result cannot restore the old preview or launch identity
