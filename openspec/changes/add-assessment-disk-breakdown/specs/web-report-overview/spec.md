# Spec Delta

## ADDED Requirements

### Requirement: Observed disk peak disclosure
Online and imported Overview SHALL keep the summary compact and provide keyboard-accessible EN/RU details at the observed total disk peak in both themes from 320 CSS pixels.

#### Scenario: Explain a sampled peak
- **WHEN** the reader opens details for a partial peak
- **THEN** all seven categories show accessible exact bytes with the peak context, coverage and explanation of other

#### Scenario: Missing versus zero
- **WHEN** one report has only a peak total and another includes all-zero details
- **THEN** the first preserves its total with details unavailable and the second displays measured zeros
