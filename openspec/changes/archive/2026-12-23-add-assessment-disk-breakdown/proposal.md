# Proposal

## Why

During a parallel Web run, disk use grew across scenarios even though cleanup succeeded. The O02 total alone cannot show whether private caches, concurrent copies or temporary files account for the growth.

## What Changes

- Offer compact, expandable current disk details during execution and the composition at the first observed maximum total in Report Overview.
- Account for allocated bytes once across owned categories, including an explicit remainder. Keep valid totals usable when details fail.
- Preserve peak details in full and partial CLI and Web reports, saved JSON, local import and offline HTML. Keep older files readable.
- Exclude Go cache investigation and optimization (#170), policy changes, histories, per-gate attribution, memory changes and interactive CLI output.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `assessment-resource-usage` partitions one observation and retains its peak composition.
- `assessment-backend` keeps details scoped to the authorized job through cleanup.
- `web-api-contracts` defines optional disk fields and validation.
- `web-mock-api` simulates changing composition and gaps.
- `web-assessment-execution` discloses current details and restores them on reconnect.
- `reporting` preserves peak composition in schema 2 and standalone output.
- `web-report-import` validates saved details locally.
- `web-report-overview` explains composition at the observed total peak.

## Impact

[Track O](../../../../docs/product/assessment-progress-roadmap.md) follow-up #169 builds on archived O02 (#167), including O01, Track S and Web reporting prerequisites. Preserve [requirements](../../../../docs/product/gateproof-mvp-requirements.md) §§8–9, 11, 13–14, 16–18 and 21–23.

Coordinate collection with Core, CLI, Track S, native execution and Go integration owners. Backend owns supervision and access. Backend and Web share OpenAPI and client changes. Phase 2 owns the report and saved readers. Web owns mock, import, rendering and localization. Coordinate [assessment](../../../../docs/site/docs/assessment.md) and [report](../../../../docs/site/docs/reports.md) guides, Russian counterparts and screenshots with Track D.
