# Spec Delta

## ADDED Requirements

### Requirement: Temporary review storage
Inspection, review and launch revalidation SHALL release all temporary captures before returning unless ownership passes atomically to one admitted job. Review records SHALL retain no source tree.

#### Scenario: Abandoned review
- **WHEN** a user inspects or reviews a repository and never launches
- **THEN** only bounded review metadata survives the request

#### Scenario: Rejected launch
- **WHEN** revision or effective inputs disagree, authorization fails, admission is full or the reservation is lost
- **THEN** the request releases its acquisition and review data, surfaces cleanup failures and leaves no unowned launch tree

### Requirement: Admitted snapshot ownership
The admitted job SHALL own the revalidated capture through queueing and supervised execution. Runner handoff SHALL preserve identity without serializing source payloads or credentials or fetching again. Release SHALL precede public terminal status and remain independent of report retention.

#### Scenario: Duplicate launch
- **WHEN** identical concurrent launch requests succeed
- **THEN** one job owns one capture and its runner reads exactly the reviewed revision and effective inputs

#### Scenario: Pending job ends
- **WHEN** cancellation, deadline, owner cancellation on expiry or shutdown removes queued work
- **THEN** cleanup runs once without starting a runner and any failure remains observable alongside the terminal cause

#### Scenario: Setup cutoff passes
- **WHEN** setup expires while a valid reserved launch or admitted run remains live
- **THEN** the capture remains available under the existing execution deadline until its last authorized use

#### Scenario: Runner exits
- **WHEN** the runner completes, fails to start, rejects a substituted snapshot or disconnects
- **THEN** supervision and owned storage cleanup finish or report bounded failure before terminal publication and cleanup failure precludes success
