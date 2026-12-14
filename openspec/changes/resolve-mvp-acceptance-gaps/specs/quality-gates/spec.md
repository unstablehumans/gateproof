## ADDED Requirements

### Requirement: SARIF findings input

The adapter registry SHALL provide `sarif` for direct, located SARIF
2.1.0 results from a configured findings stream or file. It SHALL not
fetch external content or infer detection from process status.

#### Scenario: Located findings
- **WHEN** a valid report supplies multiple runs with rule identifiers, messages and physical file and line locations
- **THEN** the adapter preserves order, rule, text, primary line, normalized path and gate executable through the shared findings model
- **AND** an explicit empty results list yields no findings

#### Scenario: Unusable input
- **WHEN** input is malformed, unsupported, ambiguous, externally referenced, suppressed or reports an unsuccessful invocation
- **THEN** normalization fails without disclosing raw content or counting a successful evaluation

### Requirement: Reliable gate report interpretation

Structured adapters SHALL reject malformed results without crediting a
miss. Module-aware diagnostics SHALL distinguish target root from scope.

#### Scenario: Invalid entries and suffixes
- **WHEN** gitleaks or golangci-lint input includes null or incomplete issues or unexpected trailing content
- **THEN** the adapter rejects the report while valid empty lists and the pinned lint summary remain supported

#### Scenario: Nested command
- **WHEN** a gate runs below a selected target and reports a package-relative diagnostic or a trimmed module path
- **THEN** the location resolves once from that target root, retaining scope fallback for unrelated packages

### Requirement: Split diagnostic identity

The SARIF adapter SHALL support separately supplied gosec rule IDs and
diagnostic text without attributing another defect sharing the same ID.

#### Scenario: Distinct TLS findings
- **WHEN** G402 and its diagnostic text occur in separate fields on the expected file
- **THEN** the certificate check diagnostic matches TLS-001 and the minimum version diagnostic matches TLS-002
- **AND** exchanging the messages or supplying an unrelated G402 diagnostic gives no matching evidence
