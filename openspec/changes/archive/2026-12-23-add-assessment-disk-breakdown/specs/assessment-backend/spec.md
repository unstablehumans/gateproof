# Spec Delta

## ADDED Requirements

### Requirement: Job-bound disk composition
The backend SHALL bind current and retained disk details to the authorized assessment from acquisition through cleanup.

#### Scenario: Concurrent dispatch
- **WHEN** a job peaks during acquisition while another job grows a private cache
- **THEN** only the first job's acquisition composition accompanies its peak after runner handoff

#### Scenario: Interrupted run
- **WHEN** cancellation or timeout ends a run with a prior peak
- **THEN** terminal status contains no current details and any partial report retains the matching peak details

#### Scenario: Access loss
- **WHEN** another session requests the snapshot or report
- **THEN** no totals or breakdown leak
