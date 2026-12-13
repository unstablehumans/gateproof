# GateProof Architecture Overview

GateProof evaluates the effectiveness of existing quality gates by
injecting known defects into an isolated copy of a project. The core
engine is language-agnostic: language-specific behavior plugs in through
language modules, and tool output is normalized through gate adapters.
This document maps the packages, the boundaries that keep the core
language-agnostic, and the extension recipes.

Product requirements: `docs/product/gateproof-mvp-requirements.md`.
Implementation roadmap: `docs/product/implementation-roadmap.md`.

## Package Map

| Package | Responsibility |
| --- | --- |
| `cmd/gateproof` | Thin CLI entrypoint; the `version` command is the only command in the bootstrap change. |
| `internal/app` | Composition root: the only package importing concrete language modules; assembles the registry, catalog, translator and engine ports. |
| `internal/architecture` | Repository-level enforcement tests: import boundaries and the synthetic-language extensibility test. |
| `internal/bootstrap` | Pins external development tools installed outside `go.mod` (gitleaks) via `go generate`. |
| `internal/domain` | Shared kernel: language identifiers, assessment states, severities, categories, versions. Deliberately tiny; scenario types live in catalog, gate types in gates, verdicts in evaluator. |
| `internal/catalog` | Scenario data model with load-time validation, the embedded catalog loader and deterministic queries. |
| `internal/engine` | Assessment lifecycle: the state machine with an explicit transition table, the orchestration skeleton over ports, and typed progress events. Performs no process execution and no filesystem access beyond workspace helpers. |
| `internal/evaluator` | Evidence-based judgment as pure logic: evidence matching with baseline subtraction, verdict determination, metrics. |
| `internal/gates` | Gate model with declared success and blocking criteria, the adapter contract, result and findings models, normalization. |
| `internal/i18n` | Translator over embedded `en`/`ru` bundles with stable dotted keys; English default and fallback. |
| `internal/language` | The language module contract, the containment-checked workspace, and the static registry. |
| `internal/language/contract` | The exported contract test kit every language module runs from its own tests. |
| `internal/language/golang` | The Go language module skeleton; behavior lands with roadmap change 02. |
| `internal/language/testlang` | The synthetic language module used by architecture tests. |
| `internal/mutation` | Deterministic template rendering, synthetic secrets, and add-only mutation application. |

## Boundary Rules

The rules are enforced by tests in `internal/architecture`, not by
convention:

1. **Only `internal/app` imports concrete language modules.** No other
   package may import `internal/language/golang` or
   `internal/language/testlang`. The core never branches on language
   identifiers; language-specific facts travel as generic metadata keys.
2. **No package imports `os/exec`.** Process execution belongs to the
   execution environment of roadmap change 03; the engine talks to a
   gate-runner port instead.
3. **All workspace file access is containment-checked.** Reads and
   writes go through `language.Workspace` and its `fs.FS` view; paths
   escaping the workspace root fail with `language.ErrEscapesWorkspace`,
   including symlink escapes.
4. **Scenario data is data-only.** Adding a scenario to the catalog
   requires no core package change; implementations are templates plus
   narrow hooks.
5. **Contract values are never localized.** Identifiers, statuses,
   verdicts and YAML/JSON values stay stable across locales; only
   human-facing messages come from `internal/i18n`.

## How to Add a Language Module

1. Create `internal/language/<lang>` implementing `language.Module`:
   identity, project detection, toolchain preparation, applicability
   evaluation and mutation validation. Operations are named in
   language-neutral terms — `ValidateMutation` runs the language's
   toolchain check, which is not necessarily a compiler.
2. Run the contract test kit from your module's tests:

   ```go
   func TestModuleSatisfiesContract(t *testing.T) {
       contract.Run(t, Module{}, fixture)
   }
   ```

   The fixture must contain files your detection reports at least one
   target for.
3. Register the module in `internal/app` (`New` or `NewWithModules`).
   That single line is the whole core change; `internal/architecture`
   tests prove detection, applicability, mutation and validation flows
   run for the new language without touching any other package.
4. The reserved `agnostic` language identifier cannot be registered; it
   addresses language-agnostic scenario implementations in the catalog.

## How to Add a Quality Gate Adapter

1. Implement `gates.Adapter`: a `Name` used in gate definitions and
   `Parse` turning captured stdout/stderr into normalized findings with
   the common fields populated. Unparseable output must return an
   explicit error — never silently empty findings.
2. Register the adapter in the gates registry at composition time.
   Adapters are independent of language modules.
3. Users reference the adapter by name in their gate definitions;
   `gates.Normalize` attaches findings or the adapter error to gate
   results.

Gate execution semantics stay in the gate model: commands run as direct
process invocations with the exact argument list (no implicit shell),
and blocking is decided by each gate's declared criteria, never inferred
from a nonzero exit code.

## Testing Conventions

- Test-driven development per `AGENTS.md`: failing test first, minimal
  implementation second.
- Table-driven tests with named subtests; one test file per source file.
- Every language module runs the contract kit
  (`internal/language/contract`).
- `internal/architecture` enforces the import boundaries and runs the
  synthetic-language extensibility flow.
- Mutation rendering uses golden files under `internal/mutation/testdata`.
- CI runs `go test -race ./...`, `golangci-lint run` (default linters
  plus gosec) and `gitleaks detect`; tools are pinned (`go install tool`
  and `go generate ./internal/bootstrap`).
