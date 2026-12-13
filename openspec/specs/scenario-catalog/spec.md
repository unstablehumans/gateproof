# scenario-catalog Specification

## Purpose

Owns the versioned, embedded scenario catalog: the data model describing defect scenarios and their implementations, and deterministic queries over it.

## Requirements

### Requirement: Scenario data model

Each scenario SHALL carry a stable identifier, a version, a description, a category, a severity, a CWE identifier where applicable, applicability conditions, at least one implementation, an evidence specification, recommendations, and references to automated tests. Scenario identifiers SHALL be unique in the catalog, and required fields SHALL be validated at load time.

#### Scenario: Duplicate identifier rejected
- **WHEN** the catalog is loaded with two scenarios sharing an identifier
- **THEN** loading fails with an explicit error naming the identifier

#### Scenario: Missing required field rejected
- **WHEN** a scenario lacks a required field
- **THEN** catalog validation fails with an explicit error naming the field

### Requirement: Multiple implementations per scenario

A scenario SHALL support several language-specific implementations plus at most one language-agnostic implementation. Implementation selection SHALL prefer the implementation for the target's language; when none exists, the language-agnostic implementation SHALL be used; when neither exists, the scenario SHALL be reported not applicable for that target.

#### Scenario: Language-specific implementation preferred
- **WHEN** a target's language has a specific implementation for a scenario
- **THEN** that implementation is selected for the target

#### Scenario: Agnostic fallback
- **WHEN** no implementation exists for the target's language and a language-agnostic implementation exists
- **THEN** the language-agnostic implementation is used

#### Scenario: No applicable implementation
- **WHEN** neither a language-specific nor a language-agnostic implementation exists for the target's language
- **THEN** the scenario is reported as not applicable for that target

### Requirement: Embedded deterministic catalog

The scenario catalog SHALL be embedded in the binary and versioned as a whole. Queries by identifier, category, severity and selection profile SHALL return stable content and order for the same binary.

#### Scenario: Repeated queries are stable
- **WHEN** the same catalog is queried twice with the same filter
- **THEN** both results contain identical entries in identical order

#### Scenario: Catalog version is exposed
- **WHEN** a report or interface needs the catalog version
- **THEN** the catalog provides its version identifier

### Requirement: Adding scenarios does not change the core

Adding a scenario to the catalog SHALL NOT require modifications to core engine packages.

#### Scenario: Scenario addition is data-only
- **WHEN** a new scenario is added to the catalog
- **THEN** core engine packages remain unchanged

### Requirement: Target-relative scenario paths

Scenario implementation file paths and evidence file predicates SHALL be
declared relative to the selected target's root and SHALL be valid relative
paths at load time. Implementation paths SHALL be anchored at the selected
target's root when a mutation is applied, and evidence file predicates SHALL be
anchored at the same root when findings are matched, so that injected files and
evidence correspond for any detected target location.

#### Scenario: Nested target injection
- **WHEN** a scenario implementation declares `internal/defect/defect.go` and runs against a target rooted at `services/api`
- **THEN** the mutation adds the file at `services/api/internal/defect/defect.go`

#### Scenario: Evidence matches in a nested target
- **WHEN** a gate reports a finding on the injected file inside the nested target
- **THEN** the finding satisfies the scenario's evidence file predicate

#### Scenario: Root target
- **WHEN** the same scenario runs against a target at the workspace root
- **THEN** the file is added at `internal/defect/defect.go` and evidence matches findings there

#### Scenario: Invalid path rejected at load
- **WHEN** a scenario declares an implementation path or evidence file predicate that is not a valid relative path
- **THEN** catalog validation fails naming the scenario and the field
