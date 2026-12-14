# Proposal

## Why

A normal Web run passes while leaving mock sessions behind. Repeating
browser journeys against one server can exhaust its 32 slots. The same
setup, preference controls, report responses and downloads are expressed
differently across suites, making it difficult to see which user actions
and access checks a change preserves.

## What Changes

- Give each Playwright case ownership of its browser resources and mock
  sessions. Separate user actions, environment setup and expected outcomes.
- Preserve the browser and accessibility matrix. Add browser coverage for
  recovery from rejected inputs, interrupted requests and lost access.
- Measure scheduling changes and screenshot repeatability against the
  [audit](audit.md). Compare the original journeys and the expanded suite
  separately in the implementation PR.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-frontend` gains repeatable, isolated browser verification and
  specific recovery checks. The product contracts those checks exercise
  are unchanged.

## Impact

- **Track.** User-requested Web verification follow-up to
  [Phases 4A and 4C](../../../../docs/product/implementation-roadmap.md#phase-4--web-platform).
  The mock, frontend, live assessment and reporting work through change
  12, acceptance fixes, loopback repair, session simplification and
  `add-web-report-import` are archived. Core dependency caching and
  Track D documentation are independent.
- **Requirements.** [MVP v1.3](../../../../docs/product/gateproof-mvp-requirements.md)
  §§13, 16–18, 21, 23 and 25 cover reports, trusted execution, session
  isolation, accessibility, localization and browser verification.
- **Ownership.** Web owns `web/e2e`, `web/live`, their Playwright
  configuration and verification instructions. The implementation may
  update Web-only test discovery if required. Web and Backend retain
  the API, session and live harness contracts. Phase 2 retains the report
  model and packaged viewer. No shared contract changes or new dependencies.

## Non-goals

No SPA, mock service, API, Go, gate, product requirement or deployment
changes. No test-only product hooks, new browser targets, hosted image
service or automatic baseline updates. Implementation requires a separate
PR after approval and merge of this plan. Archiving requires separate
authorization.
