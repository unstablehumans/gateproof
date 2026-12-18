# Track T — Target selection in monorepositories

[Issue #100](https://github.com/unstablehumans/gateproof/issues/100) describes
two services sharing a root Go module and a tool with its own module. A team
should be able to assess one directory, including a library or a single package,
without creating a new module or assessing every sibling.

The [target selection architecture](../developer/target-selection-architecture.md)
records the decisions for both increments. The examples describe planned
behavior. The [MVP requirements](gateproof-mvp-requirements.md) (§§4–5,
7–11, 13–14, 16–18, 21–23), [development workflow](../../AGENTS.md) and
[post-MVP documentation rules](post-mvp-roadmap.md#documentation-in-feature-prs)
continue to apply.

## Sequence

Start planning after this roadmap merges into `main`. Track T is a
post-MVP extension of the shared assessment flow. It builds on archived
[MVP work through change 12](implementation-roadmap.md) and
[Track S through S04](source-workspace-roadmap.md). Keep one active change
on this track. For each increment, submit proposal, design, spec deltas
and tasks in a planning PR. Wait for approval and merge before starting a
separate implementation PR. Sync specs, archive the change and update this
checklist in that implementation PR.

- [x] T01. `support-go-subdirectory-targets` — allow a configured Go target
  to share an ancestor module. Deliver the original issue's named service
  and nested tool cases through the existing CLI and Web flows.
- [x] T02. `support-ad-hoc-assessment-targets` — after the T01 implementation
  and archive merge, add common target gates, path selection and its policy
  to configuration, CLI and Web.

## T01 — Assess a configured directory

Accept an existing eligible directory in `targets[].path` at any depth
inside a Go module. Resolve its nearest module from the captured project.
Keep automatic discovery at module roots. Preserve selection by ID, the
existing YAML shape, one target per assessment and repository gate scopes.
Use the selected directory for target gates, mutation, compilation and the
reported target path. Preserve the module context for toolchain, dependencies,
applicability and evidence.

Verify local CLI, Git CLI and Web review through launch. Prove a broken
unrelated sibling package does not enter the service's compile check,
a shared import still works and a nested module wins. Test missing and
filtered paths, invalid manifests, unsafe traversal, diagnostic attribution
and baseline failure. Cover a synthetic second language. Do not introduce
T02 fields, CLI flags or manual path controls in T01.

## T02 — Reuse checks and select a directory for one run

Add top-level `target_gates` and `allow_custom_targets` to YAML v1.
Apply the [policy matrix and gate order](../developer/target-selection-architecture.md#selection-policy)
in the shared engine. Offer `scan --target-path` and equivalent manual
entry in Web. Keep named selection, automatic discovery and existing
commands working without new settings. Show the resolved target, module
and working directories before execution. Preserve machine-readable output.

Exercise all six policy combinations, exact matches, undeclared descendants,
duplicate gate names, invalid paths, empty effective gate sets and CLI
selector conflicts. Verify Web configuration replacement, stale review
rejection and server enforcement even when the client bypasses the UI.
Demonstrate that one shared gate definition runs from two different targets
in separate assessments.

## OpenSpec planning and ownership

Before each proposal, compare the code, [current specifications](../../openspec/specs)
and [archives](../../openspec/changes/archive) with the architecture. Coordinate
shared changes with these owners. Use the list to locate affected requirements
and add deltas only for contracts that change.

| Owner | Contracts to review |
| --- | --- |
| Core and language modules | `assessment-engine`, `language-modules`, `quality-gates`, `mutation-engine`, `scenario-catalog` |
| Track S | `project-sources`, `workspace-management`, snapshot binding and replay |
| CLI and configuration | `configuration`, `cli`, `localization`, native command authorization |
| Phase 2 reporting | `reporting`, target identity, effective gate scopes and saved report compatibility |
| Backend and Web | `assessment-backend`, `web-api-contracts`, `web-project-setup`, `web-configuration-editor`, `web-scenario-selection`, launch, mock and localization |
| Track D and feature owner | EN/RU assessment, configuration, troubleshooting and concepts for T01. Also CLI, gates, CI and Web walkthrough for T02 |

Include failing tests first, security checks, real assessments on trusted
synthetic inputs and guide verification in each implementation plan.
Follow [Web verification](../../AGENTS.md#web-verification) for UI changes
and [Docs checks](../site/README.md#verify-a-change), including `pnpm examples`.
Attach representative evidence to each implementation PR.

Outside both increments are service detection heuristics, a repository
browser, automatic source expansion, multi-target runs, new languages,
Go workspace support and administrative target allowlists.
