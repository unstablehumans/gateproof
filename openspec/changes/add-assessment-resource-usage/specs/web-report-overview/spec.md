## ADDED Requirements

### Requirement: Observed demand in Overview
Online and imported Report Overview SHALL show both observed peaks with accessible localized units and coverage, explaining shared RSS and the possibility of missed spikes.

#### Scenario: Different coverage
- **WHEN** memory has gaps and disk has a valid zero
- **THEN** the memory peak is labeled partial and disk shows zero independently of assessment completeness

#### Scenario: No data
- **WHEN** an older report lacks measurements or a metric was never observed
- **THEN** Overview indicates unavailability without implying zero
