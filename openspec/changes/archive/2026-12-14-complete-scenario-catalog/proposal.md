# Proposal

## Why

Phase 2 change 04 shipped five Go scenarios. With the adapters from 05 in
place, the CLI still lacks nineteen defects from MVP §6 and cannot distinguish
Standard from Extended in the embedded catalog.

## What Changes

- Complete the 24 built-in scenarios in eight categories. Specify severity,
  optionality, applicability, versions, EN/RU content and evidence for each.
- Offer 20 default scenarios and four opt-in cases through existing selection.
  The latter exercise OpenTelemetry and concurrency. Keep validation equally
  strict across profiles.
- Verify every template against clean and defective references, including
  controlled reproduction of dynamic defects. Reject uncompilable Go
  mutations even when diagnostics point only to added files.
- Require defect-specific evidence. Narrow three overly broad predicates
  from 04 and preserve race identity at the conflicting accesses in
  `go-test` findings so an unrelated failure cannot satisfy a race scenario.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scenario-catalog` defines the production inventory, profiles, synthetic
  data, safe reproduction and the evidence required by the built-ins.
- `language-modules` requires a compile-clean Go mutation before gate runs.
- `quality-gates` associates Go race diagnostics with their access locations
  in the existing adapter.

## Impact

Roadmap Phase 2, change 06 (`complete-scenario-catalog`). Changes 01–05 are
archived, including `expand-quality-gate-adapters` in PR #57. There is no
Web prerequisite. Phase 2 owns the catalog, Go validation, adapters and
shared report model. The report schema stays at v1. Phase 4A owns the Web
client and API contracts and has no work in this change.

Implementation affects `internal/catalog`, the catalog version in
`internal/domain`, `internal/language` and its Go module, the validation
verdict in `internal/evaluator`, the go-test adapter in `internal/gates`,
content-free mutation mismatch errors in `internal/app`, tests
including application and CLI scans, and the developer overview. Existing
default scans will exercise more scenarios and can take longer. Profile and
catalog version matter when comparing results.

References for review are [MVP v1.1](/docs/product/gateproof-mvp-requirements.md)
§§4, 6–11, 13, 18, 21, 23, 25 and 27–28 and the
[implementation roadmap](/docs/product/implementation-roadmap.md).
Profile membership and severity are proposed here under §§6 and 27.

## Non-Goals

No changes to product requirements, roadmap, Web, API, CLI commands or flags,
report schema, scoring, YAML, execution privileges or dependency policy.
Change 07 owns CLI and reporting completion. No new adapters (including
SARIF), automatic gate configuration, new assessed languages, external
catalogs, AST or LLM mutation, or post-MVP work.
