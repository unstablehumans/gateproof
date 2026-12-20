## ADDED Requirements

### Requirement: Local resource validation
The browser SHALL validate the shared schema 2 resource extension locally and preserve exact values and coverage without uploading or recomputing them.

#### Scenario: Offline round trip
- **WHEN** the reviewer opens JSON saved from CLI, Web or standalone HTML
- **THEN** Overview agrees with the recorded peaks and gaps and legacy reports still open

#### Scenario: Invalid extension
- **WHEN** the file contains an unsafe byte value, contradictory coverage or additional resource metadata
- **THEN** import rejects it locally and allows retry without stale values
