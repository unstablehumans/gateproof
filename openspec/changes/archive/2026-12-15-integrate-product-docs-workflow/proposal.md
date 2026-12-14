# Proposal

## Why

Readers need the instructions they find in either language to match the
feature they are using. A translated command that differs by one flag can
make a working example fail.

## What Changes

- Record the feature documentation workflow in `AGENTS.md` and
  `openspec/config.yaml`. Identify affected guides in planning and verify
  the instructions in the feature's implementation PR.
- Give authors an English task-page template and a review checklist.
- Check examples in both languages against shared, reviewed fixtures in
  Docs CI. Keep the checks independent and avoid executing page content.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `product-documentation` — feature ownership, task-page authoring and
  reproducible examples across both languages.

## Impact

- **Track D, D02.** [Documentation in feature PRs](../../../../docs/product/post-mvp-roadmap.md#documentation-in-feature-prs)
  follows archived D01, `bootstrap-product-docs`. The [MVP roadmap](../../../../docs/product/implementation-roadmap.md)
  keeps this track independent. [Requirements](../../../../docs/product/gateproof-mvp-requirements.md)
  §§18 and 21–23 cover trust, localization, documentation and verification.
- **Ownership.** Track D owns the site, editorial conventions, existing
  guides and Docs CI. Limit edits to shared agent instructions and OpenSpec
  rules to this workflow. Feature owners retain their product contracts
  and the instructions for changes to them. Coordinate shared pages and
  screenshots before editing. No other track's code or CI changes.

## Non-Goals

No D03–D08 chapters, downloads, operator guidance, changes to approved
requirements, product execution from Markdown or automatic inference of
feature impact from file paths.
