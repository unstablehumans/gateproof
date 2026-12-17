# Spec Delta

## MODIFIED Requirements

### Requirement: Scope after inspection

Initial Web inspection SHALL remain configuration-neutral and report provisional targets and default availability. Validation SHALL use the inspected SHA and exactly one document. Explicit YAML SHALL replace the default before acquisition. Repository review SHALL resolve settings before extraction. Review SHALL offer only targets resolved by the same scoped binding rules as CLI preparation.

#### Scenario: Explicit recovery
- **WHEN** a repository with invalid YAML is successfully inspected and the user supplies a valid replacement
- **THEN** review applies only the replacement and discovery without a target returns scoped candidates without a launch ID

#### Scenario: Target outside selection
- **WHEN** the preliminary choice is absent from otherwise valid scoped candidates
- **THEN** validation returns AMBIGUOUS_TARGET and permits rediscovery without the choice

#### Scenario: Required input omitted
- **WHEN** validation encounters an unmet explicit include or an excluded active default
- **THEN** it returns INVALID_CONFIG without exposing raw paths or granting launch

#### Scenario: Configured service after inspection
- **WHEN** inspection lists the root and nested modules and repository or replacement YAML declares only `api` at `service1` under the root module
- **THEN** validation without a choice returns only `api` at `service1` without launch authorization
- **AND** selecting that ID validates its effective gates against the pinned revision

#### Scenario: Concealed module
- **WHEN** a configured service could have a nearer manifest hidden by source selection
- **THEN** review rejects the configuration without disclosing host paths or permitting launch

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

#### Scenario: Revalidate service identity
- **WHEN** launching a reviewed directory target
- **THEN** the runner receives the same configured ID, directory, owning module context and effective gates for the bound snapshot or launch fails before execution
