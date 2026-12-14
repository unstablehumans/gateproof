# Spec Delta

## ADDED Requirements

### Requirement: Guided first assessment

The documentation SHALL give English and Russian readers a linked path
from the task index through an introduction, source installation, one
trusted synthetic assessment and a repeat run after a gate improvement.
Readers SHALL see prerequisites, native execution risks and a safe place
to work before running commands.

#### Scenario: Start with a clean checkout
- **WHEN** a reader follows either language on a supported host
- **THEN** they can build and verify the CLI, create a new example outside the checkout, validate the gate and run one selected scenario
- **AND** the guide explains what changes in the temporary copy and how to leave the original project untouched

#### Scenario: Navigate a long example
- **WHEN** a reader finds the guide by search or the task index, follows a section link and switches language
- **THEN** the corresponding guide is available with the same steps, code and technical values
- **AND** the reader can copy commands and return to the index at narrow and wide widths

### Requirement: Evidence for the improvement

The walkthrough SHALL demonstrate a passing baseline and a missed
defect followed by another passing baseline and a blocking result for
the same scenario. It SHALL explain the specific matching evidence,
the gate change and what the results cannot establish.

#### Scenario: Compare runs
- **WHEN** a reviewer repeats the documented experiment with a real CLI and reviewed synthetic inputs
- **THEN** the first result is `MISSED` and changing only the gate's package scope yields `BLOCKED` with a matching diagnostic
- **AND** verification fails if the baseline, scenario, verdict, evidence or original source differs from expectations

#### Scenario: Baseline failure
- **WHEN** the gate fails on the unchanged project
- **THEN** the guide explains why injection stops, how to check the original gate and how to retry
- **AND** verification distinguishes this state from a successful detection or a miss
