# assessment-resource-usage Specification

## Purpose

Measure the observed concurrent memory and disk demand of one native assessment without changing its execution.

## Requirements

### Requirement: Attributable resident memory
On Linux and macOS the system SHALL sample summed resident bytes for the individual CLI or Web assessment from source acquisition through cleanup, including its dedicated engine, runner, guards, gate and tool descendants. It SHALL count each verified process once and disclose possible repeated counting of shared pages. Shared services, unrelated processes and other assessments SHALL be excluded.

#### Scenario: Concurrent trees
- **WHEN** two assessments run identical commands with nested children and parallel gates
- **THEN** each total includes only its own verified live processes, even across process groups
- **AND** an engine sharing a process with its runner contributes once

#### Scenario: Unattributable work
- **WHEN** acquisition runs inside the shared Web server
- **THEN** its process memory is excluded and subsequent observed RAM peaks show partial coverage

#### Scenario: Identity becomes uncertain
- **WHEN** a required process disappears during enumeration, cannot be read or its PID is reused
- **THEN** the affected reading is unavailable and no replacement process is charged

### Requirement: Owned disk occupancy
The system SHALL measure allocated bytes of coexisting private acquisition data, snapshot, workspace and executor copies, scratch, generated files and private caches through cleanup. It SHALL exclude source originals, persistent host caches, unrelated trees, reservations and cumulative writes.

#### Scenario: Simultaneous storage
- **WHEN** selected source, Git scratch and extraction overlap before dispatch
- **THEN** observed occupancy includes all three even when the final snapshot is smaller
- **AND** later observations count parallel copies and private caches once each

#### Scenario: Safe accounting
- **WHEN** a sparse file has two internal hard links and a symlink points outside
- **THEN** allocated blocks of the file count once and the link target is never traversed
- **AND** a substituted root invalidates the reading without changing disk enforcement

### Requirement: Observed peaks and gaps
The system SHALL sample each resource independently once per second and attempt boundary observations for short phases. It SHALL retain the largest valid concurrent total per resource, bound collection work and disclose between-sample limitations. Observation failures SHALL NOT change scheduling policy, limits, cleanup, verdicts, completeness, thresholds or exit codes.

#### Scenario: Peaks at different times
- **WHEN** components measure 80 and 10 together then 20 and 70 together
- **THEN** the observed peak is 90
- **AND** a later simultaneous 80 and 70 raises it to 150

#### Scenario: Missed lifetime or slow collection
- **WHEN** a known child runs entirely between observations or a large walk exceeds its budget
- **THEN** the affected metric records a gap without substituting a lifetime maximum or a stale current total
- **AND** the other metric continues independently without accumulating pending work

#### Scenario: Recovery from failure
- **WHEN** disk measures 50 bytes, fails, then validly measures zero
- **THEN** current disk is unavailable during failure and zero after recovery
- **AND** peak disk remains 50 with partial coverage
- **AND** a metric with no valid observation remains unavailable
