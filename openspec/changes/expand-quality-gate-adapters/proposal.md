# Proposal

## Why

Change 04 delivered the first end-to-end assessment with exactly one production
adapter: `text`, for Go-style diagnostic lines. The MVP's initial gate
integrations (requirements §9) — golangci-lint, go test, go vet, gitleaks,
custom commands and the configurable text adapter — cannot be expressed with
it: golangci-lint and gitleaks report JSON, and per-line regex formats need
user-declared patterns. Until those adapters exist, an assessment against
most real quality gates can only end in adapter errors or chatty zero-finding
runs, so the roadmap's Phase 2 cannot deliver a working CLI for real
toolchains.

## What Changes

- Add the `golangci-lint` adapter: normalizes golangci-lint v2 JSON output
  (`Issues[].{FromLinter, Text, Severity, Pos}`) into findings, with
  scope-relative path resolution identical to `text`.
- Add the `go-test` adapter: normalizes `go test -json` (test2json) events —
  failing-test output lines, package-level failures and race/panic output —
  into findings. Package-relative locations resolve against the package
  directory derived from the event's import path with the module path removed.
- Add the `gitleaks` adapter: normalizes gitleaks JSON reports into findings
  and never carries matched secret material (`Secret`, `Match`) into findings
  or adapter errors.
- Add the `pattern` adapter: a configurable text adapter driven by a
  per-gate regular expression with named capture groups, declared as a new
  `pattern` field in the gate YAML and validated at configuration load.
- Let the engine enrich gate copies with the selected target's module path
  (from language-module target metadata) so package-relative tool locations
  resolve without user configuration; `go-test` falls back to scope-relative
  joining when no module path is available.
- Map adapter-reported severities (golangci-lint severity names) onto the
  finding severity field; unmapped values stay unknown and are not errors.
- Register the new adapters in the CLI composition root and add EN/RU message
  keys for the new configuration diagnostics.
- `go vet` and custom commands keep their existing coverage: diagnostic-shaped
  output through `text`, everything else through `pattern`. This change adds
  fixture tests documenting that coverage, not dedicated adapters.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `quality-gates`: new normalization contracts for the golangci-lint, go-test,
  gitleaks and pattern adapters, package-relative location resolution through
  the target module path, secret-material exclusion, and severity mapping.
- `configuration`: the gate schema gains the `pattern` field with load-time
  validation (compilable expression, required named capture groups, only for
  the `pattern` adapter).

## Impact

Roadmap: Phase 2, change 05 (`expand-quality-gate-adapters`). Prerequisites
01–04 are archived; the Phase 2 track has no active change. Phase 4A
(`implement-web-report-analysis`) runs on its own track and is unaffected:
the report model, evaluation rules and metrics are unchanged, and Phase 2 owns
the shared report model this change deliberately does not touch.

Code: `internal/gates` (new adapters, pattern option on the gate model),
`internal/config` (gate YAML `pattern` field and validation),
`internal/engine` (module-path enrichment of gate copies before runs),
`internal/app` (composition-root adapter registration),
`internal/i18n` (new diagnostic message keys), `internal/gates/testdata`
(pinned tool-output fixtures). No changes to the engine lifecycle, evaluator,
mutation engine, language modules, native runner semantics, report model, or
Web code.

Security: the gitleaks adapter drops matched secret material before findings
exist and reports parse failures without echoing raw content, extending the
existing §18 masking posture to the adapter layer.

See MVP requirements §§9 (gate contract and initial integrations), 10
(configuration validation), 11 (evaluation), 18 (masking), 21 (localization)
and 23 (testing), and the implementation roadmap (Phase 2, change 05).

## Non-Goals

- No scenario catalog changes — no new scenarios, evidence specifications or
  profiles (change 06 owns those; this change's fixtures may inform them but
  the catalog stays data-frozen).
- No CLI surface changes: no new commands, flags or report renderings
  (change 07).
- No plain (non-JSON) `go test` output adapter: test2json is the contract; a
  gate without `-json` fails parsing explicitly and stays incomplete.
- No dedicated `go vet`, `gosec` or custom-command adapters: diagnostic output
  is covered by `text`, and §9 already excludes gosec as a separate
  integration.
- No SARIF adapter in this change: SARIF input support stays within the MVP
  scope (§9 lists it among the initial integrations, §13 allows it as input)
  and lands in a dedicated later MVP change; this change's adapter seam
  already accommodates it without rework.
- No SARIF export, PDF or HTML outputs: SARIF is input-only in the MVP.
- No changes to evaluation semantics, metrics, verdicts, report model,
  evidence matching rules or the adapter registry/error contract beyond the
  new adapters themselves.
- No module-path field in user YAML: the module path is engine-provided
  runtime metadata, not user configuration.
- No JavaScript/TypeScript tooling or language modules (post-MVP).
- No dynamic plugins or third-party adapter discovery (§4, §24).
