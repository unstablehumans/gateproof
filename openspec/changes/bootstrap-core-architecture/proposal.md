# Proposal

## Why

GateProof has approved product requirements (`docs/product/gateproof-mvp-requirements.md`) and a 14-change roadmap, but no code yet. This is roadmap change 01 (`bootstrap-core-architecture`): it establishes the language-agnostic Core Engine skeleton — the contracts, domain models, package boundaries and enforcement tests — that every subsequent change (02–14) fills in with behavior. Getting these boundaries right now is what makes JavaScript/TypeScript support (v0.2.0) a matter of adding modules rather than reworking the core (product requirements §4).

## What Changes

- Create the Go module skeleton for the whole product: package layout by component, a single composition root (`internal/app`), thin `cmd/gateproof` entrypoint, version constants, and CI (golangci-lint with gosec enabled, `go test -race`, gitleaks).
- Define the Language Module contract (detection, toolchain preparation, applicability, mutation validation) and the static Language Registry with explicit registration (product requirements §4).
- Define the Scenario Catalog data model — scenarios, language-specific and language-agnostic implementations, versioning — and the embedded, deterministic catalog loader and queries (§6).
- Define the Quality Gate model, the gate adapter contract and the normalized findings model, independent of language modules (§9).
- Implement the mutation engine core: deterministic rendering of scenario implementations into add-only file operations with workspace containment (§7).
- Implement the evaluator: evidence matching against normalized findings, verdict determination (BLOCKED / DETECTED / MISSED / NOT_APPLICABLE / INVALID / INCONCLUSIVE / ERROR / TIMEOUT / CANCELLED) and metric computation as pure logic (§11, §12).
- Implement the assessment engine skeleton: lifecycle state machine with validated transitions and orchestration seams (ports) for sources, workspaces and gate execution (§8).
- Implement the localization foundation: embedded EN/RU message bundles with stable keys and a translator interface (§21).
- Add architecture enforcement: a synthetic test language module, a shared contract test kit for language modules, import-boundary tests, and unit tests throughout (§23).

## Capabilities

### New Capabilities

- `language-modules`: the contract every language module implements, the static registry that manages them, and the extensibility guarantee (adding a language requires no core rework).
- `scenario-catalog`: the versioned, embedded scenario data model and deterministic queries over it, including multi-language and language-agnostic implementations.
- `quality-gates`: the user-configured gate model, the adapter contract that normalizes tool output into findings, and execution rules such as no implicit shell.
- `mutation-engine`: deterministic application of scenario implementations as add-only file operations inside a workspace.
- `assessment-engine`: the assessment lifecycle state machine and orchestration boundaries (baseline-first, per-scenario isolation, independent gate runs, cancellation and timeouts).
- `evaluation`: evidence-based verdict determination per gate and per scenario, and metric computation with explicit handling of incomplete results.
- `localization`: EN/RU message bundles, stable message keys, locale resolution and fallback, and the rule that identifiers, statuses and data contracts are never localized.

### Modified Capabilities

None. This is the first change; no capabilities exist yet.

## Impact

- **Code**: the entire repository is greenfield; this change creates the Go module and all package skeletons listed above.
- **Product requirements referenced**: §2 (shared core, single binary), §4 (languages and extensibility), §6 (catalog), §7 (mutations), §8 (assessment engine), §9 (quality gates), §11 (evaluation), §12 (metrics), §21 (localization), §23 (testing, architecture test).
- **Dependencies on previous changes**: none — this is the first roadmap change. Changes 02+ depend on it.
- **Notes**: product requirements §9 was clarified with product-owner approval before this change: gosec is enabled through golangci-lint in the user's configuration, not shipped as a separate integration; standalone gosec output is covered by the SARIF and text adapters.

## Non-Goals

- No real Go language-module behavior (project detection, toolchain preparation): roadmap change 02.
- No YAML configuration loading and validation, no project sources (local/Git), no workspace management: changes 02–03.
- No execution environment (container/native runner) and process isolation: change 03.
- No scenario content — the catalog ships empty or with test fixtures only: changes 04 and 06.
- No CLI commands beyond `version`, no report renderers (terminal/JSON): changes 04–07.
- No TUI, no Web, no backend: changes 08, 10–12.
- No JavaScript/TypeScript language modules: v0.2.0 after MVP.
- No scenario DSL: authoring stays Go structs with hooks; a declarative layer may be added later without changing the contracts captured here.
