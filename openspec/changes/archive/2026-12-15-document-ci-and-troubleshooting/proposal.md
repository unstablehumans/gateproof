# Proposal

## Why

Readers can run and inspect an assessment. They also need to carry its
outcome into CI, understand when to stop before native execution and know
which step to retry when the run fails.

## What Changes

Complete the initial bilingual guides with a CI walkthrough, safety and
privacy guidance, symptom-based recovery, frequently asked questions and
a glossary. Link them to existing tasks and the site navigation.

## Capabilities

### Modified Capabilities

- `product-documentation` — automate a trusted scan and recover from common problems.

## Impact

**Track D.** See the [post-MVP roadmap](../../../../docs/product/post-mvp-roadmap.md#track-d--product-documentation),
[MVP roadmap](../../../../docs/product/implementation-roadmap.md) and
[product requirements](../../../../docs/product/gateproof-mvp-requirements.md)
§§5, 8–14, 16–18 and 21–23. D08 follows archived D07. Track D owns
`docs/site/` and the guide tests. CLI, execution, reporting, Web and source
owners retain their contracts. The documentation follows the current
product's native execution boundary.

## Non-Goals

No CI service or repository workflow changes, distribution, isolation
features, operator setup, product changes or new policy defaults.
