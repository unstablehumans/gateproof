## ADDED Requirements

### Requirement: Live report acceptance

The production browser flow SHALL provide session-bound analysis and
full JSON export of real assessments compatible with offline CLI reading.

#### Scenario: Inspect and download
- **WHEN** the owner opens and reloads a real report, filters results and inspects a scenario
- **THEN** assessment identity, baseline, metrics, category, matrix verdict, evidence attribution and localized recommendation agree with the shared document
- **AND** a fresh authorized download preserves the entire report independent of filters or locale and the CLI reads it after the session ends

#### Scenario: Access boundaries
- **WHEN** another session opens the same URL or the owner session expires or ends
- **THEN** the service denies protected reads and the browser offers no protected data or download after known access loss
- **AND** a report already displayed clears on its deadline without requiring a reload

#### Scenario: Live bilingual accessibility
- **WHEN** a reviewer inspects the real report in EN and RU, both themes, mobile and desktop
- **THEN** report controls, evidence, technical values, focus and contrast remain usable with keyboard navigation
