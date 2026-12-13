# Proposal

## Why

The Web team needs a stable way to build the mock API and assessment screens
while Phase 2 develops the shared report. Defining the exchange once lets
the mock, typed client and future server agree on success and failure cases.

## What Changes

- Define a versioned OpenAPI description for session access, project setup,
  assessment operations, event streaming and JSON reports.
- Specify refresh, disconnect, cancellation, expiry, safe diagnostics and
  report availability with synthetic examples.
- Derive a typed Web client from the contract. Verify schemas, examples
  and generated types in independent Web CI, including API-only changes.
- Record how the Web contract tracks the Phase 2 model and identify provisional
  fields for report views.

## Capabilities

### New Capabilities

- `web-api-contracts` — public Web request, response and event semantics,
  typed consumption and compatibility checks.

### Modified Capabilities

None. Existing Web foundation, configuration, engine, evaluation and
localization requirements continue to apply.

## Impact

- **Track.** [Phase 4A, W03](../../../../docs/product/implementation-roadmap.md)
  depends on archived W01. W02 is also archived. W04 and Phase 4B change 10
  will consume the contract. Change 10 also depends on Phase 2 change 07.
- **Requirements.** [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md)
  §§2, 4–6, 8–13, 16–18, 21, 23 and 25 cover the shared model, Web flow,
  native execution, privacy, localization and verification.
- **Ownership.** Phase 4A owns `api/` until Phase 4B starts, then the tracks
  coordinate API changes. Phase 2 owns the shared report in 04 and 07.
  Web adapts to that model. The engine owns evaluation and metrics.
- **Footprint.** The separate implementation PR will affect `api/`, `web/`
  including its lockfile and developer notes, Web CI and W03 task tracking.
  This planning PR contains only the OpenSpec change.

## Non-Goals

No Go, Core spec, CLI or Go CI changes. No server, runner, repository access,
MSW handlers, simulated lifecycle, product screens, session persistence or
integration with a live service. No changes to approved MVP requirements.
Real enforcement, cleanup and end-to-end acceptance remain in Phases 4B–4C.
