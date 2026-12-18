## ADDED Requirements

### Requirement: Enforce reviewed directory selection

The backend SHALL derive permission, target, owner and effective gates from the active document and pinned snapshot at validation and again before admission. Only a resolved explicit choice with authorized bound gates and valid settings SHALL receive a launch identity. The runner SHALL independently verify the handed-off snapshot and reproduce the reviewed operation before native work.

#### Scenario: Replacement and direct requests
- **WHEN** repository YAML allows extra paths but explicit YAML declares targets and omits permission
- **THEN** a direct unlisted path request fails under the replacement even if previously allowed
- **AND** an exact permitted choice still requires server source and command approval

#### Scenario: Changed operation
- **WHEN** launch changes selector kind even for the same target, or revalidation changes source, document, permission, owner, identity, ordered commands, directories, scenarios, catalog or limits
- **THEN** the backend refuses admission and releases acquired resources
- **AND** identical authorized retries retain existing idempotency

#### Scenario: Runner disagreement
- **WHEN** the runner finds a different snapshot, selector, target, module, effective settings or gate plan despite identical gate names
- **THEN** it fails closed before toolchain, dependencies or gates without fetching a replacement

#### Scenario: Unauthorized common command
- **WHEN** a permitted custom directory binds a common command outside server policy
- **THEN** review and direct launch deny execution even with native acknowledgment
