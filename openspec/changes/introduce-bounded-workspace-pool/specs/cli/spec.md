# Spec Delta

## ADDED Requirements

### Requirement: Scan storage policy
Local and remote scans SHALL apply trusted storage limits before acquisition, account for persistent host caches separately and preserve them during cleanup. Storage exhaustion SHALL produce a safe localized operational diagnostic without contaminating machine output.

#### Scenario: Insufficient space
- **WHEN** a scan cannot reserve its first working tree
- **THEN** no gate starts, the CLI exits with code 4 and EN or RU diagnostics identify insufficient space without private paths or secrets

#### Scenario: Warm host caches
- **WHEN** a scan reuses external module and build caches
- **THEN** their contents are excluded from job-owned charges and cleanup while their effect on available filesystem space remains effective
