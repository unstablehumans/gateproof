# Proposal

## Why

After a scan, readers need to find an ID, see whether its prerequisites
fit the selected module, and compare an actual finding with the expected
one. Hand-maintained inventories drift from the built-in catalog.

## What Changes

Add a searchable, linked EN/RU catalog with generated scenario facts,
reviewed examples and guidance on interpreting requirements, matching
evidence and remediation. Check generated content against the product.

## Capabilities

### Modified Capabilities

- `product-documentation` — browse built-in scenarios and use their evidence.

## Impact

**Track D.** See the [post-MVP roadmap](../../../../docs/product/post-mvp-roadmap.md#track-d--product-documentation),
[MVP roadmap](../../../../docs/product/implementation-roadmap.md) and
[product requirements](../../../../docs/product/gateproof-mvp-requirements.md)
§§5–8, 11, 14, 16 and 21–23. D06 follows archived D05 and D05a.
Track D owns the site, menu, examples, generator and checks in `docs/site/`.
Track D also updates its own `.github/workflows/docs-ci.yml` path filters
to check changes to catalog inputs on PRs and pushes to `main`.
Catalog, language, CLI and evaluation teams retain their contracts.

## Non-Goals

No product edits, new scenarios, mutation templates, downloadable
credentials, report reference or assessment service.
