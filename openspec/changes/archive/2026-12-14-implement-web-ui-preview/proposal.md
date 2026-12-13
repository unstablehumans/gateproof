# Proposal

## Why

Reviewing the current report requires running a loopback mock, creating
a session and opening an assessment ID by hand. A static, interactive
copy of the current UI would let reviewers compare even short-lived and
error states on any device without credentials or an assessment service.

## What Changes

- Publish a clearly labeled UI Preview for frontend review. Reuse the
  actual Web screens, design system, navigation, EN/RU and both themes.
  Make each implemented state selectable and reproducible with synthetic data.
- Keep the preview entry, controls, translations, data and build output
  separate from production and from the local development mock.
- Build, test and deploy the standalone site through GitHub Actions on
  every push to main. Verify the deployed revision at the real Pages URL.
- Document and test how to add cases as each new frontend view lands.

## Capabilities

### New Capabilities

- `web-ui-preview` — static review of implemented Web screens and states,
  production isolation and automated Pages delivery.

### Modified Capabilities

None. Consume `web-frontend`, `web-design-system`, `web-localization`,
`web-api-contracts`, `web-mock-api` and `web-report-overview` unchanged.

## Impact

- [Phase 4A](../../../../docs/product/implementation-roadmap.md), W-P, scheduled
  by [roadmap PR #29](https://github.com/unstablehumans/gateproof/pull/29)
  before W05b. W02, W04 and W05a are archived, including W05a in
  [#30](https://github.com/unstablehumans/gateproof/pull/30). W01 and W03
  are archived too. W-P occupies the single frontend slot. No other track
  depends on this work.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§11–13,
  16–19, 21, 23 and 25 govern presentation, safety and verification.
  Synthetic results cannot satisfy live acceptance in changes 11–12.
- Phase 4A owns `web/`, Web CI and preview delivery. It owns `api/` until
  Phase 4B starts, then coordinates API changes with Backend. Phase 2 owns
  the shared report model. The engine owns verdicts and metrics. Consume
  current contracts without modifying them.
- This PR contains planning artifacts only. Implementation in a separate
  PR after approval and merge covers Web code, tests, contributor notes
  and a Pages workflow. The repository needs GitHub Actions as its Pages
  source for publication.

## Non-Goals

No W06 Home or product Demo Report, future screens, public execution,
real session, Git access, backend, CLI, Go CI, release distribution or
post-MVP work. Preserve W04 loopback behavior, production access checks
and the existing two primary destinations. No changes to product
requirements, shared schemas or archived changes.
