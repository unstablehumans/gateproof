## ADDED Requirements

### Requirement: Live Online Assessment

The production SPA SHALL complete Online Assessment against the trusted
service and separate runner for public and approved private Git sources
with no simulated assessment, execution or API response.

#### Scenario: Real launch and recovery
- **WHEN** a user inspects an approved Git revision, selects a target, reviews valid YAML and selection, acknowledges native execution and launches
- **THEN** the real service pins the commit and the browser follows baseline, progress and masked output through terminal status with access to the retained report
- **AND** refreshing during the run recovers the same assessment without a second launch

#### Scenario: Private project
- **WHEN** the server reads an approved private repository requiring read-only authentication
- **THEN** anonymous access fails and the authorized run succeeds without exposing Git credentials to the browser or gates

#### Scenario: Refusal and recovery
- **WHEN** source authorization or configuration validation fails
- **THEN** the user can correct the input before execution and the rejected input starts no job

#### Scenario: Cancellation and cleanup
- **WHEN** the browser cancels active work and ends its session
- **THEN** the browser shows confirmed termination, protected recovery stops, and the service releases processes and source data

#### Scenario: Bilingual operation
- **WHEN** the live execution flow runs with EN and RU, both themes and desktop and mobile layouts
- **THEN** focus, labels, contrast and layout remain usable by keyboard from 320 CSS pixels
