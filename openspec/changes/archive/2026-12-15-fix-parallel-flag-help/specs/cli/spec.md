# Spec Delta

## MODIFIED Requirements

### Requirement: Standalone localized interface

All commands SHALL work non-interactively in one binary without backend
services. Help, flag descriptions, diagnostics, progress and terminal labels
SHALL support `--locale en|ru` with explicit choice before configuration or
saved preference and English by default. Identifiers, status values, commands
and machine contracts SHALL remain canonical. Usage errors SHALL exit 2,
host and output failures 4 and successful non-scan commands 0.

#### Scenario: Offline commands
- **WHEN** init, validate, scenarios, report, help or version run with closed stdin
- **THEN** they require no prompt, Git connection, native process or backend

#### Scenario: Localized usage failure
- **WHEN** a Russian invocation uses an unknown flag or wrong argument count
- **THEN** a Russian diagnostic goes to stderr, stdout stays empty and the process exits 2

#### Scenario: Machine output
- **WHEN** scan emits JSON with a Russian locale
- **THEN** only the report appears on stdout while Russian progress, warning and diagnostics use stderr

#### Scenario: Understand parallel execution before starting a scan
- **WHEN** a reader opens `gateproof scan --help` or `gateproof help scan` in English or Russian
- **THEN** the `--parallel` line explains the maximum concurrent scenario count in the selected language, the range 1–32 and the default of 1
- **AND** help succeeds without printing an untranslated message key or starting an assessment
