# Proposal

## Why

The W05b matrix shows REL-001 as DETECTED with a timeout on another
gate. A reviewer still needs the finding that supports detection, the
individual run facts and the recommended fix. The session deadline limits
how long the reviewer can retrieve the full JSON report.

## What Changes

- Let reviewers inspect a scenario from the existing report table. Keep
  each run, attributed or unattributed evidence and the localized
  recommendation together, including in retained partial reports.
- Offer an explicit, session-checked download of the same complete JSON
  document even when the analysis is filtered.
- Cover the new states in the existing static UI Preview with shared Web
  components, synthetic cases and browser checks in the implementation PR.

## Capabilities

### New Capabilities

- `web-evidence-details` — inspect reported gate results, evidence and
  recommendations and download the authorized JSON report.

### Modified Capabilities

None. W05a access and W05b filters remain in force. The existing
`web-ui-preview` requirements already cover new views and states.

## Impact

- [Phase 4A, Track A](../../../../docs/product/implementation-roadmap.md)
  starts W05c after archived W05b (#40) and its W01–W05a prerequisites.
  W-P (#34) supplies review tooling. W07a proceeds independently.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§8–9,
  11–13, 16–18, 21, 23 and 25 govern the report, access and verification.
  Phase 4C owns live acceptance.
- Track A owns the report UI and its tests. Coordinate report translations,
  Preview cases and checks and contributor notes with the coordinator
  and Track B. Track B owns assessment setup.
- Phase 2 owns the shared report model (04 and 07). The engine owns
  evidence matching, verdicts and metrics. Phase 4A owns the API until
  Phase 4B starts, then coordinates with Backend. Consume W03 unchanged.
- This PR contains planning artifacts only. Implementation requires a
  separate PR after approval and merge.

## Non-Goals

Exclude new routes, report history or import, additional export formats,
source browsing, client evaluation, raw logs, Home and demo (W06), setup
and execution (W07–W08), backend and post-MVP work. Leave Phase 2, Go,
contracts, generated clients, workflows and approved requirements unchanged.
