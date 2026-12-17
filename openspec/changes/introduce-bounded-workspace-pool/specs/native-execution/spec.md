# Spec Delta

## ADDED Requirements

### Requirement: Single-slot internal execution
Internal commands SHALL progress within one slot by taking exclusive ownership of an already streamed and verified disposable tree. The protected caller SHALL have no access during command use and SHALL recover identical inputs before continuing. Command scratch and writes SHALL remain charged through process termination and disposal. Only authorized cache effects may persist as reusable files.

#### Scenario: Probe and dependency download
- **WHEN** a version probe and dependency download run with one slot and edit project files
- **THEN** each sees the captured input in a separate directory, at most one working tree exists at once and later offline gates retain authorized cache access

#### Scenario: Compiler diagnostics
- **WHEN** a validation command removes an addition after producing a diagnostic for it
- **THEN** the caller resolves that diagnostic against the restored verified mutation and no command edits reach gates

#### Scenario: Failed restoration
- **WHEN** disposal or reconstruction fails after successful command exit
- **THEN** execution reports an operational failure, no stale workspace resumes and that command supplies no detection evidence
