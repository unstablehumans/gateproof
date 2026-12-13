# Tasks

## 1. Module foundation and CI

- [x] 1.1 Create `go.mod` (`github.com/unstablehumans/gateproof`), `cmd/gateproof` with a cobra `version` command printing engine and catalog versions, and version constants in `internal/domain`. Verify: `go build ./...` succeeds and `go run ./cmd/gateproof version` prints the versions (test-first: version command output test).
- [x] 1.2 Implement the shared kernel in `internal/domain` (LanguageID, AssessmentState, Severity, Category, reserved `agnostic` language identifier). Verify: unit tests for value validation, unknown values rejected, and AssessmentState helpers pass, written before implementation.
- [x] 1.3 Add `.golangci.yml` (default linters + gosec) and the CI workflow running `go test -race ./...`, `golangci-lint run`, and `gitleaks detect`. Verify: all three commands pass locally on the branch before the workflow file lands.

## 2. Language module contract and registry

- [x] 2.1 Define the language module contract types in `internal/language` (identity, detection with generic metadata, toolchain preparation, applicability, mutation validation) plus the workspace file-access helpers with containment checks. Verify: failing-then-passing unit tests that an escaping path is rejected and nothing outside the workspace root is read or written.
- [x] 2.2 Implement the static registry. Verify: unit tests (written first) for sorted deterministic `Supported()`, duplicate identifier rejected, and explicit unsupported-language error on unknown lookup.
- [x] 2.3 Implement the synthetic `testlang` module and the exported contract test kit in `internal/language/contract`. Verify: the kit passes for `testlang` against a fixture workspace and a deliberately broken fake module fails the kit (negative test).
- [x] 2.4 Create the `internal/language/golang` skeleton: `Language()` returns `go`; all other operations return an explicit not-implemented error documented as landing in change 02. Verify: unit test asserts the identifier and the explicit error values; the module is registered in `internal/app`.

## 3. Scenario catalog

- [x] 3.1 Implement the scenario and implementation data model with bilingual description/recommendation fields and load-time validation. Verify: unit tests (written first) for duplicate identifier rejection, missing required field errors naming the field, and at most one agnostic implementation per scenario.
- [x] 3.2 Implement the embedded catalog loader and queries (by identifier, category, severity, selection profile) with a whole-catalog version. Verify: determinism unit test (repeated identical queries) and catalog version exposure test pass.
- [x] 3.3 Implement implementation selection: language-specific preferred, agnostic fallback, none when neither exists. Verify: unit tests covering all three selection outcomes.

## 4. Quality gate model and adapter contract

- [x] 4.1 Implement the gate model (name, executable, arguments, scope, adapter, timeout, declared success and blocking criteria) with validation. Verify: unit tests (written first) for valid definition accepted, duplicate name rejected, missing field error naming the field.
- [x] 4.2 Implement gate result and findings models (exit code, stdout, stderr, duration, timed-out marking; findings with file, line, rule, message, severity, source). Verify: unit tests for result capture fields and timed-out marking pass.
- [x] 4.3 Define the adapter contract and its registry. Verify: unit tests with a fake adapter prove normalization into findings and an explicit parse error on unparseable output (not silent zero findings).
- [x] 4.4 Implement blocking evaluation from declared criteria. Verify: table-driven unit tests for criteria satisfied → blocking, and nonzero exit without matching criteria → not blocking.

## 5. Mutation engine

- [x] 5.1 Implement mutation application as ordered add-only file operations. Verify: failing-then-passing unit tests for new files created, existing target rejected with unchanged file, and path escaping the workspace rejected with a containment error.
- [x] 5.2 Implement deterministic template rendering with golden files. Verify: golden-file test — the same implementation rendered twice into identical workspaces produces byte-identical file sets and contents.
- [x] 5.3 Implement the synthetic-secrets helper (fixed per-scenario marker values, no derivation from real material) and the mutation validation result mapping. Verify: unit tests that secret-like values are synthetic markers, and failed validation maps to INVALID, never MISSED (using a `testlang`-based fake).

## 6. Evaluator

