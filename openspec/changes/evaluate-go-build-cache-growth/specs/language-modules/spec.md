# Spec Delta

## ADDED Requirements

### Requirement: Assessment-local Go build cache retention

Go build cache management in Web SHALL confine reuse to the owning assessment, preserve offline gate execution and allow concurrent workers to use their active artifacts safely. It SHALL NOT clear the cache unconditionally after each gate, prune host caches or release disk charges for retained files.

#### Scenario: Concurrent use and separate jobs

- **WHEN** overlapping validations and gates use common dependencies while another assessment builds the same module
- **THEN** no active entry is removed and neither job reads or changes the other's cache
- **AND** baseline order, configured parallelism, findings and verdicts match the equivalent unoptimized workload

#### Scenario: Unsafe reclamation

- **WHEN** exclusive ownership or safe removal cannot be established
- **THEN** optional reclamation leaves those entries untouched and normal disk enforcement remains active
- **AND** exhausted storage remains an execution failure and cannot count as detection

#### Scenario: Terminal paths

- **WHEN** a job completes, fails, times out or is cancelled during cache use
- **THEN** existing deadlines and process termination apply and job cleanup removes private artifacts after users stop
- **AND** cleanup failures remain visible and other assessments and persistent CLI caches remain intact
