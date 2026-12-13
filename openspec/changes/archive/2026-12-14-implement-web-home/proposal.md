# Proposal

## Why

Home explains three verdicts but leaves a team wondering what GateProof
tests and how to interpret a real finding. With W05c archived, visitors
can explore the report views before sharing a Git source or opening a
session.

## What Changes

- Explain the problem, purpose and baseline-first method on Home. Keep
  the verdict key and explain the limits of blocking and coverage.
- Provide separate actions to enter Online Assessment and explore a
  clearly labeled public Demo Report within that section.
- Use the existing report views with a fixed, fictional example. Allow
  filtering and inspection without session access, execution or download.
- Cover Home and the demo in the existing UI Preview and its tests in
  the same implementation PR.

## Capabilities

### New Capabilities

- `web-home` — understand the method, explore a public example and
  navigate to the existing assessment entry.

### Modified Capabilities

None. The two-section shell, protected assessment reports, project setup
and `web-ui-preview` keep their existing requirements.

## Impact

- [Phase 4A, Track A](../../../../docs/product/implementation-roadmap.md)
  follows archived W05c (#48) and its W01–W05b prerequisites. W06 is
  independent of Track B and W08. W-P supplies review tooling.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§1–4,
  7–9, 11–13, 16–19, 21, 23–25 and 28 govern content, report semantics,
  session boundaries, accessibility and verification.
- Track A owns Home, demo navigation, report presentation and their
  tests. Coordinate shell routes, translations, shared UI, Preview cases,
  browser checks and README edits with the coordinator. Track B owns
  setup and configuration. Phase 2 owns the shared report model and
  engine calculations. Phase 4A owns W03 until Phase 4B starts. Consume
  these contracts unchanged.
- This PR contains planning artifacts only. Implementation requires a
  separate PR after approval and merge.

## Non-Goals

Exclude setup changes, live inspection, assessment execution, backend
integration, report import, history, additional exports, CLI distribution,
a documentation section and public execution. Leave the Go stack, API,
generated client, product requirements and Pages workflow unchanged.
