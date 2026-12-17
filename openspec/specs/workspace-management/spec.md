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
