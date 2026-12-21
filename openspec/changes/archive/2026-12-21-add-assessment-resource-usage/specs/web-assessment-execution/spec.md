## ADDED Requirements

### Requirement: Live resource totals
Web SHALL refresh current and observed peak memory and disk every second during active assessment, independently of logs, and restore them on refresh or reconnect. EN/RU labels and units SHALL remain readable in both themes at 320 CSS pixels without moving focus or announcing every tick.

#### Scenario: No progress events
- **WHEN** a gate runs silently for several seconds
- **THEN** totals refresh without changing log position or interrupting keyboard cancellation

#### Scenario: Recover after interruption
- **WHEN** connectivity drops and a newer snapshot arrives after reconnect at the same event sequence
- **THEN** stale current values are unavailable during disconnection and the newer totals and coverage replace them on recovery
- **AND** earlier responses cannot overwrite them

#### Scenario: Stop refreshing
- **WHEN** execution ends, access expires or the reader leaves the run
- **THEN** live refresh stops and no current reading leaks into another assessment

#### Scenario: Stalled observer or network
- **WHEN** a collection pass misses its next one-second deadline
- **THEN** the snapshot drops that metric's current value and preserves any peak with partial coverage
- **WHEN** status fails to advance for two seconds even if identical responses arrive
- **THEN** Web clears both current values until fresh observations arrive
