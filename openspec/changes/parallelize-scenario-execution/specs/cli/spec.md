# Spec Delta

## MODIFIED Requirements

### Requirement: scan invocation

`scan [source]` SHALL assess the current directory by default, a specified
directory or a permitted public HTTPS Git URL without prompts. Existing
source restrictions and single-target rules with optional `--target` SHALL
apply. Scan SHALL use only the explicit `--config` file if given, otherwise
the captured root configuration. Explicit `--format terminal|json` SHALL
override the configured format. `--parallel N` SHALL set the maximum
number of scenarios executing at once, defaulting to 1.

#### Scenario: Default directory

- **WHEN** scan runs without a positional argument in a valid project
- **THEN** the assessment uses the current directory and its captured default configuration

#### Scenario: Specified directory

- **WHEN** scan names a local directory with uncommitted sources and a target ID
- **THEN** the assessment uses that target in the local snapshot and leaves the original unchanged

#### Scenario: Explicit configuration file

- **WHEN** a caller supplies a valid explicit file and requests JSON alongside a conflicting project configuration
- **THEN** only the explicit file and caller overrides determine the assessment and stdout contains one JSON report

#### Scenario: Missing project path

- **WHEN** a local path is missing or is not a directory
- **THEN** scan exits 2 before capture with an explicit diagnostic

#### Scenario: Parallel scan invocation

- **WHEN** scan runs with `--parallel 5` on a valid project with eight applicable scenarios
- **THEN** at most five scenarios execute at once and the exit code, report rows and verdicts match a sequential scan of the same selection

#### Scenario: Progress identifies concurrent scenarios

- **WHEN** progress events arrive while several scenarios run
- **THEN** every progress line identifies its scenario and lines appear in delivery order

#### Scenario: Invalid parallel value

- **WHEN** scan runs with `--parallel 0`, `--parallel 33` or a non-integer value
- **THEN** scan exits 2 before capture with an explicit diagnostic and no assessment starts
