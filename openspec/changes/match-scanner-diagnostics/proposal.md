# Proposal

## Why

In [#174](https://github.com/unstablehumans/gateproof/issues/174), a text
gate reports that it cannot load G502. GateProof credits CRYPTO-002 as
BLOCKED, inflating Prevention Rate and potentially passing a CI threshold
without evidence of the injected defect (MVP §§11–14, 23).

## What Changes

- Require built-in scanner diagnostics to identify the defect in the
  expected position. Reject incidental mentions even in the injected file.
- Keep supported scanner output, baseline subtraction and per-gate overrides
  working. Use the same match for the verdict and the public evidence label.
- Explain the distinction in localized CLI scenario details and the EN/RU
  Scenario Catalog guides. Verify the effect on reports and CI thresholds.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `scenario-catalog` — clarify “Specific evidence for every built-in” for
  scanner codes and diagnostic prefixes.

## Impact

Phase 2 maintenance after archived changes 04–07. Phase 2 owns the catalog,
evaluator, CLI and shared report model. Coordinate generated catalog pages
and their CLI reader with Track D before editing. CLI and Web assessments
share the corrected verdicts. Existing saved reports remain unchanged.

No changes to adapter parsing, gate configuration, report schemas, metric
formulas, Web UI, mutations, execution policy or unrelated message matching.
