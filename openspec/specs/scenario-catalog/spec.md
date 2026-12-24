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

### Requirement: Complete built-in Go inventory

The embedded catalog SHALL provide exactly the 24 Go scenarios in MVP §6.
Each SHALL have the category given by its ID prefix, the severity below,
a version, applicable CWE, English and Russian descriptions and remediation
guidance, an applicability condition, a validated implementation, specific
evidence and automated test references. The catalog version SHALL distinguish
this set from the five-entry catalog.

#### Scenario: Inventory by category
- **WHEN** a caller enumerates the catalog
- **THEN** each row below has exactly the indicated defects and severities in suffix order

| Category | 001 | 002 | 003 |
| --- | --- | --- | --- |
| CRYPTO | weak password hash (high) | obsolete cipher (high) | predictable token randomness (high) |
| TLS | certificate verification disabled (critical) | obsolete TLS version (high) | sensitive data over HTTP (high) |
| SECRET | hardcoded API token (high) | hardcoded password (high) | synthetic private key (critical) |
| LEAK | sensitive log data (high) | sensitive OpenTelemetry data (high) | sensitive HTTP response (high) |
| INJ | SQL injection (critical) | command injection (critical) | path traversal (high) |
| REL | ignored error (medium) | absent HTTP timeout (medium) | unclosed HTTP response body (medium) |
| CONC | data race (high) | goroutine leak (medium) | unsafe concurrent map access (high) |
| QLT | unreachable code (low) | unused parameter (low) | empty error handling (medium) |

#### Scenario: Repeatable bilingual results
- **WHEN** the same catalog is queried for either supported locale
- **THEN** every ID has a description and a deterministic recommendation in that locale
- **AND** order, IDs, versions, severities, categories and evidence predicates remain identical

### Requirement: Built-in profile membership

Standard SHALL include all entries except LEAK-002, CONC-001, CONC-002 and
CONC-003. Extended SHALL include all 24. Custom SHALL permit any built-in
entry through the existing inclusion and exclusion rules. Optional scenarios
SHALL receive the same validation as Standard scenarios.

#### Scenario: Default and explicit standard
- **WHEN** selection is omitted or standard is requested without filters
- **THEN** the same 20 IDs are selected once each in ID order

#### Scenario: Optional entries and filters
- **WHEN** extended is filtered to CONC and LEAK-002 with CONC-002 excluded
- **THEN** the result is CONC-001, CONC-003, LEAK-002 in that order
- **AND** custom with the same filters yields the same result

#### Scenario: Standard cannot be widened
- **WHEN** a standard selection includes only CONC-001
- **THEN** the effective selection is empty and preparation rejects it before baseline

### Requirement: Dependency-aware applicability

LEAK-002 SHALL require a declared OpenTelemetry trace API dependency in
the selected Go target. Other built-ins SHALL require no third-party
modules. Applicability SHALL be independent of configured gates. A selected
inapplicable entry SHALL retain its reason and have no mutation or scenario
gate runs.

#### Scenario: Missing dependency on a nested target
- **WHEN** only a sibling module declares the trace API and the selected module lacks it
- **THEN** LEAK-002 is NOT_APPLICABLE with reason `missing_otel_trace` and excluded from applicable counts

#### Scenario: Dependency available without a matching gate
- **WHEN** the selected target declares a supported trace API and compiles with it but the sole configured gate checks formatting
- **THEN** LEAK-002 is applicable and a successful run with no evidence yields MISSED

#### Scenario: Dependency resolution fails
- **WHEN** the declared dependency cannot be resolved during validation
- **THEN** the failed check is reported explicitly without scenario gate evidence or a MISSED verdict

### Requirement: Reproducible single defects

Every built-in SHALL add one logical defect through deterministic,
target-relative files. Each SHALL have clean and defective reference cases
demonstrating the intended difference without unrelated errors. Secret and
sensitive inputs SHALL be synthetic and unusable as credentials. Injected
fixtures SHALL require no access to live services or host secrets.

