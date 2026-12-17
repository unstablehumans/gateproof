# Spec Delta

## ADDED Requirements

### Requirement: Single capture lifetime
The engine SHALL bind configuration, discovery, preparation, baseline, validation and replay to one capture. It SHALL close acquisition resources promptly and drain readers, processes and workspaces before releasing its snapshot ownership under bounded cleanup independent of request cancellation.

#### Scenario: Explicit settings
- **WHEN** an explicit configuration is invalid
- **THEN** assessment fails before source acquisition

#### Scenario: Source released after acquisition
- **WHEN** a session closes successfully after capture
- **THEN** all remaining stages use only the retained input and settings even if the original changes

#### Scenario: Early failure
- **WHEN** configuration validation, target binding or preparation fails after acquiring storage
- **THEN** every acquired resource receives cleanup before terminal status and no baseline starts

#### Scenario: Final snapshot cleanup fails
- **WHEN** snapshot release fails
- **THEN** the terminal outcome records cleanup failure and is FAILED unless CANCELLED or TIMEOUT takes precedence, with no change to gate evidence
