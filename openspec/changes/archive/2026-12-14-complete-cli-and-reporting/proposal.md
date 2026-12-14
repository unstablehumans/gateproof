# Proposal

## Why

Phase 2 now has the 24 built-in scenarios, but the binary exposes only
`version` and local `scan`. CI and reviewers need the remaining commands,
safe Git input, and one report that explains which gate caught each defect
and how much of the requested assessment actually ran.

## What Changes

- Complete the standalone EN/RU command set with read-only configuration
  and catalog commands, selection overrides, public HTTPS Git scans and
  offline viewing of user-saved JSON.
- Bind host authorization to the validated inputs for one snapshot. Retain
  the selected inventory and applicability even when execution stops early.
- Supply gate verdicts and attributed evidence, the Scenario × Gate matrix,
  category metrics, high and critical escapes and explicit incompleteness.
  A partial gate result can prevent CI confirmation even with a BLOCKED verdict.
- **BREAKING** New scans emit report schema 2. Keep schema 1 readable.
  Separate safe public data from execution inputs and raw diagnostics.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `cli` covers commands, scan inputs, non-interactive output and CI decisions.
- `assessment-engine` retains preparation facts and binds execution to the
  selected target, configuration and source.
- `evaluation` supplies gate-level judgments, completeness and grouped metrics.
- `reporting` defines the shared document, compatibility, safe data and rendering.

## Impact

[Roadmap](../../../../docs/product/implementation-roadmap.md) Phase 2, change
07, `complete-cli-and-reporting`. Changes 01–06 are archived, most recently
`complete-scenario-catalog` in #64. No Web dependency.
[MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§2, 4–6,
8–14, 17–18, 20–23, 25 and 27 govern this milestone.

Phase 2 owns the engine, evaluation and shared report contract. Implementation
will touch `cmd/gateproof`, application composition, configuration resolution,
engine, evaluator, reporting, locale bundles, tests and minimal source-build
and usage notes. Preserve the [architecture](../../../../docs/developer/architecture.md),
YAML v1, provider policies, catalog and adapter contracts.

Phase 4A owns `api/`, the client and mock fixtures. Its provisional report
fields inform the design. Phase 4B change 10 coordinates reconciliation
with the Web owners after 07 and W03 are archived.

## Non-Goals

No changes to approved requirements, roadmap, Web, API, backend, CI workflows
or other tracks. No private Git credentials, automatic gate setup, new
languages, scenarios or adapters, multi-target runs, persistent history,
new export formats, TUI, containers, distribution or documentation site.
This PR contains planning artifacts only.
