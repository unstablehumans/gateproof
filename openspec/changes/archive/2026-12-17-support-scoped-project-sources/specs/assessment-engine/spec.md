# Spec Delta

## ADDED Requirements

### Requirement: Scoped project preparation

The engine SHALL bind one effective document and source selection to the captured revision before preparation. Discovery SHALL use only the selected snapshot. All declared targets must still match. The selected target and every effective gate directory SHALL exist before native work. Missing inputs SHALL NOT trigger wider capture or count as evidence.

#### Scenario: Shared library
- **WHEN** selection includes a service, a sibling library and root tool settings
- **THEN** preparation, baseline, validation and replay share that layout, repository gates resolve from root and target gates from the selected service
- **AND** only the selected target receives the planned defect

#### Scenario: Incomplete selection
- **WHEN** selection removes a declared module's discovery manifest, leaves no detectable target or removes an effective gate directory
- **THEN** preparation fails before toolchain, dependency or gate commands even if another module remains available in the declared-module case

#### Scenario: Undeclared dependency
- **WHEN** a dependency outside the selected tree causes preparation or baseline to fail
- **THEN** the respective outcome remains FAILED or BASELINE_FAILED without retrying against the original tree

#### Scenario: Same commit with different selections
- **WHEN** two assessments apply different explicit scopes to the same commit
- **THEN** each uses its own selected snapshot and configuration throughout and neither can replay the other's plan
