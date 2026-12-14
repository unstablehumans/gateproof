# Spec Delta

## ADDED Requirements

### Requirement: Choose and follow an assessment

The documentation SHALL guide readers in both languages from the task
index through source, target, configuration, profile and scenario choices
to execution, progress, cancellation and completion. It SHALL associate
CLI and Web actions with each decision where supported and state trust
requirements before execution.

#### Scenario: Select a workload
- **WHEN** a reader chooses a local directory or a reviewed Git source
- **THEN** they can identify supported interfaces, select a ref and a single target where relevant and check the effective inputs
- **AND** they can predict the effect of profile and filter replacement, exclusions and parallelism limits

#### Scenario: Recover or stop
- **WHEN** a choice is invalid, status updates stop or the reader wants to cancel
- **THEN** the guide explains the applicable recovery or cancellation action, how to confirm the outcome and where to find any available result
- **AND** it distinguishes a paused view from a stopped assessment

### Requirement: Checked CLI reference

Both languages SHALL provide a navigable lookup for available commands,
subcommands, arguments and flags, including values, defaults and constraints
where relevant. Verification SHALL compare coverage to the current CLI.

#### Scenario: Look up a command
- **WHEN** a reader follows a workflow link to the command reference
- **THEN** they can find syntax, supported options and a path back to the task in their language

#### Scenario: Detect drift
- **WHEN** a documented command or option is missing, extra or on the wrong command compared with the current binary
- **THEN** the reference check fails with an actionable difference
