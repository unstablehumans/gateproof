## ADDED Requirements

### Requirement: Continuous private assessment totals
The backend SHALL preserve one assessment's observations from launch acquisition across admission, queueing, runner supervision and final cleanup. Only the authorized owner SHALL receive aggregates. Collection SHALL stay local and follow existing expiry and shutdown rules.

#### Scenario: Ownership transfer
- **WHEN** launch acquisition peaks above later runner disk use and the client retries launch
- **THEN** the accepted run retains the early peak once without mixing review, rejected launch or other job data
- **AND** cleanup observations can still raise it before report publication

#### Scenario: Interrupted run
- **WHEN** queued cancellation, timeout, runner loss or cleanup failure ends a run
- **THEN** current values clear and any available partial report retains valid peaks with gaps identified
- **AND** late updates cannot resurrect activity or create a missing report

#### Scenario: Access denied
- **WHEN** another session requests totals or retained access expires
- **THEN** no measurements are disclosed
- **AND** even authorized responses contain no process identities, arguments, paths or raw errors from collection
