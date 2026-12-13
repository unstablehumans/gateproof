# Design

## Context

Greenfield repository: approved product requirements and a 14-change roadmap exist, no code. This is roadmap change 01; every later change (02–14) extends the skeleton created here, and v0.2.0 adds JavaScript/TypeScript modules against the same contracts (product requirements §4). Product requirements §23 additionally require a synthetic-language architecture test from the start, and the roadmap requires security from the beginning. See `proposal.md` for motivation and scope.

Key constraints: one CLI/TUI binary without a language runtime (§20); core must not branch on language (§4); exit code alone is never evidence (§11); AGENTS.md mandates test-driven development.

## Goals / Non-Goals

**Goals:**

- Package boundaries that are enforced by automated tests, not just convention.
- Contracts (language module, gate adapter, evaluator inputs) that survive the v0.2.0 JS/TS addition without rework.
- An evaluator implemented as pure logic, testable with synthetic inputs.
- A skeleton small enough that later changes add behavior, not restructuring.

**Non-Goals (design-level):**

- No design of the scenario DSL (deferred by §27); authoring is Go structs with hooks.
- No event transport (websocket/SSE, deferred by §27) — only typed events and a subscription interface.
- No concurrency model beyond context-based cancellation.
- No performance work; no final say on package layout beyond the boundaries fixed here (later changes may add packages inside the same rules).

## Decisions

### D1. Technology stack

Go (latest stable, pinned in `go.mod` and CI), `cobra` for the CLI subcommand shape (command set is fixed by §14), `gopkg.in/yaml.v3` with strict decoding for locale bundles, `log/slog` for structured logs, `go:embed` for the catalog, templates and locale bundles. TUI libraries (Bubble Tea) are chosen in change 08, backend in change 10.

Alternatives: Rust or TypeScript for the product itself — rejected: single static binary across six platforms and dogfooding (the MVP assesses Go projects) make Go the natural fit; a Node runtime contradicts §20. `urfave/cli` — rejected: cobra is the de-facto standard for subcommand CLIs of this shape.

### D2. Module path

`github.com/unstablehumans/gateproof` (approved by product owner). Renaming later is costly, so this is fixed now even though the distribution model is deferred.

### D3. Repository layout and import boundaries

Single Go module, packages by component:

```
cmd/gateproof            thin entrypoint (version command only in this change)
internal/app             composition root: the only package importing concrete language modules
internal/domain          small shared kernel: LanguageID, AssessmentState, Severity, Category
internal/language        Module contract + static Registry
internal/language/golang Go module skeleton (behavior lands in change 02)
internal/language/testlang synthetic module for architecture tests
internal/language/contract exported contract test kit run by every module
internal/catalog         scenario model + embedded loader + queries
internal/mutation        template rendering -> add-only file operations
internal/gates           gate model + adapter contract + findings model
internal/evaluator       evidence matching, verdicts, metrics (pure logic)
internal/engine          assessment state machine + orchestration ports
internal/i18n            translator + embedded EN/RU bundles
```

Dependencies point strictly downward. `internal/domain` is deliberately tiny — a shared kernel, not a god-package: scenario types live in `catalog`, gate types in `gates`, verdicts in `evaluator`. The concrete-module package is named `golang` (a package named `go` is impossible in Go).

Boundaries are enforced by an import-boundary test (parses `go list -deps` output for the forbidden edges: core packages must not import `internal/language/golang` or `internal/language/testlang`; only `internal/app` and tests import them). Alternative considered: golangci-lint `depguard` — kept as a possible later addition; a plain Go test needs no extra tooling and runs with `go test`.

### D4. Language module contract

One interface with five operations, named in language-neutral terms: identity, project detection (candidate targets with generic key-value metadata), toolchain preparation, applicability evaluation, and mutation validation. `ValidateMutation` means "run the language's toolchain check", not "compile" — the naming matters for v0.2.0 (TypeScript checking is `tsc`, not a compiler in the Go sense).

Project reads go through an `io/fs.FS` abstraction; writes only through the workspace type. Go-specific facts (module path, toolchain version) travel as generic metadata keys, never as contract fields.

Alternative: splitting into small single-purpose interfaces — deferred; one coherent five-method interface keeps the registry simple and the contract test kit meaningful.

### D5. Registry semantics

Explicit construction in `internal/app` (no `init()` self-registration): `New(modules...)` rejects duplicates, `Supported()` returns sorted identifiers, `Get(id)` returns an explicit unsupported-language error. Adding a language = new package + one line in `app`. The catalog's language-agnostic implementations are addressed by a reserved `agnostic` pseudo-identifier handled by core/catalog logic, not by a module.

Alternative: the `database/sql` driver pattern (`import _` + `init()` registration) — rejected: hidden side effects, implicit ordering, harder isolated testing.

### D6. Scenario authoring model and evidence specification

Implementations are registered Go structs: file templates (embedded), an applicability hook evaluated by the responsible language module, and an evidence specification. A declarative DSL stays possible later: implementations are already data (templates) plus narrow hooks, so a YAML layer could wrap them without touching the contracts.

`EvidenceSpec` is data — predicates over normalized findings:

- `file`: relative path(s) of the mutated file(s) the finding must reference;
- `rule`: rule identifier patterns (e.g. `G101`, `G401`) where applicable;
- `message`: substring/regex patterns where rules are unreliable;
- optional per-gate overrides.

