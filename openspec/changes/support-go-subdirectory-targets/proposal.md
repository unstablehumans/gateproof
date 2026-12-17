# Proposal

## Why

[Issue #100](https://github.com/unstablehumans/gateproof/issues/100) describes services that share a Go module. Exact module-root matching prevents a team from measuring its gates on one service without restructuring the repository.

## What Changes

- Allow an existing eligible directory inside a Go module in YAML v1 `targets[].path`. Keep discovery limited to module roots and select one target by the existing ID rules.
- Use the nearest owning module for Go facts and build context. Reject unsafe paths and source selections that could conceal a closer module.
- Run target gates, inject defects and compile packages under the selected directory. Keep repository gates at their configured scopes and resolve diagnostic paths from the appropriate root.
- Return the same configured identity in local and remote CLI assessments, Web validation, launch and reports.

T01 excludes T02's manual paths, new controls, `allow_custom_targets` and `target_gates`. It adds no service heuristics, automatic source expansion, Go workspace mode or multi-target execution.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `assessment-engine` — bind all declarations through language-aware resolution and preserve target gate scope.
- `language-modules` — resolve configured Go directories and validate the selected subtree with its owning module.
- `quality-gates` — distinguish module, target and command roots in diagnostic attribution.
- `assessment-backend` — reconcile configured directories with preliminary discovery and revalidate them at launch.

## Impact

Track T01 follows merged roadmap #158, archived MVP through 12 and Track S through S04. See `docs/product/target-selection-roadmap.md`, `docs/developer/target-selection-architecture.md` and MVP requirements §§4–5, 7–11, 13–14, 16–18 and 21–23.

Coordinate Core and language contracts with engine owners, source selection with Track S, gate normalization with adapter owners, CLI and backend review with their interface owners and report compatibility with Phase 2. Keep public schemas, flags, command policy, dependencies and replay format stable. Coordinate the assessment, configuration, concepts and troubleshooting guides in English and Russian with Track D.
