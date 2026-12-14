## ADDED Requirements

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
