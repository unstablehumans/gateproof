# workspace-management Specification

## Purpose

Provide disposable working copies for assessments while preserving the original project and preventing writes from one run from affecting another.

## Requirements

### Requirement: Private working copies
Each request SHALL produce a fresh private directory outside the original project containing exactly the supplied regular files at their relative paths with their original bytes. Copies SHALL share no writable files with the source or one another.

#### Scenario: Baseline and scenario inputs stay independent
- **WHEN** a baseline gate edits a captured file and a scenario gate deletes a file added by the mutation
- **THEN** the next baseline gate sees the captured bytes and the next gate in that scenario sees the full mutated input
- **AND** neither the original project nor a later scenario contains either gate's edits

#### Scenario: The source changes after capture
- **WHEN** a working copy is requested after the original local directory has been removed
- **THEN** creation succeeds from the captured files alone

### Requirement: Contained creation
Creation and copying SHALL reject unsafe or conflicting paths, links and special files without accessing their targets. A failed or interrupted creation SHALL expose no usable partial copy and SHALL attempt removal of all partial state, surfacing any cleanup failure.

#### Scenario: Unsafe or conflicting entries
- **WHEN** input includes an absolute path, a parent traversal, a file used as a parent directory or two names that alias on the host
- **THEN** creation fails without overwriting an entry or writing outside the allocated directory

#### Scenario: Unexpected entry during copying
- **WHEN** a scenario workspace contains a link or named pipe when copied for a gate
- **THEN** copying fails before reading through that entry or starting the gate

#### Scenario: Interrupted creation
- **WHEN** cancellation occurs after the first file is written
- **THEN** the partial tree is removed and the caller receives the cancellation

### Requirement: Owned cleanup
Release SHALL remove the owned tree including generated files without following links. It SHALL be safe to repeat and SHALL reject foreign workspaces. Cleanup SHALL run even after cancellation and report any failure to remove owned data.

#### Scenario: A gate leaves a link
- **WHEN** a released copy contains a link to a file outside the copy
- **THEN** the copy and link disappear and the external file remains unchanged

#### Scenario: Repeated release and foreign directories
- **WHEN** the caller releases a previously released workspace and then presents an unrelated directory
- **THEN** the repeat succeeds harmlessly and the foreign directory is rejected and preserved

### Requirement: Bounded allocation and verification
The workspace manager SHALL control destination, identity and release for every allocation. Copy and verification SHALL stream through bounded buffers with cancellation checks. Verification SHALL compare the exact regular file set and bytes against the immutable capture plus disjoint planned additions.

#### Scenario: Concurrent independent copies
- **WHEN** independent consumers request the same large snapshot
- **THEN** each receives a private complete tree and payload memory per operation stays bounded as selected bytes grow

#### Scenario: Verification detects drift
- **WHEN** a file is missing, extra, linked, truncated, extended or changed at a chunk boundary
- **THEN** verification fails before the dependent command can start

#### Scenario: Untrusted allocation
- **WHEN** creation returns a substituted root or an interrupted copy leaves a partial destination
- **THEN** the manager rejects the allocation without fallback, attempts cleanup only of owned data and reports cleanup failures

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
