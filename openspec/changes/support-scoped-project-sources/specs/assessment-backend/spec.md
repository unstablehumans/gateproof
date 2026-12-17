# Spec Delta

## ADDED Requirements

### Requirement: Scope after inspection

Initial Web inspection SHALL remain configuration-neutral and report provisional targets and default availability. Validation SHALL use the inspected SHA and exactly one document. Explicit YAML SHALL replace the default before acquisition. Repository review SHALL resolve settings before extraction. Only scoped candidates SHALL be eligible for review.

#### Scenario: Explicit recovery
- **WHEN** a repository with invalid YAML is successfully inspected and the user supplies a valid replacement
- **THEN** review applies only the replacement and discovery without a target returns scoped candidates without a launch ID

#### Scenario: Target outside selection
- **WHEN** the preliminary choice is absent from otherwise valid scoped candidates
- **THEN** validation returns AMBIGUOUS_TARGET and permits rediscovery without the choice

#### Scenario: Required input omitted
- **WHEN** validation encounters an unmet explicit include or an excluded active default
- **THEN** it returns INVALID_CONFIG without exposing raw paths or granting launch

### Requirement: Scoped launch binding

Launch SHALL revalidate the owned setup, pinned SHA, active document, scope and selected content alongside existing policy and effective settings. It SHALL hand only the matching launch snapshot to the supervised runner once. Failure SHALL release temporary storage without execution.

#### Scenario: Ref moves
- **WHEN** the inspected branch advances before validation or launch
- **THEN** both use the inspected SHA or fail closed without following the branch

#### Scenario: Equivalent visible review
- **WHEN** scope, configuration or selected content changes while visible target and gate names stay identical
- **THEN** launch rejects the mismatch without admission and requires fresh review

#### Scenario: Reviewed run
- **WHEN** unchanged scoped input is admitted and the original source becomes unavailable
- **THEN** the runner uses the accepted files and configuration without reacquisition or expansion of scope
