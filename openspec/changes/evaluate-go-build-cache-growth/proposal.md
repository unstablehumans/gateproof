# Proposal

## Why

In #170 a two-worker Web assessment at `ea14d3c` grew on disk across scenarios and cleaned up successfully. The contribution of Go build artifacts to the observed peak remains unknown, even with the synthetic accounting checks in #178.

## What Changes

- Publish a reproducible native Web baseline with real Go compilation, controls for unchanged work and measurements of both retained growth and peak occupancy.
- If build cache growth matters, agree on savings and cost limits from the baseline before choosing an approach. Compare safe reuse or bounded retention with current behavior and ship only a verified improvement.
- Keep the existing policy if evidence is insufficient or no candidate qualifies. Document the contributor, uncertainties and follow-up.
- Exclude CLI cache changes, dependency policy changes, new settings, UI, telemetry, report fields and changes to concurrency or disk limits.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `assessment-resource-usage` defines comparable evidence for changes to private cache occupancy.
- `language-modules` constrains Go build artifact reuse and retention within a Web assessment.

## Impact

[Track O](../../../docs/product/assessment-progress-roadmap.md) follow-up #170 depends on archived O02 (#167) and `add-assessment-disk-breakdown` (#169, #178). Preserve [requirements](../../../docs/product/gateproof-mvp-requirements.md) §§8–9, 11, 13–14, 16–18 and 21–23.

Go integration owns cache decisions. Coordinate job lifetime with Backend, process boundaries with native execution, disk enforcement with Track S and scheduling with Core. Track O owns measurements. Existing API and Phase 2 reports stay unchanged.

The investigation is internal. If the selected change affects peak space or execution time, explain the measured trade-off in the [assessment guide](../../../docs/site/docs/assessment.md) and its Russian counterpart with Track D. Keep report interpretation unchanged.
