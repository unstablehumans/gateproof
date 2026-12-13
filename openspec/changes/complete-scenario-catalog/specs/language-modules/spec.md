## ADDED Requirements

### Requirement: Compile-clean Go scenarios

Go mutation validation SHALL require successful compilation of the selected
module including added source and test files. A completed check reporting
compiler errors SHALL invalidate the mutation even when all errors are in
added files. Validation SHALL preserve diagnostic locations and membership,
run no project tests and supply no gate evidence.

#### Scenario: Only added sources fail to compile
- **WHEN** an injected file uses an unavailable API and the compiler reports a classified error only in that file
- **THEN** the scenario is INVALID with the issue attributed to the added file
- **AND** no scenario gate runs and the result does not count as evaluated

#### Scenario: Valid auxiliary test
- **WHEN** the defect and its supporting test compile without diagnostics and all rendered bytes verify
- **THEN** validation permits the configured gates to run without executing the test during validation

#### Scenario: Added package cannot be validated independently
- **WHEN** another module boundary hides the injected package from the selected target or existing Go sources share its package directory
- **THEN** validation rejects the mutation as INVALID and no scenario gates run

#### Scenario: Interrupted or indeterminate check
- **WHEN** validation cannot complete because of interruption, unresolved input or unclassifiable output
- **THEN** the execution failure or interruption remains distinguishable from a completed invalid mutation and contributes no gate evidence
