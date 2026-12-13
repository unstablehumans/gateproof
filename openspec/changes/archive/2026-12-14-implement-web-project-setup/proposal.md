# Proposal

## Why

Online Assessment currently stops at an empty state. A user needs to
confirm which commit a Git ref resolves to and which project target to
assess before configuring an assessment.

## What Changes

- Add an explicit project setup action in Online Assessment. Accept an
  HTTPS Git URL and optional branch, tag or commit SHA. Keep entry and
  editing available without a backend.
- Inspect an approved source in a session through the existing Web API.
  Show the resolved SHA, repository configuration availability and
  discovered targets. Let the user select one target using server-supplied
  language capabilities.
- Handle invalid input, unsupported languages, denied sources, unavailable
  sessions and stale responses safely. Support keyboard use, EN/RU and
  both themes at widths from 320 CSS pixels.
- Cover the same UI and states in the existing static Preview and browser
  tests as part of the implementation PR.

## Capabilities

### New Capabilities

- `web-project-setup` — inspect a Git source and select one discovered
  target for its resolved revision.

### Modified Capabilities

None. The existing Web API, mock, design system, localization and
UI Preview requirements already cover their parts of this flow.

## Impact

- [Phase 4A, Track B](../../../../docs/product/implementation-roadmap.md#track-b--assessment-setup)
  starts W07a after archived W02 and W04, including W01 and W03.
  W05c and W06 proceed independently in Track A. W07b waits for W07a
  archive with explicit user approval.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§4–5,
  16–18, 21, 23 and 25 govern discovery, session access, presentation and
  verification. This phase uses synthetic sources. Changes 10–11 own
  server enforcement and verification with real repositories.
- Track B owns setup, its Online Assessment entry, bilingual strings,
  tests and Preview samples. Coordinate shared shell and Preview edits
  with the coordinator and preserve Track A's report and Home surfaces.
  Phase 4A owns `api/` until Phase 4B, then shares coordination with
  Backend. Phase 2 owns the shared report model.
- This PR contains planning artifacts only. Implementation in `web/`
  follows approval and merge in a separate PR.

## Non-Goals

Leave configuration sources, editing and validation to W07b, scenario
selection and configuration review to W07c, and launch, progress, refresh
recovery and cancellation to W08. Exclude local paths, browser Git access,
credential entry, OAuth, execution, client evaluation, persistent history
and changes to Go, Phase 2, the API, generated client or deployment.
