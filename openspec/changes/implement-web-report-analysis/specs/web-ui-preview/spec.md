# Spec Delta

## ADDED Requirements

### Requirement: Interactive report analysis cases

UI Preview SHALL expose the shared report matrix, scenario table and
filters using selectable, deterministic synthetic reports. It SHALL
retain existing case links and cover mixed outcomes, sparse and ambiguous
gates, no gates and no scenarios. Reviewers SHALL be able to reach and
reset a zero-match state using the product controls in both languages and
themes without contacting a backend.

#### Scenario: Compare gates on an existing link
- **WHEN** a reviewer opens the published incomplete report link directly
- **THEN** the preview notice and case selection remain visible and REL-001 shows vet DETECTED and unit TIMEOUT
- **AND** choosing unit and DETECTED shows just REL-001 while the overview still includes REL-002

#### Scenario: Exercise sparse and empty cases
- **WHEN** the reviewer selects the partial cancellation case and then the additional analysis cases
- **THEN** the cancelled scenario retains CANCELLED and its recorded vet run has no supplied verdict
- **AND** the additional cases demonstrate missing and repeated gate runs, a report with scenarios but no gates and a retained report with no scenarios
- **AND** baseline failure and unavailable reports continue to omit analysis

#### Scenario: Recover from conflicting filters
- **WHEN** the reviewer chooses DETECTED and QLT in the multi-category case
- **THEN** both views show no matches and reset restores REL-001 and QLT-001
- **AND** switching locale or theme while filtered preserves the active selection

#### Scenario: Change case with filters active
- **WHEN** a reviewer filters one case, selects a different report and reloads its direct link
- **THEN** the new report starts unfiltered on selection and reload with its own rows and a matching case selector
- **AND** the review requires only the static preview assets and leaves no filter or report data in storage or the URL beyond the case location
