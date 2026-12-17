# Spec Delta

## ADDED Requirements

### Requirement: Budgeted source staging
Local and Git SHALL reserve storage before creating or extending acquisition data, including Git object scratch during configuration lookup, reconstruction and selected extraction. Publication SHALL transfer the staged charge to the snapshot exactly once. Acquisition limits and source selection SHALL remain independently enforced.

#### Scenario: Narrow Git scope
- **WHEN** a selected subtree fits alone but live decoded objects and staging together exceed the run budget
- **THEN** acquisition stops before the unaffordable write, publishes no snapshot and reports any failed disposal alongside the resource error

#### Scenario: Local publication
- **WHEN** staged Local files become the immutable snapshot
- **THEN** their charge persists once through snapshot disposal, even if the checkout is removed

#### Scenario: Interrupted Git open
- **WHEN** cancellation interrupts reconstruction before selection
- **THEN** partial data receives cleanup and no charge is released for unconfirmed removal
