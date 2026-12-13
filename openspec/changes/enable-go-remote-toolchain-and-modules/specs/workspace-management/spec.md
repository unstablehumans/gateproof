# workspace-management Specification Delta

## ADDED Requirements

### Requirement: Per-assessment service allocations

The workspace manager SHALL allocate private per-assessment service directories outside all working copies for internal operation caches. A service directory SHALL persist for the whole assessment, SHALL stay invisible to working copies and project detection, and SHALL be removed at assessment close with the owned-cleanup guarantees of working copies, including after cancellation.

#### Scenario: A cache outlives a single command

- **WHEN** multiple internal commands of one assessment use the same allocated service directory

- **THEN** files written by an earlier command, such as downloaded modules or compiled artifacts, remain available to later commands without each command re-fetching them

#### Scenario: Service contents stay invisible to project detection

- **WHEN** a service directory holds a module cache containing directories with their own `go.mod` files

- **THEN** language module discovery does not report any target inside the service directory

#### Scenario: Cleanup removes service allocations

- **WHEN** an assessment finishes or is cancelled

- **THEN** every allocated service directory is removed together with the working copies and a removal failure is reported as a cleanup failure
