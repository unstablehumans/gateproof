# Proposal

## Why

A completed assessment can have 100% scenario coverage and still contain
incomplete evidence collection. The W04 sample also includes a high severity
miss. Reviewers need to see what ran, which outcomes the engine confirmed
and where coverage is uncertain before drilling into individual gates.

## What Changes

- Present a read-only report within Online Assessment for an existing
  session. Show the assessed revision, target, profile, versions, duration,
  baseline, terminal state and access deadline.
- Show supplied counts, rates, category summaries, completeness and high
  and critical escapes. Distinguish misses from detections without blocking,
  unavailable rates from zero and missing summaries from empty ones.
- Reuse the W02 bilingual, responsive shell. Verify against the W03 contract
  and W04 synthetic runs, including cancellation and failed baseline.

## Capabilities

### New Capabilities

- `web-report-overview` — session-bound presentation of assessment facts,
  baseline, effectiveness, coverage and high and critical escapes.

### Modified Capabilities

None. Consume `web-frontend`, `web-design-system`, `web-localization`,
`web-api-contracts` and `web-mock-api` unchanged.

## Impact

- [Phase 4A, W05a](../../../../docs/product/implementation-roadmap.md) follows
  archived W02 and W04. W01 and W03 are archived too. Phase 2 progresses
  independently.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§4–5,
  8, 11–13, 16–18, 21, 23 and 25 guide this change. Live acceptance belongs
  to integration changes 11–12.
- Phase 4A owns `web/` and owns `api/` until Phase 4B starts, then both
  tracks coordinate API changes. Phase 2 owns the shared report in 04
  and 07. The engine owns evidence, applicability, verdicts and metrics.
- This PR contains only W05a planning artifacts. After approval and merge,
  a separate implementation PR will cover Web UI, tests, developer notes
  and W05a task tracking. No changes to contracts or generated schemas.

## Non-Goals

W05b owns the matrix, scenario table and filters. W05c owns per-scenario
gate details, evidence, recommendations and JSON download. W06 owns Home
and the demo. W07–W08 own setup, launch, progress, cancellation, recovery,
session lifecycle and transition into Report. Exclude backend work, client
scoring, new metrics, history, post-MVP features and edits to Phase 2,
Go, Core specifications, CI, product requirements or the roadmap.
