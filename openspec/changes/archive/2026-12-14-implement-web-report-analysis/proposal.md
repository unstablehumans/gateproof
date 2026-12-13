# Proposal

## Why

In the default mock, the W05a overview shows a high severity detection
with incomplete checks. To understand it, a reviewer needs to see that
the report lists DETECTED for `vet` and TIMEOUT for `unit` on the same
scenario. Reviewers also need a way to find scenarios outside the
overview summaries.

## What Changes

- Add a Scenario × Gate matrix and a scenario table to the existing
  Online Assessment report. Preserve the supplied verdicts and identify
  incomplete, missing and ambiguous results.
- Filter both views together by scenario status, category, severity and
  gate. Keep the overview and its metrics scoped to the entire report.
- Extend the static UI Preview with reproducible synthetic cases, browser
  checks and bilingual review instructions. Use the same analysis UI in
  the session-bound application and preview.

## Capabilities

### New Capabilities

- `web-report-analysis` — compare gate verdicts and filter reported scenarios.

### Modified Capabilities

- `web-ui-preview` — add interactive coverage for analysis, sparse data
  and filter recovery while retaining published case links.

## Impact

- [Phase 4A, W05b](../../../../docs/product/implementation-roadmap.md) follows
  archived W05a (#30) and its W01–W04 prerequisites. The independent
  review tooling W-P was archived in #34. W05b occupies the Web track.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§8,
  11–13, 16–18, 21, 23 and 25 govern results, access and verification.
  Synthetic checks cover Phase 4A. Changes 11–12 own live acceptance.
- Phase 4A owns `web/` and preview delivery. It owns `api/` until Phase
  4B starts, then coordinates API changes with Backend. Phase 2 owns the
  shared report (04 and 07). The engine owns evidence evaluation,
  applicability, verdicts and metrics. Consume existing contracts unchanged.
- This PR contains OpenSpec planning artifacts only. After approval and
  merge, a separate implementation PR will cover Web views, preview
  cases, tests, contributor notes and W05b task tracking.

## Non-Goals

Leave gate execution details, evidence, recommendations and JSON download
to W05c, the Home demo to W06 and the execution flow to W07–W08. Exclude
new routes, saved filters, scoring, history, backend and post-MVP work.
No changes to Phase 2, Go, shared schemas, generated clients, workflows,
approved requirements or the roadmap.
