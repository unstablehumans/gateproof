# cli Specification

## Purpose

The command-line surface: how the gateproof binary runs an assessment from a
terminal, how it separates progress from results, and how its exit status
reports the outcome.

## Requirements

### Requirement: scan invocation

The scan command SHALL assess the current directory by default, or the local
directory given as its positional argument, and SHALL run non-interactively
without prompts. It SHALL load configuration from an explicit file when given,
otherwise the project root's default file, SHALL select the target by its
identifier when requested, and SHALL resolve the report format as terminal or
JSON, overriding the configured format.

#### Scenario: Default directory

- **WHEN** scan runs with no positional argument in a directory containing a valid project
- **THEN** the assessment runs against the current directory

#### Scenario: Specified directory

- **WHEN** scan runs with a directory argument
- **THEN** the assessment runs against that directory and never modifies it

#### Scenario: Explicit configuration file

- **WHEN** scan runs with an explicit configuration file
- **THEN** that file alone determines the configuration

#### Scenario: Missing project path

- **WHEN** the positional path does not exist or is not a directory
- **THEN** scan fails before capturing the source with an explicit error

### Requirement: Host authorization of configured gates

The scan command SHALL act as the host caller for native execution: after the
configuration validates, it SHALL approve exactly the declared gate commands
resolved to their host executables, plus the internal toolchain probes, and
SHALL deliver the localized native-execution warning once before the first
command. It SHALL NOT approve commands from any other source.

#### Scenario: Configured gates are authorized

- **WHEN** a validated configuration declares two gates with available executables
- **THEN** both run natively and no undeclared command starts

#### Scenario: Unresolvable gate executable

- **WHEN** a gate declares an executable that is not available on the host
- **THEN** scan fails before the baseline with an explicit error naming the gate

#### Scenario: One warning per assessment

- **WHEN** the assessment probes the toolchain and then runs gates
- **THEN** the localized warning is printed exactly once before the first command

### Requirement: Output separation

Progress SHALL be written to standard error and the report to standard output.
JSON report output SHALL never be mixed with progress lines. Progress SHALL
cover state changes, scenario starts and completions and gate completions,
rendered in the active locale.

#### Scenario: JSON stays pure

- **WHEN** scan runs with the JSON report format
- **THEN** standard output contains only the JSON report and all progress appears on standard error

#### Scenario: Progress follows the assessment

- **WHEN** a scenario starts and later completes
- **THEN** progress lines for both events appear on standard error

### Requirement: Exit codes

The scan command SHALL exit 0 when the assessment completes; 1 when a requested
minimum prevention rate is not confirmed; 2 for invalid configuration; 3 for a
failed baseline; 4 for an execution error, an assessment timeout, or a
completed assessment whose applicable scenarios produced no credible verdicts;
and 130 for cancellation. Misses alone SHALL NOT produce a non-zero exit
without a requested threshold.

#### Scenario: Completed assessment

- **WHEN** the assessment completes, including with missed scenarios and no requested threshold
- **THEN** the exit code is 0

#### Scenario: Invalid configuration

- **WHEN** the configuration fails validation
- **THEN** the exit code is 2 and no command runs

#### Scenario: Baseline failure

- **WHEN** the baseline run is unsuccessful
- **THEN** the exit code is 3

#### Scenario: Execution failure

- **WHEN** the assessment ends in an execution failure or timeout
- **THEN** the exit code is 4

#### Scenario: No credible results

- **WHEN** the assessment completes with applicable scenarios but none is evaluated
- **THEN** the exit code is 4

#### Scenario: Cancellation

- **WHEN** scan receives an interrupt signal during the assessment
- **THEN** the assessment ends cancelled with cleanup and the exit code is 130

#### Scenario: Threshold not reached

- **WHEN** the confirmed prevention rate is below the requested minimum
- **THEN** the exit code is 1

### Requirement: Threshold confirmation

A requested minimum prevention rate SHALL be confirmed only when the assessment
completed, at least one scenario was evaluated and no scenario ended without a
verdict. An incomplete assessment SHALL NOT confirm the threshold, and the
report SHALL make the reason visible.

#### Scenario: Incomplete assessment cannot confirm

- **WHEN** the prevention rate meets the requested minimum but scenarios ended inconclusive, invalid, erroneous or timed out
- **THEN** the threshold is not confirmed and the exit code is 1

#### Scenario: Complete assessment confirms

- **WHEN** every selected applicable scenario received a verdict and the prevention rate meets the requested minimum
- **THEN** the threshold is confirmed and the exit code is 0
