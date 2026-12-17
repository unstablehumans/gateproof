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
