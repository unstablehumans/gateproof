## MODIFIED Requirements

### Requirement: scan invocation

`scan [source]` SHALL assess the current directory by default, a specified
directory or a permitted public HTTPS Git URL without prompts. Existing
source restrictions and single-target rules with either selector SHALL
apply. Scan SHALL use only the explicit `--config` file if given, otherwise
the captured root configuration. Explicit `--format terminal|json` SHALL
override the configured format. `--parallel N` SHALL set the maximum
number of concurrent scenarios, defaulting to 1.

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

## ADDED Requirements

### Requirement: Scan by directory and preview execution

`scan --target-path PATH` SHALL select a directory inside the captured local or Git project. It SHALL be mutually exclusive with `--target ID`. Help, errors and human preview SHALL support EN/RU. Before native execution every resolved scan SHALL show ID, language, target path, owning directory, applicable manifest and each effective gate name and working directory on stderr using safe relative paths.

#### Scenario: Explicit directory
- **WHEN** a trusted Git or local scan selects service1 inside a root module with JSON format
- **THEN** stderr shows service1, its root owner and go.mod plus ordered repository and target gate directories before toolchain work
- **AND** stdout contains only the normal machine report

#### Scenario: Invalid request
- **WHEN** both selectors are present, an explicit selector is empty or the supplied path is invalid, ambiguous or restricted
- **THEN** scan exits 2 without a prompt or native execution and gives a safe corrective diagnostic

#### Scenario: Existing invocation
- **WHEN** no path flag is given
- **THEN** source position, trust requirements, ID selection and implicit single-candidate behavior are unchanged
