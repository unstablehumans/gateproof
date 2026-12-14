# Proposal

## Why

Online Assessment can validate YAML and discover targets, but users cannot
see which scenarios and gates the service selected or adjust that choice.
W07c completes setup before W08 introduces execution.

## What Changes

- Let users open the versioned built-in catalog after project inspection.
  Show localized scenario descriptions, applicability conditions and
  available profiles and categories.
- Keep the configuration's selection by default. Allow an explicit replacement
  using a profile and category and scenario ID inclusions and exclusions.
  Preserve the active document and validate only on request.
- Show the service's effective settings for the pinned project. Distinguish
  discovery, missing inputs and a reviewed target. Invalidate outdated
  results and explain correction, retry and access loss.
- Verify the product in EN/RU and both themes, including keyboard use,
  narrow screens, failure recovery and private data handling.

## Capabilities

### New Capabilities

- `web-scenario-selection` — explore the catalog, choose scenarios and
  review effective configuration in Online Assessment.

### Modified Capabilities

- `web-configuration-editor` — allow the existing validation action to
  submit a selection override only when the user explicitly chooses one.
  Today it must always omit the override.

## Impact

- [Phase 4A, Track B](../../../../docs/product/implementation-roadmap.md#track-b--assessment-setup)
  follows archived W07b and `remove-web-ui-preview` (PRs #56 and #61).
  Track A is archived. W08 waits for archived W05c and W07c.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§4–6,
  9–10, 16–18, 21, 23 and 25 cover selection, configuration, policy,
  accessibility and verification. Phase 4A uses synthetic data. Changes
  10 and 11 own server enforcement and live assessment integration.
- Track B owns `web/src/setup/`, setup messages in `shared/i18n/messages.ts`,
  related product tests and the setup walkthrough in `web/README.md`.
  Coordinate any additional shared edits with the Web lead. Reuse shared
  controls, routing, the typed client and mock unchanged. Phase 4A owns
  the API until coordination with Backend in Phase 4B. Phase 2 owns the
  shared report model.
- Only OpenSpec planning artifacts belong in this PR. Implementation follows
  approval and merge in a separate PR.

## Non-Goals

Exclude execution, acknowledgment, progress, persistence, new routes,
hosted review, catalog authoring, client-side YAML parsing, policy or
applicability decisions and evaluation. Leave requirements, Core, Go,
Phase 2, reports, API contracts, generated files and dependencies unchanged.
