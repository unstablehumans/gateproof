# Proposal

## Why

A long scan can look idle between two gate completions. A user reading
the finished report must scroll through settings and inventory to find
the overall result. For example, a run with one blocked and one missed
defect has 100% scenario coverage but only 50% prevention. These facts
should be easy to distinguish at a glance.

## What Changes

- Give `scan` a live, single-line activity indicator and a completed
  scenario count on an interactive terminal. Keep the durable event log
  and native execution warning.
- Lead terminal reports from `scan` and `report FILE` with the outcome,
  incomplete results, any requested threshold and headline rates. Use
  color alongside text, labeled bars and a width-aware gate matrix.
- Select presentation automatically. Offer `--plain` on both commands
  and respect `NO_COLOR`. Keep CI, redirected text and machine documents
  free of animation and styling.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cli` gains terminal detection, an explicit opt-out and live progress.
- `reporting` gains a compact terminal summary and adaptive layout.

## Impact

This is a user-requested, independent follow-up on the Phase 2 CLI track
in the [roadmap](/docs/product/implementation-roadmap.md). Its prerequisite
`complete-cli-and-reporting` was implemented in #71 and archived in #72.
It adds no prerequisite for Phase 4B. [MVP v1.1](/docs/product/gateproof-mvp-requirements.md)
§§8, 12–15, 18, 21 and 23 govern execution, reporting, localization
and verification. Follow the [architecture](/docs/developer/architecture.md)
for CLI and report ownership.

Phase 2 owns the CLI and shared report model. Limit work to `cmd/gateproof`,
terminal rendering in `internal/report`, EN/RU messages, tests and brief
usage notes. Only terminal presentation consumes the new options. Preserve
engine events, evaluation, report schemas 1 and 2, native policy and CLI
exit behavior. Phase 4A owns Web and API assets. Leave those, the backend,
approved requirements and roadmaps unchanged.

## Non-Goals

No full-screen TUI, prompts, navigation, new output format, new telemetry,
scoring, dashboard service or CLI distribution. Interactive screens remain
post-MVP change 16.
