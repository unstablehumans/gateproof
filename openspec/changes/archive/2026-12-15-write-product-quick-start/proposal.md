# Proposal

## Why

A developer can reach the build instructions but still has to choose a
project, write a gate and interpret the first result. A short experiment
should show how a passing gate can overlook an injected defect and what
changes when the reader improves its scope.

## What Changes

- Link a bilingual quick start from the task index. Introduce GateProof,
  build the CLI from source and guide one trusted local Go assessment.
- Compare two runs of the same scenario before and after a single gate
  change. Explain the baseline, evidence and limits of the conclusion.
- Verify the examples against a real CLI build, test navigation and
  recovery in both languages and keep the static checks independent.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `product-documentation` — a reproducible first assessment for new readers.

## Impact

- **Track D, D03.** [Product Documentation](../../../../docs/product/post-mvp-roadmap.md#track-d--product-documentation)
  follows archived D02, `integrate-product-docs-workflow`. The
  [MVP roadmap](../../../../docs/product/implementation-roadmap.md) and
  [requirements](../../../../docs/product/gateproof-mvp-requirements.md)
  §§1–3, 7–11, 14, 18 and 20–23 cover the existing source build,
  assessment, evidence and trust boundary.
- **Ownership.** Track D updates the EN/RU index, quick start, site
  navigation, synthetic fixtures and verification under `docs/site/`.
  The CLI, configuration, Go module, catalog and report owners retain
  all product contracts. Read those contracts without editing them.

## Non-Goals

No new product behavior, downloads, deployment, detailed CLI reference,
Web setup, full catalog, metric reference or CI tutorial. No assessment
service or execution of reader-provided commands in Docs CI.
