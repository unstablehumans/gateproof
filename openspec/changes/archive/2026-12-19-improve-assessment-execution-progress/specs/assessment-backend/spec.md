## ADDED Requirements

### Requirement: Maintain authoritative execution activity
The service SHALL maintain active gate associations independently of log retention and publish timestamped masked summaries for confirmed preparation, baseline, scenario and gate starts and finishes, mutation application, cleanup and report availability. It SHALL preserve owner-only access and record gate outcomes separately from scenario verdicts.

#### Scenario: Parallel completion
- **WHEN** two active scenarios run the same gate and one finishes the gate
- **THEN** only its association clears and the other survives even after 100 subsequent summaries

#### Scenario: Interrupted or failed run
- **WHEN** cancellation, timeout, baseline failure or runner loss terminates work
- **THEN** terminal status contains no active work and no invented successful completion
- **AND** report availability is logged only when a report is retained

#### Scenario: Untrusted output
- **WHEN** a process emits secrets, paths or control characters or fails to start
- **THEN** summaries expose only bounded public facts without command lines, streams or raw errors
- **AND** another session cannot read them
