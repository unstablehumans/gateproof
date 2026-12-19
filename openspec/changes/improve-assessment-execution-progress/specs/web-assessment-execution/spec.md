## ADDED Requirements

### Requirement: Follow current checks and inspect history
The execution view SHALL show the confirmed baseline gate or each active scenario with its own current gate when present. It SHALL show localized timestamped summaries in service order with recorded durations, gate outcomes and distinct scenario verdicts. Users SHALL be able to suspend automatic scrolling and resume following the latest entry by keyboard.

#### Scenario: Parallel work after reload
- **WHEN** a recovered snapshot contains two checks with the same name and a third scenario preparing
- **THEN** each check appears with its own scenario and the third has no inferred gate
- **AND** subsequent snapshots remove stale checks without duplicating history

#### Scenario: Inspect history
- **WHEN** the reader scrolls back and new records arrive
- **THEN** the view avoids forcing the reader to the end or moving keyboard focus
- **AND** resuming follows the newest entry and truncation remains visible when older entries expire

#### Scenario: Interpret execution facts
- **WHEN** a gate exits with code 1 before the scenario verdict arrives
- **THEN** the log shows the recorded gate outcome without claiming detection or a scenario error
- **AND** switching between EN and RU relabels retained summaries without restarting the run