Matching is conservative and combines the two dimensions conjunctively:
when both location (`file`) and identity (`rule`/`message`) predicates are
declared, a finding must match the location AND the defect identity;
entries within the identity dimension (rules, messages) are alternatives.
A specification declaring a single dimension matches on that dimension
alone. A finding that satisfies no declared predicate is not evidence,
and a finding that matches only one dimension of a two-dimension
specification is not evidence either: a formatting warning in the mutated
file never proves the defect, and the expected rule in an unrelated file
never proves it either. The exact predicate vocabulary may grow with the
real scenarios (changes 04/06); the spec fixes the semantics (match
required, exit code insufficient), not the DSL shape.

### D7. Verdict determination (MISSED vs INCONCLUSIVE)

Formalization of §11:

1. Subtract baseline findings from the mutated run's findings before matching.
2. Per gate: `detected` = at least one finding matches the evidence spec; `blocked` = detected AND the gate result satisfies the gate's declared blocking criteria.
3. Scenario: BLOCKED if any gate is `blocked`; DETECTED if any gate `detected` and none `blocked`; MISSED only if every relevant gate completed normally (no infrastructure error, no timeout) and none is `detected`; otherwise INCONCLUSIVE (or ERROR/TIMEOUT when the cause is unambiguous).
4. A blocking gate result without evidence match never blocks the scenario (the block is about something else).

### D8. Evaluator as pure logic

The evaluator takes completed inputs (baseline gate results, per-scenario gate results, evidence specs) and returns verdicts and metrics — no I/O, no process handling, no filesystem. This makes the §11/§12 rules table-driven testable now, before any real gate exists, and keeps the runner (03) and the judge independent.

### D9. Mutation engine

A mutation is an ordered list of `AddFile` operations rendered from implementation templates. Rendering is deterministic: fixed operation order, template data derived only from the implementation and the target (no timestamps, no random values — secret-like values come from a synthetic-secrets helper with fixed per-scenario values). Application validates: target path must not exist (add-only, §7), resolved path must stay inside the workspace root. Post-application validation (defect present, no unrelated toolchain errors) delegates to the language module; failure maps to INVALID, never MISSED.

### D10. Engine skeleton and progress events

A state machine with an explicit transition table (QUEUED/PREPARING/BASELINE/RUNNING/FINALIZING/COMPLETED + BASELINE_FAILED/FAILED/CANCELLED/TIMEOUT, terminal states final, baseline failure short-circuits before mutations). Orchestration talks only to ports (interfaces) defined in `engine`: source provider, workspace manager, gate runner, applicability evaluator — satisfied by in-memory fakes in this change's tests, real implementations in 02/03. Progress is a typed event stream with a subscription interface; transport (websocket/SSE/channels wiring) is deferred per §27.

### D11. Localization

Translator over embedded YAML bundles (`locales/en.yaml`, `locales/ru.yaml`), stable dotted keys, English as default and fallback. Scenario descriptions and recommendations are bilingual fields in catalog data (map locale → text), not part of the message bundles. Statuses, identifiers and contract values are never localized (spec: `localization`). Phrasing avoids plural-dependent sentences; if that becomes limiting, the Translator implementation is swapped for go-i18n without changing consumers.

### D12. Testing strategy

TDD per AGENTS.md (red-green). Layers: unit tests per package; the exported contract test kit (`internal/language/contract`) run by `golang` and `testlang` (and by every future module); `testlang` proves the engine flows work without any real toolchain; the import-boundary test guards D3; golden-file tests for mutation rendering; table-driven tests for verdict rules (including the negative cases: exit-code-only, infra error, blocking-without-evidence, baseline noise). CI from this change on: `go test -race ./...`, golangci-lint (default set + gosec), gitleaks.

### D13. Security boundaries encoded in the skeleton

- The engine defines a gate-execution port but performs no process execution itself; no core package imports `os/exec` (enforced by the same import-boundary test as D3) — real execution and isolation land in change 03.
- All workspace file access goes through containment-checked helpers (join + verify inside root); module and mutation operations inherit the boundary (spec: `language-modules`, `mutation-engine`).
- Secret-like values in mutations come only from the synthetic-secrets helper; no reading of host or project credentials.
- No host filesystem writes outside a workspace root; no network access in any bootstrap component.

## Risks / Trade-offs

- [Seven spec files from one change is a large delta] → Each capability is small and mirrors a durable subsystem; later changes extend them with focused deltas. The alternative — one catch-all `core-engine` capability — was rejected as unbounded growth.
- [The module contract may need adjustment when the real Go module lands (02)] → The contract test kit and `testlang` surface drift mechanically; interfaces are internal (no public API stability promise in MVP), and the spec'd behavior does not depend on interface shape.
- [EvidenceSpec vocabulary may prove too narrow for all 24 scenarios] → The spec fixes matching semantics, not the predicate DSL; change 04 validates the vocabulary against the first real scenarios and the DSL may grow without spec changes.
- [Plural-free phrasing constrains future UI copy] → Conventions documented in the i18n package; Translator is swappable for go-i18n if CLDR plurals become necessary.
- [Import-boundary test relies on `go list` output] → Stable Go tooling surface; fallback is golangci-lint `depguard` if the test proves brittle.

## Migration Plan

Greenfield change: the whole skeleton lands on the `feature/bootstrap-core-architecture` branch in TDD steps and merges when CI is green. Rollback is branch revert; no data or users exist yet.

## Open Questions

- Exact gate-config YAML schema and validation rules — change 02 (does not affect this change's contracts).
- SARIF and text adapter specifics — change 05.
- Whether `depguard` should replace or complement the custom import-boundary test — can be decided when lint config is tuned.
- Event transport and session/event buffering — change 10 per §27 deferral.
