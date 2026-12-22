# Spec Delta

## ADDED Requirements

### Requirement: Disk allocation by category
Each valid CLI or Web disk observation SHALL partition the same allocated bytes across acquisition, snapshot, active workspaces including executor copies, private dependency caches, private build caches, temporary files and an explicit other category whenever attribution succeeds. Collection SHALL stay within existing observation limits and expose no paths or identities.

#### Scenario: Concurrent ownership
- **WHEN** two workspaces overlap, private caches grow and command scratch disappears
- **THEN** each available breakdown sums exactly to that observation's total, includes unclassified owned bytes in other and excludes host caches, reservations and writes already removed

#### Scenario: Shared blocks
- **WHEN** one file has several internal hard links
- **THEN** its allocation counts once in the common category or once in other if categories differ, independent of traversal order

#### Scenario: Unsafe scope
- **WHEN** a link count cannot be resolved within the owned roots or a pinned root changes
- **THEN** the aggregate and breakdown for that pass are unavailable

#### Scenario: Detail failure
- **WHEN** a valid aggregate survives a classification failure
- **THEN** current details are absent and aggregate coverage, memory, admission, cleanup, verdicts and exit behavior remain unaffected

### Requirement: Composition of the first maximum
The system SHALL retain the optional composition of the first valid observation attaining the largest observed disk total.

#### Scenario: Staggered peaks
- **WHEN** workspace and cache values in MiB are (80,10), (20,70) then (5,60) with all other values zero
- **THEN** peak is 90 with (80,10) and current is 65 with (5,60)

#### Scenario: Missing details at a higher peak
- **WHEN** a detailed peak is exceeded by a reading without details followed by a detailed tie
- **THEN** the new peak has no breakdown and current uses the tie's details

#### Scenario: Zero and gap
- **WHEN** a fully measured zero is followed by a failed disk pass
- **THEN** current and its details clear while the partial peak retains zero and seven measured zeros
