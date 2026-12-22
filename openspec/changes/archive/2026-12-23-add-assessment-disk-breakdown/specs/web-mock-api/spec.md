# Spec Delta

## ADDED Requirements

### Requirement: Simulated disk composition
The development mock SHALL supply deterministic per-run disk details and detail loss under the real status and report contracts.

#### Scenario: Reconnect after a tie
- **WHEN** composition changes at equal peak and then total falls during disconnection
- **THEN** reconnected status reflects the lower current composition and the report retains the first maximum composition

#### Scenario: Aggregate only
- **WHEN** only detail collection fails
- **THEN** the mock returns valid disk bytes without current details
