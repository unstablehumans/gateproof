# Spec Delta

## ADDED Requirements

### Requirement: Use assessment outcomes in CI

The documentation SHALL provide an EN/RU path to configure a noninteractive
assessment of a trusted project, handle output and interpret the job status.

#### Scenario: Run the example in a job
- **WHEN** a reader follows the documented prerequisites and reviewed example
- **THEN** a reproducible scan writes machine-readable output separately from progress and preserves the scan status
- **AND** the reader knows how to protect saved results and handle absent or partial files

#### Scenario: Decide whether the minimum was confirmed
- **WHEN** a reader compares outcomes with and without a prevention threshold
- **THEN** the guide explains every current scan exit code, precedence, equality and rounding, incomplete evidence and zero denominators
- **AND** readers can distinguish scan status from a gate exit code or successful report viewing

### Requirement: Choose a safe path and recover

The documentation SHALL explain the current trust boundary, privacy and
recovery steps for CLI and Web in both languages.

#### Scenario: Decide whether to proceed
- **WHEN** readers consider a source, an execution host or a report
- **THEN** they can recognize unsafe workloads and access, native execution limits, repository and credential constraints and the lifetime of sensitive information
- **AND** they know when to stop and how to keep project and report data private

#### Scenario: Recover from a failure
- **WHEN** readers encounter a source, setup, baseline, execution, result or access problem
- **THEN** they can find the symptom, check likely causes, take a safe action and verify recovery or recognize when recovery is unavailable
- **AND** linked FAQ and glossary entries help them interpret the product's terminology and return to the appropriate task
