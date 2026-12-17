# Spec Delta

## ADDED Requirements

### Requirement: Streamed disposable command copies
Internal commands SHALL receive a private streamed copy of the caller's current regular files, including any applied mutation, with bounded payload memory. Command writes SHALL remain disposable under the existing cache policy.

#### Scenario: Validation writes to its copy
- **WHEN** validation reads the applied additions and repairs a manifest
- **THEN** the additions are visible during validation and neither the repair nor generated files reach the caller or subsequent gates

#### Scenario: Internal copy fails
- **WHEN** an unsafe entry, cancellation or write failure interrupts copying
- **THEN** the command never starts, partial resources receive cleanup and any cleanup failure remains visible separately from the original failure
