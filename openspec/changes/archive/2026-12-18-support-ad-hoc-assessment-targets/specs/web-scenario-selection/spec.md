## ADDED Requirements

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
