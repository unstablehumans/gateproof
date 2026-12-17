# Spec Delta

## ADDED Requirements

### Requirement: Capacity-aware scenario scheduling
The engine SHALL admit scenarios in selection order within trusted worker, slot and disk limits, retaining sequential defaults and ordered results. No operation SHALL wait for another lease while holding one. Cancellation, timeout, resource exhaustion or cleanup failure SHALL stop admission, wake waiters and drain owned work before terminal reporting under bounded independent cleanup.

#### Scenario: Effective concurrency
- **WHEN** two workers have capacity for two independent scenarios
- **THEN** they can overlap while each scenario runs its gates serially after releasing validation
- **AND** reducing space to one slot preserves progress, order and deterministic verdicts

#### Scenario: Cancellation races with release
- **WHEN** cancellation or deadline expiry occurs during a wait for capacity
- **THEN** no cancelled waiter launches work, reservations are reconciled and interruption remains visible alongside cleanup errors

#### Scenario: Exhaustion after baseline
- **WHEN** available space becomes insufficient during replay
- **THEN** assessment execution fails with partial results and the affected work contributes no false detection, blocking or miss

### Requirement: Protected inputs across command handoff
The engine SHALL verify protected inputs against the capture and any fixed additions before surrender to each internal command and after restoration. It SHALL retain preparation, applicability and validation integrity checks outside those commands. Restoration SHALL NOT repeat dependency preparation, plan generation or language validation.

#### Scenario: Drift before download
- **WHEN** module code changes a protected file before requesting a download
- **THEN** preparation fails before that command or baseline even if rebuilding could hide the change

#### Scenario: Drift after validation command
- **WHEN** module code modifies a restored file before returning a valid result
- **THEN** verification reports an execution error and no gate consumes that mutation
