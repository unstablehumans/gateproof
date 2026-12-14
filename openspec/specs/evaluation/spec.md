# evaluation Specification

## Purpose

Evidence-based judgment: matching normalized findings to injected defects, determining scenario verdicts, computing metrics and surfacing incomplete results.

## Requirements

### Requirement: Evidence required for detection

A defect SHALL count as detected by a gate only when a normalized finding matches the scenario's evidence specification; when the specification declares both location and identity predicates, a matching finding SHALL satisfy both. Exit code alone SHALL NOT count as detection or blocking evidence.

#### Scenario: Nonzero exit without findings
- **WHEN** a gate exits nonzero and produces no findings matching the evidence specification
- **THEN** the gate does not confirm detection of the defect

#### Scenario: Matching finding confirms detection
- **WHEN** a normalized finding matches the scenario's evidence specification
- **THEN** the gate confirms detection of the defect

#### Scenario: Location without defect identity is not evidence
- **WHEN** a finding matches the declared file predicate but not the declared rule or message predicates
- **THEN** the finding is not evidence for the defect

#### Scenario: Defect identity in the wrong location is not evidence
- **WHEN** a finding matches the declared rule or message predicates but references a file outside the declared file predicates
- **THEN** the finding is not evidence for the defect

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

Evaluated SHALL equal BLOCKED + DETECTED + MISSED. Detection, Prevention,
Miss and Escape Rates SHALL divide BLOCKED + DETECTED, BLOCKED, MISSED
and DETECTED + MISSED respectively by Evaluated. Scenario Coverage SHALL
equal Evaluated / Applicable when applicability is fully known and SHALL
be unavailable otherwise. Zero denominators SHALL yield N/A. Errors and
inconclusive results SHALL NOT increase effectiveness.

#### Scenario: Rates from counts
- **WHEN** 2 scenarios are BLOCKED, 1 DETECTED and 1 MISSED
- **THEN** Detection Rate is 3/4 and Prevention Rate is 1/2

#### Scenario: Zero denominator
- **WHEN** there are no evaluated scenarios or the complete selection has no applicable scenarios
- **THEN** each rate with a zero denominator is reported as N/A

#### Scenario: Zero coverage with applicable scenarios
- **WHEN** applicability is fully known, at least one scenario applies and none is evaluated
- **THEN** scenario coverage is 0% while the effectiveness rates are N/A

#### Scenario: Partially known denominator
- **WHEN** one selected scenario applies, one has unknown applicability and neither is evaluated
- **THEN** coverage is unavailable with one known applicable and one unknown entry

#### Scenario: Errors do not inflate effectiveness
- **WHEN** scenarios end in ERROR, INCONCLUSIVE or TIMEOUT
- **THEN** they are excluded from Evaluated

### Requirement: Incompleteness is explicit

Scenarios with INCONCLUSIVE, ERROR, TIMEOUT or CANCELLED outcomes SHALL be reported distinctly and SHALL NOT be silently dropped from results.

#### Scenario: Incomplete results visible
- **WHEN** scenarios end inconclusively
- **THEN** the result set includes them with their distinct outcomes

### Requirement: Independent gate judgments

Each recorded scenario gate run SHALL have an independent verdict and
its own matched findings after subtraction of that gate's baseline.
A normally completed and reliably parsed run SHALL yield BLOCKED with
matching evidence and declared blocking, DETECTED with matching evidence
alone, and MISSED with no match. Interrupted, timed out and failed runs
SHALL yield CANCELLED, TIMEOUT and ERROR respectively without evidence.
The existing scenario aggregation and interruption rules SHALL apply.

#### Scenario: Same adapter and different gates
- **WHEN** two gates share an adapter and report the same matching finding but only the first had it at baseline
- **THEN** the first is MISSED and only the second supplies evidence
- **AND** if the second meets blocking criteria its verdict and the scenario verdict are BLOCKED

#### Scenario: Unrelated blocking exit
- **WHEN** a normally completed gate meets its blocking criterion with only unrelated findings
- **THEN** the gate verdict is MISSED without evidence and its blocking flag cannot establish detection

#### Scenario: Unusable output
- **WHEN** an adapter fails, output overflows, or a command times out or is cancelled after printing an apparent match
- **THEN** its gate verdict reflects the failure and none of its findings contributes evidence

#### Scenario: Command timeout and assessment deadline
- **WHEN** a running gate is interrupted by its own timeout or by assessment expiry
- **THEN** the active gate receives TIMEOUT in either case and earlier gate decisions remain intact
- **AND** only assessment expiry ends the assessment in TIMEOUT and stops scheduling

### Requirement: Completeness independent of verdict

An assessment SHALL be incomplete if it did not reach COMPLETED, has
unresolved applicability or unstarted selected scenarios, or has any
incomplete scenario. INVALID, INCONCLUSIVE, ERROR, TIMEOUT and CANCELLED
scenarios SHALL be incomplete. Missing required gate runs and incomplete
runs SHALL mark an applicable scenario incomplete even when evidence yields
BLOCKED or DETECTED. A known NOT_APPLICABLE decision alone SHALL NOT count
as incompleteness.

#### Scenario: Partial evidence
- **WHEN** one gate detects a defect without blocking and another fails to parse its output
- **THEN** the scenario remains DETECTED and evaluated while both scenario and report are incomplete

#### Scenario: Missing gate after interruption
- **WHEN** cancellation interrupts the second gate after the first blocked and a third was scheduled later
- **THEN** the scenario is CANCELLED and incomplete, the first gate retains BLOCKED and the third has no result

### Requirement: Population and grouped rates

The evaluator SHALL provide counts and five rates globally and per selected
category. Applicable SHALL include unstarted applicable entries. Unknown
applicability SHALL be counted separately and make affected coverage
unavailable. The high and critical escape rate SHALL divide DETECTED plus
MISSED by Evaluated within those severities. Summaries SHALL retain absolute
counts and mark rates with zero denominators unavailable.

#### Scenario: Interrupted selection
- **WHEN** four selected scenarios in one category include three applicable and one inapplicable and interruption leaves only one evaluated
- **THEN** both overall and category coverage are 1/3 and no unstarted scenario receives a verdict

#### Scenario: Unknown applicability
- **WHEN** an applicability check fails in one category
- **THEN** global coverage and coverage for that category are unavailable and an unaffected category retains its own rate

#### Scenario: High and critical denominator
- **WHEN** high or critical scenarios have one BLOCKED, one DETECTED, one MISSED and one INVALID, alongside a low severity miss
- **THEN** the high and critical escape rate is 2/3 and its escape IDs identify just the DETECTED and MISSED entries

#### Scenario: No evaluated severe cases
- **WHEN** all high or critical scenarios are inapplicable or unevaluated
- **THEN** their escape rate is unavailable, evaluated is zero and the escape list is empty
