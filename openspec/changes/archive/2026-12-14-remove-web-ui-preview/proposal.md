# Proposal

## Why

Each screen currently requires a second set of synthetic states, a static
build and a public deployment. The maintainer has retired this review
workflow because of its ongoing cost. Contributors can exercise the
application locally with the existing W04 mock API.

## What Changes

- **Breaking for reviewers** — retire Web UI Preview, its public links,
  case selector, synthetic transports, tests specific to that tooling,
  build, deployment and verification jobs. Disable this repository's
  GitHub Pages site after the removal reaches main.
- Make `pnpm dev:mock` the primary manual workflow. Keep one product SPA
  with the public Demo Report and session-bound assessment reports.
  Remove injection points used exclusively by Preview.
- Preserve product coverage by moving unique assertions to product tests
  before removing their former host. Keep independent Web CI, Playwright,
  visual inspection of screenshots and independent review.
- Update contributor instructions, the roadmap and bilingual Web guidance.
  Future Phase 4A changes have no Preview or publishing tasks.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-ui-preview` — remove all nine requirements and retire this capability.
- `web-frontend` — require a single application, local manual review and
  product verification without publication.

## Impact

- [Phase 4A](../../../../docs/product/implementation-roadmap.md), shared tooling
  change after W06 (#55) and W07b (#56) archives. The maintainer placed it
  before W07c. W07c waits for this archive. W08 still requires archived
  W05c and W07c.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§10–13,
  16–19, 21, 23 and 25 remain unchanged. The local mock cannot establish
  backend acceptance for Phase 4C.
- The coordinator owns integration, Web CI, GitHub Pages settings and
  shared documentation. Track A owns the shell, Home and reports.
  Track B owns setup and the editor. Phase 4A retains the W03 contract,
  generated client and W04 simulator. Phase 2 owns the shared report model.
- Planning only. A separate implementation PR follows approval and merge.
  Archive requires explicit maintainer permission.

## Non-Goals

No replacement gallery, hosted build, fixture selector, public API,
new mock mode, execution UI, alternative deployment or product redesign.
Leave Go, Phase 2, the API, engine evaluation and approved requirements
unchanged. Retain the historical OpenSpec archives.
