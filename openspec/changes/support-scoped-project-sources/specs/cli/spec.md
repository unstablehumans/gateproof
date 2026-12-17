# Spec Delta

## ADDED Requirements

### Requirement: Scoped scan diagnostics

CLI validate SHALL check source syntax and static conflicts without traversing project files. Local and Git scan SHALL validate explicit configuration before source access or use the session default before traversal. Scenario overrides SHALL leave scope unchanged. Errors SHALL preserve localized safe diagnostics and output separation.

#### Scenario: Static success and missing input
- **WHEN** a valid document includes an absent path
- **THEN** validate succeeds and scan exits 2 with a configuration diagnostic before commands

#### Scenario: Replacement outside the repository
- **WHEN** a scan supplies a valid explicit file without scope over a narrower repository default
- **THEN** the scan uses normal unscoped eligibility without merging and later edits to the explicit file cannot change the run

#### Scenario: Invalid or conflicting settings
- **WHEN** explicit syntax is invalid or the active repository default excludes itself
- **THEN** scan exits 2 without capture traversal or commands and invalid explicit input causes no source access

#### Scenario: Acquisition failure
- **WHEN** configuration drift, unsafe traversal, I/O failure or a transfer limit interrupts capture
- **THEN** scan exits 4 without reporting detection or leaking values
