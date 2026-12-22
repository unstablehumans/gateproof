# Spec Delta

## ADDED Requirements

### Requirement: Disk breakdown objects
API v1 SHALL allow optional resource_usage.disk.current_breakdown only on activity=1&resources=1 status and optional resource_usage.disk.peak_breakdown only in schema 2 reports. Each present object SHALL contain exactly acquisition_bytes, snapshot_bytes, workspace_bytes, dependency_cache_bytes, build_cache_bytes, temporary_bytes and other_bytes as nonnegative safe integers summing to the associated present current_bytes or peak_bytes. OpenAPI, examples and typed clients SHALL agree.

#### Scenario: Same total changes composition
- **WHEN** a newer observation redistributes bytes without changing the total
- **THEN** the revision advances and clients receive the new composition without SSE or log changes

#### Scenario: Invalid details
- **WHEN** details appear on memory, lack their total, contain extra or missing keys, unsafe values or a mismatched sum
- **THEN** validation rejects the payload while a valid total alone remains accepted
