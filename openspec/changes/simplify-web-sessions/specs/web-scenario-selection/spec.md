## MODIFIED Requirements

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
