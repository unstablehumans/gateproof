## ADDED Requirements

### Requirement: Partial positive verdicts

Schema 2 Web metrics SHALL accept and preserve the optional safe
nonnegative integer `partial` supplied by the shared report.

#### Scenario: Positive finding and incomplete gate
- **WHEN** a blocked scenario also has a timed out gate and the report supplies partial counts overall and by category
- **THEN** the browser displays the incomplete report and exports all supplied counts unchanged

#### Scenario: Invalid partial
- **WHEN** the field is negative, fractional or outside safe integer bounds
- **THEN** the Web contract rejects the document
