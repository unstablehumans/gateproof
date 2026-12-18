## ADDED Requirements

### Requirement: Confirm execution activity
The engine SHALL publish serialized progress for the first successful mutation application per scenario and each confirmed gate command start. Each gate event SHALL identify the gate and its scenario or baseline scope. Existing completion events and evaluation semantics SHALL be preserved.

#### Scenario: Mutation replay
- **WHEN** a mutation is applied for validation and replayed for two gates
- **THEN** one application event precedes the two distinct gate starts and each start precedes its completion

#### Scenario: Failed preparation or launch
- **WHEN** mutation application fails or a gate command cannot start
- **THEN** no success signal is published for the failed operation
- **AND** a recorded gate failure remains visible without a fictitious start

#### Scenario: Slow baseline
- **WHEN** a baseline command starts and remains running
- **THEN** subscribers receive its start before it exits without a scenario ID
