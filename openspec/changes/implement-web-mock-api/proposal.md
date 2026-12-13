# Proposal

## Why

W03 defines individual Web exchanges, including alternative outcomes for
the same assessment ID. Frontend contributors need to follow one coherent
run from review through replay, cancellation and report expiry without a
backend, repository or assessment tools.

## What Changes

- Offer an opt-in, local simulation of all W03 REST and SSE operations
  through the existing Web client and stream contract.
- Supply deterministic synthetic cases for setup, successful and interrupted
  runs, baseline failure, partial reports, lost responses and session loss.
- Check fixtures and actual exchanges against W03 in Web CI. Verify that
  production assets and preview exclude the mock.
- Document how contributors select, repeat and reset cases for W05–W08.

## Capabilities

### New Capabilities

- `web-mock-api` — reproducible Web API behavior for development and tests,
  including session isolation and production exclusion.

### Modified Capabilities

None. W04 consumes [web-api-contracts](../../../specs/web-api-contracts/spec.md)
and preserves the static Web shell.

## Impact

- **Track and prerequisite.** [Phase 4A, W04](../../../../docs/product/implementation-roadmap.md)
  follows archived W03. W01 and W02 are also archived. W02 and W04 unblock
  report and setup work after archive. No Phase 2 dependency.
- **Requirements.** [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md)
  §§4–6, 8–13, 16–18, 21, 23 and 25 inform the synthetic cases. Only
  integration with the real backend in 11–12 can verify live Web behavior.
- **Ownership.** Phase 4A owns Web tooling and `api/` until Phase 4B starts,
  then both tracks coordinate API changes. Phase 2 owns the shared report
  in 04 and 07. The engine owns applicability, evidence, verdicts and metrics.
- **Footprint.** This PR contains only W04 planning artifacts. After approval
  and merge, a separate PR will add Web development tooling, fixtures,
  tests and developer notes under `web/`, with W04 task tracking. Use the
  existing Web CI commands and leave the public contracts unchanged.

## Non-Goals

No product screens, demo delivery, browser recovery controller, general YAML
validator, scoring, live Git access, commands, backend, runner or production
session enforcement. No edits to Phase 2, Go, Core specs, Go CI, approved
requirements or post-MVP scope.
