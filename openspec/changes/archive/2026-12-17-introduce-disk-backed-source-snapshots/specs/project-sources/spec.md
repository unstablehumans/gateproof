# Spec Delta

## ADDED Requirements

### Requirement: Consistent source session
A session SHALL support reading the default configuration before capture under the same safety and acquisition controls. The published input SHALL agree with any such read, including absence. Explicit configuration SHALL retain precedence.

#### Scenario: Repository configuration drifts
- **WHEN** Local observes a different configuration, presence or absence during capture than during the preliminary read
- **THEN** it rejects the conflicting capture and releases staging without starting assessment commands

#### Scenario: A tag moves
- **WHEN** a permitted tag changes after resolution
- **THEN** configuration, files and reported commit all use the originally pinned commit or acquisition fails closed

### Requirement: Private disk publication
Local and Remote Git SHALL publish only complete private disk snapshots outside the original, with read-only access independent of acquisition resources. Capture SHALL stream payloads with bounded memory and preserve existing identity and selection rules.

#### Scenario: Checkout disappears
- **WHEN** the developer removes the checkout after capture including modified and untracked inputs
- **THEN** concurrent readers still see the captured bytes and the same path-and-content ID as before the storage change

#### Scenario: Staging fails
- **WHEN** an unsafe path substitution, short write, disk error or cancellation interrupts capture
- **THEN** no snapshot is published and cleanup attempts cover all partial data with failures reported alongside the cause

### Requirement: Bounded Git reconstruction
Remote Git SHALL bound payload memory independently of transfer, inflated object and delta result sizes. It SHALL enforce cumulative transfer and expansion budgets throughout acquisition, including pending instructions, reconstructed objects and selected bytes.

#### Scenario: Chained resolution
- **WHEN** a valid pack combines forward reference deltas and offset deltas
- **THEN** the selected files match the pinned commit without retaining pack or object bodies in memory beyond bounded buffers

#### Scenario: Invalid expansion
- **WHEN** the stream is truncated, a base cannot resolve, a copy exceeds its base, expansion exceeds budget or cancellation occurs during reconstruction
- **THEN** acquisition stops, closes the transport and attempts removal of all temporary data without exposing credentials or a partial tree
