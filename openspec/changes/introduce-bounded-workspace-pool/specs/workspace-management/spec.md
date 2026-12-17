# Spec Delta

## ADDED Requirements

### Requirement: Exclusive bounded leases
Each assessment SHALL reserve a slot and disk capacity atomically before creating a private tree for preparation, validation or one gate. Every live working tree including native, partial and retiring trees SHALL count against the trusted slot cap. Only confirmed removal permits reuse of capacity, always with a fresh directory.

#### Scenario: Slow disposal
- **WHEN** a second operation requests the only slot while the first tree is being removed
- **THEN** it waits until removal succeeds and receives a distinct clean tree

#### Scenario: Partial creation and failed removal
- **WHEN** copying fails and partial cleanup fails or exceeds its deadline
- **THEN** the slot retires, the allocation remains charged, both failures are reported and no further work starts
- **AND** repeated or foreign release cannot return extra capacity or remove another tree

### Requirement: Finite run ceiling
CLI and Web SHALL set a per-run ceiling before acquisition to the minimum of 4 GiB, initially available unprivileged storage and any lower trusted host limit. The ceiling SHALL include a 64 MiB safety margin and SHALL NOT increase during the run. Admission SHALL also respect current available space.

#### Scenario: Large volume with default policy
- **WHEN** a CLI scan or Web job starts with 100 GiB available and no host override
- **THEN** its ceiling is 4 GiB and at most 4,032 MiB is available for charges
- **AND** ordinary preparation and gate execution proceed when the reservations fit

#### Scenario: Smaller volume or lower host limit
- **WHEN** initial availability is 2 GiB and later grows to 8 GiB
- **THEN** the ceiling stays at 2 GiB, or 1 GiB if the host imposed that lower limit
- **AND** a later drop in free space prevents any allocation that would consume the margin

#### Scenario: Growth on a large volume
- **WHEN** measured job writes push total charges above 4,032 MiB under the default 4 GiB ceiling while the host still has spare space
- **THEN** the run stops admitting work and reports exhaustion through cleanup

### Requirement: Disk admission across the run
A trusted per-run ceiling SHALL cover acquisition, snapshot, working copies, expected writes, scratch, job caches, retained allocations and safety margin from first allocation through cleanup. Each reservation SHALL cover its actual use without counting the same bytes twice. Observed exhaustion SHALL stop new admissions and trigger cleanup. Project inputs SHALL NOT raise limits.

#### Scenario: Temporary and permanent pressure
- **WHEN** another active lease can release sufficient space
- **THEN** a waiting request can proceed after release without exceeding either bound
- **WHEN** even after all releasable leases drain one tree cannot fit
- **THEN** acquisition fails explicitly without waiting or starting a gate

#### Scenario: Writes exceed estimates
- **WHEN** measured growth consumes the remaining budget or storage reports no space
- **THEN** no new work starts, supervised work stops and the resource cause survives cleanup
