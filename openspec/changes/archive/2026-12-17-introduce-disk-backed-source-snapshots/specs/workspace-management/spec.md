# Spec Delta

## ADDED Requirements

### Requirement: Bounded allocation and verification
The workspace manager SHALL control destination, identity and release for every allocation. Copy and verification SHALL stream through bounded buffers with cancellation checks. Verification SHALL compare the exact regular file set and bytes against the immutable capture plus disjoint planned additions.

#### Scenario: Concurrent independent copies
- **WHEN** independent consumers request the same large snapshot
- **THEN** each receives a private complete tree and payload memory per operation stays bounded as selected bytes grow

#### Scenario: Verification detects drift
- **WHEN** a file is missing, extra, linked, truncated, extended or changed at a chunk boundary
- **THEN** verification fails before the dependent command can start

#### Scenario: Untrusted allocation
- **WHEN** creation returns a substituted root or an interrupted copy leaves a partial destination
- **THEN** the manager rejects the allocation without fallback, attempts cleanup only of owned data and reports cleanup failures