- [x] 6.1 Implement evidence matching over normalized findings with baseline subtraction. Verify: table-driven unit tests for matching finding confirms detection, nonzero exit alone does not, and baseline-identical findings are ignored.
- [x] 6.2 Implement scenario verdict determination per the design rules (BLOCKED / DETECTED / MISSED / INCONCLUSIVE, ERROR/TIMEOUT/CANCELLED distinct). Verify: table-driven unit tests including negative cases — infrastructure error is not MISSED, blocking result without evidence does not block, all-gates-clean-no-evidence is MISSED.
- [x] 6.3 Implement metrics (Evaluated, Detection/Prevention/Miss/Escape Rate, Scenario Coverage) and incompleteness surfacing. Verify: unit tests for counts-derived rates, zero-denominator N/A, errors excluded from Evaluated, and distinct reporting of incomplete outcomes.

## 7. Assessment engine skeleton

- [x] 7.1 Implement the lifecycle state machine with an explicit transition table. Verify: unit tests (written first) for the happy-path transition sequence, terminal states rejecting further transitions, baseline failure → BASELINE_FAILED, cancellation → CANCELLED, timeout → TIMEOUT.
- [x] 7.2 Implement the orchestration skeleton over in-memory port fakes (source provider, workspace manager, gate runner, applicability evaluator). Verify: integration-style unit tests prove gates run on baseline before any mutation, failed baseline applies no mutations, per-scenario workspace isolation, and all gates run despite the first gate finding the defect.
- [x] 7.3 Implement typed progress events and the subscription interface. Verify: unit test that scenario completion emits an event with scenario identity and outcome to subscribers.

## 8. Localization foundation

- [x] 8.1 Implement the translator over embedded `en`/`ru` YAML bundles with stable dotted keys. Verify: unit tests for both locales resolving every shipped key and missing non-default keys falling back to English.
- [x] 8.2 Implement locale resolution (explicit choice, English default; the configuration step lands with change 02). Verify: unit tests for explicit-choice-wins and English default; a test asserting verdict names and scenario identifiers stay untranslated in Russian output.

## 9. Composition root and architecture enforcement

- [x] 9.1 Wire `internal/app` as the composition root (registry with the `golang` skeleton, catalog, engine skeleton, evaluator, i18n). Verify: unit test constructs the full stack with fakes and the package compiles with no other package importing concrete language modules.
- [x] 9.2 Add the import-boundary test based on `go list -deps`. Verify: the test passes; it asserts core packages import no concrete language module and no core package imports `os/exec` (boundary security check).
- [x] 9.3 Add the architecture integration test: run detection, applicability, mutation and validation flows through the engine using `testlang` and fakes. Verify: the flow completes with no changes to core packages (synthetic-language extensibility test, product requirements §23).
- [x] 9.4 Write the developer architecture overview (`docs/developer/architecture.md`): package map, boundary rules, how to add a language module or gate adapter. Verify: the documented package list matches the actual repository layout.

## 10. Final verification

- [x] 10.1 Run the full local gate set on the branch: `go test -race ./...`, `golangci-lint run`, `gitleaks detect`, and `openspec validate bootstrap-core-architecture`. Verify: all pass with zero skipped checks; CI workflow green on the branch.

## 11. Review fixes (PR #2)

- [ ] 11.1 Evidence matching requires both location and defect identity when both dimensions are declared; single-dimension specs match on that dimension alone. Negative tests: wrong rule in the expected file, expected rule in an unrelated file.
- [ ] 11.2 Per-gate workspace isolation: every gate runs on a fresh snapshot of the base workspace, so file changes by one gate never influence the remaining gates (MVP §8). Test: a marker written by gate A is invisible to gate B on baseline and mutated runs, while B still sees the mutation.
- [ ] 11.3 Cancellation and deadline checks after blocking phases: context is checked after the baseline gates and after each scenario's gates; the interrupted scenario gets a CANCELLED/TIMEOUT verdict, partial results are preserved and the terminal state event is emitted. Baseline-phase cancellation maps to CANCELLED/TIMEOUT, not BASELINE_FAILED. Tests: cancellation inside the last gate, deadline expiry during baseline, gate-local timeout distinct.
- [ ] 11.4 Scenario coverage uses Evaluated / Applicable per MVP §12: zero evaluated with applicable scenarios is 0%, N/A only when the denominator is zero. Delta scenario corrected accordingly.

## Workflow follow-up

- Review the change with the product owner, then archive with explicit approval (AGENTS.md requires explicit user approval for archiving).
- After archive, change 02 (`implement-project-and-configuration`) starts from this skeleton.
