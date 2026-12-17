# Proposal

## Why

Every gate currently copies unrelated monorepo files even when only one service is assessed. [Track S, S03](../../../../docs/product/source-workspace-roadmap.md) lets users keep the service, sibling libraries and tool settings at their original paths while reducing capture and copy work.

## What Changes

- Accept optional YAML v1 `source.include` and `source.exclude` lists. Resolve one document before capture. Keep existing defaults when omitted.
- Prune Local traversal and restrict Git extraction. Preserve trusted filters, acquisition budgets, stable identity and S02 cleanup.
- Check required inputs before commands. Keep source availability independent of target choice, gate directories and scenario filters.
- Verify CLI scans and Web review through supervised execution. Publish paired unprivileged Linux evidence in the implementation PR.

### Non-goals

No patterns, automatic dependency discovery, new flags, Web path picker, new providers, sparse transport guarantee, pooling or scheduling changes. Leave #101 open.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `configuration` defines literal paths and list semantics.
- `project-sources` enforces selection during acquisition and binds the active default.
- `assessment-engine` checks the selected project and preserves its binding.
- `cli` distinguishes static checks from scan failures.
- `assessment-backend` distinguishes inspection from scoped validation and launch.

## Impact

S01 and S02 are archived through #153. Track S owns capture. The coordinator authorizes integration with Core preparation, language discovery, CLI, Web backend and runner, and Track D guides within S03. Keep language rules in modules, existing Web editor and API shapes, Phase 2 reports, native trust, evidence and cache policy under [MVP §§4–5, 7–14, 16–18, 21 and 23](../../../../docs/product/gateproof-mvp-requirements.md).

Update linked EN/RU Configuration, CLI, Web start, Safety and Troubleshooting guides with selection examples, review and recovery. No implementation or guide edits in this PR.
