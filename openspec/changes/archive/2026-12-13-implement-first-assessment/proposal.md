# Proposal

## Why

Changes 01–03 can capture a project, prepare targets, orchestrate the lifecycle and
execute gates natively, but every ingredient of a real assessment is still missing:
the embedded scenario catalog ships empty, no production adapter normalizes real
tool output into findings, the CLI exposes only `version`, and no report exists.
This change delivers the roadmap's change 04 milestone: the first working
end-to-end assessment — `gateproof scan` on a local Go project with real gates,
real scenarios and a real report.

## What Changes

- Add the `scan` CLI command: local project (current or specified directory),
  explicit or default configuration, target selection, locale choice, terminal or
  JSON output, progress on stderr, threshold flag and the §14 exit codes
  including signal cancellation.
- Add the versioned report model (schema version 1) with terminal rendering and
  JSON serialization, built from the engine result: identity, versions, revision,
  target facts, baseline, scenario results with evidence, metrics, completeness
  and duration.
- Add the first production gate adapter — `text`, parsing Go-style diagnostic
  lines (`file:line:col: message (rule)`) into workspace-relative findings.
- Populate the embedded catalog with the first five scenarios (CRYPTO-001,
  TLS-001, INJ-002, REL-001, QLT-001), each with bilingual descriptions,
  recommendations, Go implementations, evidence specifications and automated
  tests.
- Anchor scenario implementation paths and evidence file predicates at the
  selected target's root, so mutations land inside the assessed module and
  evidence matches findings there for nested targets too.
- Wire the composition root for the CLI: host authorization of the validated
  configuration's gate commands, the localized native-execution warning and the
  progress publisher.
- Add EN/RU message keys for scan, progress and report labels.

## Capabilities

### New Capabilities

- `cli`: the command-line surface — the `scan` command's invocation and flags,
  host authorization of configured gates, output separation (report on stdout,
  progress on stderr), exit codes and signal cancellation.
- `reporting`: the versioned report model shared by interfaces and its
  renderings — report identity and content, terminal rendering in EN/RU, JSON
  serialization, explicit incompleteness and high/critical escapes.

### Modified Capabilities

- `quality-gates`: add the diagnostic text adapter — its parsing contract,
  path normalization to workspace-relative findings, malformed-line errors and
  treatment of non-diagnostic output.
- `scenario-catalog`: add target-relative path semantics for scenario
  implementations and evidence file predicates, with load-time validation.

## Impact

Depends on archived changes 01 (`bootstrap-core-architecture`),
02 (`implement-project-and-configuration`) and 03
(`implement-native-execution`). Reuses the engine orchestration, evaluator,
mutation engine, language modules, native runner, workspace manager, source
capture and configuration without behavioral change.

Code: `cmd/gateproof` (scan command, exit codes, signals), new `internal/report`
(model, terminal renderer, JSON serializer), `internal/gates` (text adapter),
`internal/catalog` (first scenarios, data-only), `internal/engine` (evidence
anchoring at the target root), `internal/app` (CLI composition: gate
authorization, warning, progress), `internal/i18n` (new keys). The architecture
import boundaries are unchanged; adding scenarios and the adapter follows the
existing data-only and registry seams.

See [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§6–7,
9–14, 21, 23–25 and 28 and the
[implementation roadmap](../../../../docs/product/implementation-roadmap.md)
(change 04 milestone).

## Non-Goals

- No additional gate adapters (golangci-lint JSON, SARIF, go test, gitleaks,
  configurable text patterns) — change 05.
- No scenario catalog completion beyond the first five (the remaining nineteen
  and the extended/optional profile composition) — change 06.
- No `init`, `validate`, `scenarios list/show` or `report` commands, no saved
  report viewing, no remote Git sources in the CLI — change 07.
- No Web service, API, sessions or report dashboard — changes 10–12.
- No changes to the engine lifecycle, evaluation rules, metrics, mutation
  semantics, native execution, workspace management or source capture.
- No new languages, no AST/LLM mutations, no custom catalogs.
