# Spec Delta

## ADDED Requirements

### Requirement: Configuration reference

Readers in both languages SHALL be able to create and validate a
configuration for a supported project. The reference SHALL cover the
available v1 fields, required combinations, defaults, limits, repository
and target binding, override precedence and Web policy constraints.

#### Scenario: Configure a module
- **WHEN** a reader starts from the CLI template or replaces a configuration in Web
- **THEN** they can choose the file, target, gates, selection, execution limits and reporting settings and check the effective configuration
- **AND** they know which checks still require actual execution

#### Scenario: Correct invalid settings
- **WHEN** validation rejects a field, reference or command
- **THEN** the reader can distinguish configuration errors from policy restrictions and take an appropriate next step without bypassing policy

### Requirement: Verified gate recipes

The site SHALL provide linked, reusable EN/RU examples for the supported
gate integrations, including all registered adapters. It SHALL explain
prerequisites, native execution, working directory, arguments, timeout,
finding source, success and blocking criteria and how to verify results.

#### Scenario: Connect an existing check
- **WHEN** a reader chooses a tool or custom output format
- **THEN** they can copy a complete example, validate it and follow the documented check on a trusted synthetic project
- **AND** verification compares each recipe with GateProof and records the actual outcome

#### Scenario: Avoid false conclusions
- **WHEN** a report is missing, malformed or unrelated to the injected defect
- **THEN** the guide explains how to check the adapter and output and why an exit code alone cannot establish detection
- **AND** the example verifier rejects invalid configurations without executing their gates
