# Proposal

## Why

Today each gate depends on a working directory that the engine keeps alive and copies, even though native internal commands already discard their own writes. [Track S, S01](../../../docs/product/source-workspace-roadmap.md) needs a reproducible definition of the defect independent of that directory before workspace storage can change.

## What Changes

- After a successful baseline, freeze one add-only plan per applicable scenario against the captured snapshot, target and versioned scenario. Render synthetic secrets once.
- Validate the defect and language constraints once in a private copy. Release it before acquiring a fresh copy for each gate. Verify replay before execution and keep failed replay separate from INVALID and evidence.
- Use only captured files for baseline gates. Keep once-per-assessment dependency preparation and existing cache policy. Discard temporary changes made by internal tools, including manifest and checksum repairs. Fail on loss of protected input integrity. Configured gates still assess the captured revision.
- Preserve independent gate results, automatic-fix handling, selection order and verdicts across all 24 built-ins under [MVP §§4–9, 11–13, 18, 23 and 25](../../../docs/product/gateproof-mvp-requirements.md).

### Non-goals

Keep current snapshot storage. Exclude S02–S04, new providers, source selection, pooling, edits to existing files, AST or LLM generation, Batch or Hybrid modes, parallel gates and scoring fixes. Issue #101 stays open.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `mutation-engine` — immutable bound additions, safe application and exact reproduction.
- `assessment-engine` — clean preparation boundary, one validation, independent replay and failure handling.

## Impact

Track S owns planning, replay and workspace provisioning. The prerequisite `share-dependency-cache-across-gates` is archived. Coordinate engine ports and app composition with Core and validation fixtures with the language module owners before implementation. Preserve the existing module, native execution, evaluator, Phase 2 reporting and Web API contracts. No new dependencies, flags, settings, statuses or report fields.

The separate implementation PR will cover internal mutation, engine and app wiring, workspace safety and Go integration tests. Publish paired Linux measurements there, including native executor copies. Coordinate with Track D on the English and Russian concepts and troubleshooting pages for CLI and Web users encountering input drift or incomplete replay. No UI change.
