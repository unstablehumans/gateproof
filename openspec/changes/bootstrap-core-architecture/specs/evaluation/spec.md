# Spec Delta

## Purpose

Evidence-based judgment: matching normalized findings to injected defects, determining scenario verdicts, computing metrics and surfacing incomplete results.

## ADDED Requirements

### Requirement: Evidence required for detection

A defect SHALL count as detected by a gate only when a normalized finding matches the scenario's evidence specification. Exit code alone SHALL NOT count as detection or blocking evidence.

#### Scenario: Nonzero exit without findings
- **WHEN** a gate exits nonzero and produces no findings matching the evidence specification
- **THEN** the gate does not confirm detection of the defect

#### Scenario: Matching finding confirms detection
- **WHEN** a normalized finding matches the scenario's evidence specification
- **THEN** the gate confirms detection of the defect

### Requirement: Baseline findings are not evidence

Findings that match findings already present in the baseline run SHALL NOT count as evidence for the injected defect.

#### Scenario: Pre-existing finding ignored
- **WHEN** a finding reported in the mutated run matches a baseline finding
- **THEN** it is not counted as evidence for the injected defect

### Requirement: Scenario verdict rules

A scenario SHALL be BLOCKED when at least one gate confirms matching evidence with a blocking result; DETECTED when evidence is confirmed without a confirmed blocking result; and MISSED only when all relevant gates completed successfully and none confirmed evidence. Infrastructure failures and timeouts SHALL NOT produce BLOCKED, DETECTED or MISSED.

#### Scenario: Evidence plus blocking result
- **WHEN** one gate has matching evidence with a blocking result and another has matching evidence without blocking
- **THEN** the scenario verdict is BLOCKED

#### Scenario: Evidence without blocking
- **WHEN** gates confirm evidence but no gate result is blocking
- **THEN** the scenario verdict is DETECTED

#### Scenario: Credible absence of detection
- **WHEN** all relevant gates complete successfully and none confirms evidence
- **THEN** the scenario verdict is MISSED

#### Scenario: Infrastructure error is inconclusive
- **WHEN** a gate fails with an infrastructure error and no gate confirms evidence
- **THEN** the scenario verdict is not MISSED and the incompleteness is surfaced

#### Scenario: Blocking result without evidence
- **WHEN** a gate returns a blocking result without matching evidence
- **THEN** the scenario is not BLOCKED due to that gate

### Requirement: Metric computation

Metrics SHALL be computed as: Evaluated = BLOCKED + DETECTED + MISSED; Detection Rate = (BLOCKED + DETECTED) / Evaluated; Prevention Rate = BLOCKED / Evaluated; Miss Rate = MISSED / Evaluated; Escape Rate = (DETECTED + MISSED) / Evaluated; Scenario Coverage = Evaluated / Applicable. A zero denominator SHALL yield N/A, and scenarios with ERROR, TIMEOUT or INCONCLUSIVE outcomes SHALL NOT increase any effectiveness metric.

#### Scenario: Rates from counts
- **WHEN** 2 scenarios are BLOCKED, 1 DETECTED and 1 MISSED
- **THEN** Detection Rate is 3/4 and Prevention Rate is 1/2

#### Scenario: Zero denominator
- **WHEN** no scenario is evaluated
- **THEN** all rates are reported as N/A

#### Scenario: Errors do not inflate effectiveness
- **WHEN** scenarios end in ERROR or TIMEOUT
- **THEN** they are excluded from Evaluated

### Requirement: Incompleteness is explicit

Scenarios with INCONCLUSIVE, ERROR, TIMEOUT or CANCELLED outcomes SHALL be reported distinctly and SHALL NOT be silently dropped from results.

#### Scenario: Incomplete results visible
- **WHEN** scenarios end inconclusively
- **THEN** the result set includes them with their distinct outcomes