#### Scenario: Repeat at root and nested targets
- **WHEN** each applicable entry is applied twice to fresh copies of the same target
- **THEN** its relative file set and bytes agree and the defective reference contains the intended defect absent from its clean counterpart
- **AND** neither the original nor a subsequent scenario contains the added files

#### Scenario: Collision
- **WHEN** an added path already exists
- **THEN** application fails without overwriting it or running scenario gates

#### Scenario: Tampering
- **WHEN** a rendered file is missing or altered before validation
- **THEN** the defect fails verification and the scenario is INVALID without gate runs
- **AND** mismatch errors identify the path without disclosing expected or actual file bytes

#### Scenario: Synthetic material
- **WHEN** SECRET, LEAK or TLS-003 is rendered with different project and host credentials
- **THEN** identical synthetic data is produced independently of those inputs
- **AND** no real credential, usable private key or outbound transmission is required

### Requirement: Controlled concurrency reproduction

Each CONC entry SHALL include a bounded, repeatable way to exercise the
defect in a disposable copy. Reproduction SHALL distinguish conflicting
accesses, a stranded worker and unsafe shared map access from their corrected
controls. It SHALL NOT rely on a process crash, a timeout or a lucky schedule.
GateProof SHALL NOT add an implicit test gate.

#### Scenario: Concurrency references
- **WHEN** the controlled reference checks run repeatedly
- **THEN** CONC-001 exposes a data race, CONC-002 demonstrates a worker left waiting after shutdown, and CONC-003 demonstrates independent access to the same map without shared exclusion
- **AND** each repaired control removes its signal and all workers and processes are reclaimed

#### Scenario: No dynamic gate configured
- **WHEN** the configured gates only perform static analysis
- **THEN** applicable CONC entries still undergo validation and only configured gates can provide evidence

### Requirement: Specific evidence for every built-in

Each built-in SHALL require a fresh normalized finding at the injected
location with a defect-specific rule or diagnostic. An umbrella linter
name, a test name alone, a bare stack frame, an unrelated failure, internal
validation or an exit code alone SHALL NOT establish detection.
Scanner diagnostics SHALL start with the expected code and a supported
defect description after any recognized tool prefix. Incidental mentions
and conflicting rules SHALL NOT count.

#### Scenario: Matched finding in a nested module
- **WHEN** a gate reports the expected diagnostic at the anchored file and it was absent from baseline
- **THEN** the evidence counts toward BLOCKED or DETECTED according to that gate's declared criteria

#### Scenario: False attribution rejected for every ID
- **WHEN** a finding has the correct identity elsewhere, the wrong identity in the added file, or is identical to a baseline finding
- **THEN** it contributes no evidence even on a blocking exit
- **AND** a different gosec rule in the TLS-001 file cannot establish certificate verification failure

#### Scenario: Incomplete execution
- **WHEN** the sole gate times out, overflows or returns unusable findings input
- **THEN** the result is incomplete and cannot be BLOCKED, DETECTED or MISSED

#### Scenario: Configuration failure mentions the expected scanner code
- **GIVEN** CRYPTO-002 with a clean baseline and a text gate declaring success 0 and blocking 1
- **WHEN** the gate exits 1 with only `internal/gateproof/crypto002/defect.go:4:1: cannot load rule G502: configuration error (config)`
- **THEN** the gate supplies no matching evidence and receives neither BLOCKED nor DETECTED credit

#### Scenario: Diagnostic identity is contradicted or only quoted
- **WHEN** a finding at the same location quotes or negates `G502: Blocklisted import crypto/des`, reports `G502: configuration error`, or pairs the genuine message with an unrelated rule
- **THEN** it contributes no evidence on either success or blocking exit

#### Scenario: Genuine diagnostic survives normalization
- **GIVEN** a fresh finding at the CRYPTO-002 file
- **WHEN** the gate reports `G502: Blocklisted import crypto/des: weak cryptographic primitive (gosec)` or its supported shorter form `G502: Blocklisted import crypto/des (gosec)`
- **THEN** the gate receives BLOCKED on a declared blocking exit and DETECTED on success
- **AND** public evidence identifies the matched diagnostic without exposing the raw message
