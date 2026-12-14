# Spec Delta

## ADDED Requirements

### Requirement: Feature instructions ship with behavior

Repository and OpenSpec instructions SHALL direct feature owners to name
affected guides in proposals, plan documentation and verification tasks,
and update both languages in the same implementation PR as user-visible
behavior. Such updates SHALL leave the Track D slot available.

#### Scenario: A feature precedes its chapter
- **WHEN** a feature changes a user task that has no guide
- **THEN** the owner plans a focused pair of linked pages, coordinates shared material and verifies the steps against the feature
- **AND** review includes the results, applicable Docs checks and inspected visual evidence where useful

#### Scenario: No reader impact
- **WHEN** a change affects only internal implementation
- **THEN** the instructions allow the owner to proceed without creating a user guide

### Requirement: Task-page template

Contributors SHALL have a reusable template outside the published site
that guides readers from prerequisites through steps to an observable
outcome and recovery. It SHALL explain pairing languages and preserving
technical values.

#### Scenario: Prepare a new page
- **WHEN** a contributor follows the template for a task supported by CLI and Web
- **THEN** they can present both paths under that task, use synthetic examples and identify what to check before review
- **AND** readers see no author prompts in navigation or search

### Requirement: Reproducible documentation examples

Local checks and Docs CI SHALL compare published code blocks in each
language with shared, nonempty synthetic examples, verify matching
example references and validate YAML and JSON syntax. The check SHALL
read only designated examples and SHALL NOT execute snippets.

#### Scenario: Equivalent examples
- **WHEN** the paired pages use the same checked examples, including a block nested inside a list
- **THEN** verification passes despite translated prose or different line endings

#### Scenario: Example drift
- **WHEN** a reference is absent, mismatched or unsafe, a fixture is missing or blank, a block differs, or structured input is malformed
- **THEN** verification fails with the page and offending location or reference without printing the example body

#### Scenario: Unsafe example
- **WHEN** a reference attempts path traversal or follows a symbolic link outside the examples directory
- **THEN** verification rejects it before reading the target
- **AND** commands shown in a block never run
