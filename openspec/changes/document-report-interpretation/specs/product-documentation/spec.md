# Spec Delta

## ADDED Requirements

### Requirement: Interpret an assessment

The documentation SHALL guide readers in both languages from a run summary
to a defensible next action using an annotated example.

#### Scenario: Trace a result to evidence
- **WHEN** readers investigate a completed example
- **THEN** they can check the run identity, scope, baseline and completeness, locate a scenario and gate, and inspect findings and recommendations
- **AND** they can use available Web filters and distinguish view changes from changes to the assessment

#### Scenario: Check the reported rates
- **WHEN** readers compare blocked, detected and missed results
- **THEN** worked counts explain detection, prevention, miss, escape, coverage and high and critical escape rates, including which results enter each denominator
- **AND** the guide distinguishes a zero denominator from a measured zero

#### Scenario: Recognize limits
- **WHEN** a report is incomplete, a scenario was skipped or an execution failed
- **THEN** readers can distinguish all current verdicts and identify reliable evidence and appropriate follow-up
- **AND** the guide explains why command results and catalog coverage cannot establish deployment policy or project security

### Requirement: Revisit results safely

The documentation SHALL explain supported save and reopen paths in CLI and Web in English and Russian.

#### Scenario: Return to a saved report
- **WHEN** readers want to inspect a past run
- **THEN** they can select an available format, save and reopen it where supported and understand file sensitivity, local processing and access limits

#### Scenario: Recover from an unusable file
- **WHEN** a viewer rejects a report
- **THEN** readers can check compatibility and recover without uploading the report or rerunning project commands unnecessarily
