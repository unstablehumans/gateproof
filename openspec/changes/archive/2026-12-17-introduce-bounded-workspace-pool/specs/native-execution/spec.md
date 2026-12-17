# Spec Delta

## MODIFIED Requirements

### Requirement: Streamed disposable command copies
Internal commands SHALL receive exclusive ownership of the already streamed, verified private copy of the caller's current regular files, including any applied mutation, with bounded payload memory. Command writes SHALL remain disposable under the existing cache policy. The caller SHALL lose access during use. Only after process termination and verified disposal SHALL a fresh copy be streamed and verified in the same slot before caller access resumes.

#### Scenario: Validation writes to its copy
- **WHEN** validation reads the applied additions and repairs a manifest
- **THEN** the additions are visible during validation and neither the repair nor generated files reach the caller or subsequent gates

#### Scenario: Internal copy fails
- **WHEN** an unsafe entry, cancellation or write failure interrupts copying
- **THEN** the command never starts, partial resources receive cleanup and any cleanup failure remains visible separately from the original failure

## ADDED Requirements

### Requirement: Command storage lifetime
Command scratch and writes SHALL remain charged through process termination and disposal. Only authorized cache effects may persist as reusable files.

#### Scenario: Probe and dependency download
- **WHEN** a version probe and dependency download run with one slot and edit project files
- **THEN** each sees the captured input in a separate directory, at most one working tree exists at once and later offline gates retain authorized cache access

#### Scenario: Failed restoration
- **WHEN** disposal or reconstruction fails after successful command exit
- **THEN** execution reports an operational failure, no stale workspace resumes and that command supplies no detection evidence

### Requirement: Diagnostic identity after restoration
Internal validation SHALL preserve the repository-relative identity of diagnostics across generation changes. Absolute filenames SHALL match only the issuing command's exact private root and a contained regular file in the verified restored input. Classification SHALL NOT access retired directories.

#### Scenario: Compiler diagnostics
- **WHEN** a validation command removes an addition after producing a diagnostic for it
- **THEN** the caller resolves that diagnostic against the restored verified mutation and no command edits reach gates

#### Scenario: Retired absolute filename in a nested module
- **WHEN** a compiler reports an absolute filename for a planned addition under its invocation root and that tree has been removed
- **THEN** the diagnostic matches the same mutation file as its module-relative spelling without duplicating the module prefix

#### Scenario: Untrusted diagnostic filename
- **WHEN** a diagnostic uses traversal, a sibling with a similar prefix, a different invocation root or a file absent from the restored input
- **THEN** classification fails without attributing the diagnostic to the mutation
