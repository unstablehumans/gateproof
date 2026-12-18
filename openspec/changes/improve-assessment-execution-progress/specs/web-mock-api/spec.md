## ADDED Requirements

### Requirement: Reproduce scoped execution activity
The mock SHALL supply deterministic contract-valid snapshots and replay for slow baseline, concurrent gates, failed launch of a gate and interrupted execution using synthetic data.

#### Scenario: Recover concurrent checks
- **WHEN** a client reconnects after baseline while two scenarios run the same check
- **THEN** recovered activity and timestamped log entries match uninterrupted observation at the same sequence

#### Scenario: Gate never starts
- **WHEN** the fixture simulates a command launch failure
- **THEN** the log describes the failure without presenting a running gate

#### Scenario: Stop during baseline
- **WHEN** cancellation is confirmed while a baseline check is active
- **THEN** terminal status clears that check and retains the bounded history
