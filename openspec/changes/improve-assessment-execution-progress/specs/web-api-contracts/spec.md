## ADDED Requirements

### Requirement: Recoverable scoped activity and timed log entries
The Web contract SHALL distinguish a baseline gate from concurrent scenario and gate pairs in snapshots. It SHALL define matching log records for snapshots and ordered events with a stable sequence, UTC timestamp, level, safe summary and typed facts for localization. Completion facts SHALL include recorded duration and outcome when available.

#### Scenario: Concurrent snapshot
- **WHEN** three scenarios are active and two run gates
- **THEN** the snapshot identifies both pairs and preserves the third active scenario without a gate
- **AND** validation rejects duplicate scenario assignments, inactive owners and terminal activity

#### Scenario: Replay boundary
- **WHEN** a log event is replayed after its entry appeared in status
- **THEN** both representations identify the same entry and timestamp even if other entries share that timestamp

#### Scenario: Malformed summary
- **WHEN** a timed entry has an invalid timestamp, negative duration or multiline message
- **THEN** contract validation rejects it

#### Scenario: Preserve existing consumers
- **WHEN** a client omits the activity opt-in on a snapshot or stream request
- **THEN** it receives the existing closed response shape with the same cursor ordering
- **AND** changing the presentation option does not change launch identity
