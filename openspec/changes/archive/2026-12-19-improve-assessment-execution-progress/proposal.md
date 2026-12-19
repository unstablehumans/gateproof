## Why

During a long gate the Web execution log can stay at RUNNING with no
indication of which check is active. The current single gate field cannot
associate concurrent checks with their scenarios after a reload.

## What Changes

- Track O01 of the [assessment progress roadmap](../../../../docs/product/assessment-progress-roadmap.md)
  follows archived W08, 10, 11 and 12 and builds on the parallel scheduler
  and S04 workspace lifecycle. See [requirements](../../../../docs/product/gateproof-mvp-requirements.md)
  §§8–9, 11, 16–18 and 21–23.
- Show confirmed baseline and per-scenario gate activity, including
  parallel runs, in the existing Web execution view.
- Add localized timestamped summaries with recorded outcomes and durations,
  bounded recovery and a way to pause and resume following the log.
- Preserve verdicts, reports, CLI output and access rules. Resource
  collection and display belong to O02. Exclude live timers and raw streams.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `assessment-engine`: publish confirmed mutation and gate activity.
- `assessment-backend`: maintain protected current work and a safe history.
- `web-api-contracts`: represent activity and timed summaries in status and replay.
- `web-assessment-execution`: display concurrent work and a readable log.
- `web-mock-api`: reproduce activity, interruption and recovery.

## Impact

Core and native execution own progress signals. Backend owns runner
transport and snapshots. Backend and Web jointly own OpenAPI, SSE and
the typed client. Web owns fixtures, EN/RU presentation and tests.
Coordinate the progress section of `docs/site/docs/assessment.md`, its
Russian translation and screenshots with Track D. No new service or
persistent history is required.
