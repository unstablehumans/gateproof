# Spec Delta

## MODIFIED Requirements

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
