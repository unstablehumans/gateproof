## ADDED Requirements

### Requirement: Recover from repository policy denial

The editor SHALL let a user explicitly load the documented two-scenario
go vet example for a selected repository-root Go target after repository
configuration policy denial without a scenario override. It SHALL explain
the scope in both languages and retain all server checks.

#### Scenario: Explicitly choose an example
- **WHEN** the user chooses the example and confirms replacing any nonempty draft
- **THEN** the example is editable and unvalidated with no automatic request or launch
- **AND** a fresh successful review, trust acknowledgment and launch action are required

#### Scenario: Preserve the draft or reject the replacement
- **WHEN** the user cancels replacement or the target or selection is ineligible
- **THEN** no automatic substitution occurs
- **AND** if the example itself is denied, the user can edit it and execution stays unavailable
