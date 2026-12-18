# Proposal

## Why

Track T02 extends the shared-module case in [issue #100](https://github.com/unstablehumans/gateproof/issues/100). T01 supports named directories, but checking a package once or reusing the same gate across services still requires editing or duplicating declarations.

## What Changes

- Add optional YAML v1 `target_gates` and `allow_custom_targets`. Preserve the distinction between omission and false.
- Resolve one captured directory by path in CLI and Web. Preserve exact eligible identities and checks, keep discovery and implicit selection stable and reject ambiguity.
- Preview the selected directory, language, owning project, manifest and ordered gate directories before native work. Revalidate Web choices through runner handoff.
- Preserve existing commands, trust controls, JSON reports and ID workflows. Exclude browsing, service inference, extra capture, multiple targets per run, Go workspaces, new languages and administrative allowlists.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `configuration` defines the permission matrix and reusable gate validation.
- `assessment-engine` owns single-directory selection, identity and ordered gate binding.
- `language-modules` distinguishes unsupported directories from unsafe resolution and provides manifest context.
- `cli` adds path selection and pre-execution output.
- `assessment-backend` enforces policy and binds the reviewed operation to the runner.
- `web-api-contracts` describes selectors, permission, preview and diagnostics.
- `web-mock-api` exercises both selector modes and stale launches.
- `web-configuration-editor` manages path entry and reconciliation.
- `web-scenario-selection` confirms resolved settings before launch.
- `web-assessment-execution` preserves the reviewed selector through acknowledgment and launch.

## Impact

Post-MVP Track T follows archived MVP through 12, Track S through S04 and T01
`support-go-subdirectory-targets` (#160). See the Track T roadmap and architecture (#158)
and MVP requirements §§4–5, 7–11, 13–14, 16–18 and 21–23 in docs/product.

Coordinate Core and language owners on resolution, CLI/configuration on parsing,
native authorization and localization, Backend and Web on v1 contracts, generated
clients, setup and mock. Confirm unchanged capture and replay with Track S and
saved report compatibility with Phase 2. Inspection and project setup remain
configuration-neutral. No new runtime dependency is planned.

Coordinate with Track D on shared pages and screenshots. The feature owner updates
EN/RU assessment, concepts, configuration, troubleshooting, CLI, gates, CI and
Web walkthrough (web-start and relevant web-filters steps) in the implementation PR.
