## ADDED Requirements

### Requirement: Reproducible usage fixtures
The development mock SHALL simulate independent per-run observations on the execution clock and matching report peaks.

#### Scenario: Detached reader
- **WHEN** a subscriber disconnects during a simulated spike and reconnects after usage falls
- **THEN** status shows the lower current total and retained peak without a new log entry

#### Scenario: Missing readings
- **WHEN** a fixture loses one metric then ends early
- **THEN** its partial report distinguishes retained observations from unavailable values and legacy fixtures remain usable
