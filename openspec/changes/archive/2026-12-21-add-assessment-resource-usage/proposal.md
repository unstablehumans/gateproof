# Proposal

## Why

O01 shows what is running. To size a similar assessment, users also need observed memory and disk demand across concurrent work. Workspace admission charges cannot answer that question.

## What Changes

- Measure one CLI or Web assessment locally from acquisition through cleanup, including engine, runner, descendants and private storage. Distinguish sampled peaks, gaps and measured zero.
- Show current and peak totals every second in Web, recover them after reconnect and keep samples out of progress history.
- Preserve observed peaks in full and partial shared reports, saved JSON, Web Overview, local import and standalone HTML. Keep older reports readable.
- Leave interactive CLI progress, limits, scoring and retention unchanged. Exclude per-gate breakdowns, charts, external telemetry and host monitoring.

## Capabilities

### New Capabilities

- `assessment-resource-usage` defines ownership, measurement and aggregation.

### Modified Capabilities

- `assessment-backend` maintains a single protected record across launch, dispatch and cleanup.
- `web-api-contracts` defines opt-in snapshots and report compatibility.
- `web-mock-api` exercises sampling and recovery.
- `web-assessment-execution` displays live totals.
- `reporting` preserves peaks and coverage through saved reports and offline rendering.
- `web-report-overview` explains observed peaks.
- `web-report-import` validates and preserves local measurements.

## Impact

[Track O, O02](../../../../docs/product/assessment-progress-roadmap.md) follows archived O01 (#165), Web execution and reporting, and S02–S04. Preserve [requirements](../../../../docs/product/gateproof-mvp-requirements.md) §§8–9, 11, 13–14, 16–18 and 21–23.

Coordinate lifecycle hooks with Core and CLI, process identity with native execution, and storage observations with Track S. Backend owns gpweb supervision and authorization. Backend and Web jointly own OpenAPI and generated types. Phase 2 owns the shared report and readers. Web owns fixtures, import, rendering and localization. Coordinate EN/RU updates to [assessment](../../../../docs/site/docs/assessment.md) and [reports](../../../../docs/site/docs/reports.md), their translations and screenshots with Track D.
