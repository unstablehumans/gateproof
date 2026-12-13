# Design

## Context

Change 04 left one production adapter (`text`) behind a stable seam: adapters
resolve by name from a registry, `Parse` receives only the gate's declared
findings input (selected stream or report file), the runner relativizes
absolute finding paths after parsing, and evidence matching consumes
`file + line + rule + message`. Nothing in this seam needs to change for the
remaining initial integrations; the work is new `Parse` implementations plus
one resolution seam for package-relative paths.

Real output formats were captured from the pinned tools before this design
(golangci-lint 2.16.0 JSON, gitleaks 8.30.1 JSON, `go test -json` test2json)
and anchor the field mappings and test fixtures below. Two repository facts
shape the plan: the Go CI job
installs pinned golangci-lint (`go install tool`) but not gitleaks, and
`docs/developer/configuration.yaml` — parsed by configuration tests — already
advertises a `go-test` adapter example without `-json`.

## Goals / Non-Goals

**Goals:**

- Every §9 initial integration except SARIF input is expressible:
  golangci-lint, go test, go vet, gitleaks, custom commands and configurable
  text patterns. SARIF input stays in the MVP scope (§9, §13) and is
  deferred to a dedicated later MVP change.
- Package-relative go test locations resolve to workspace-relative paths
  without user configuration, keeping evidence matching honest for
  subpackages.
- Matched secret material never reaches findings, reports or errors.
- Fixture-driven unit tests for every adapter plus integration coverage with
  the real pinned tools where CI provides them.

**Non-Goals (design-level, on top of the proposal's):**

- No change to the `Adapter` interface, the registry, the runner's execution
  or findings-input semantics, the evaluator, metrics or report model.
- No plain-text `go test` parsing; no SARIF adapter (deferred within the
  MVP, see Goals); no generic per-gate options map beyond the single
  `pattern` field.
- No module-path field in YAML; no language-module imports from
  `internal/gates`.

## Decisions

### D1. Adapter set and names

Four new adapters registered by the CLI composition root alongside `text`:
`golangci-lint`, `go-test`, `gitleaks`, `pattern`. Names are registry
strings; unknown names keep today's `ErrUnknownAdapter` path. `go vet` and
custom commands stay on `text`/`pattern` (proposal scope decision): `go vet`
emits diagnostic lines the `text` adapter already normalizes, and fixture
tests document that coverage. The SARIF input adapter is deferred to a
dedicated later MVP change; nothing in this design's seam (registry, `Parse`
contract, findings model) needs rework when it arrives.

### D2. Field mappings

| Adapter | File | Line | Rule | Message | Severity |
|---|---|---|---|---|---|
| `golangci-lint` | `Issues[].Pos.Filename` | `Pos.Line` | `FromLinter` | `Text` | `Severity` |
| `go-test` | failure output `file:line:` | captured line | enclosing test name | output text | absent → unknown |
| `gitleaks` | `File` | `StartLine` | `RuleID` | `Description` | absent → unknown |
| `pattern` | `file` group | `line` group | `rule` group | `message` group | absent → unknown |

`Rule = FromLinter` for golangci-lint mirrors the `text` adapter, where the
trailing marker is the linter name and gosec rule IDs travel in the message
(evidence specs match them by message substring). Paths resolve exactly like
`text`: scope-relative joining, absolute paths left for runner relativization.
JSON decoding tolerates unknown fields — tools add fields across versions —
but structural failures (not JSON, wrong types, missing shape) are explicit
adapter errors. This is the JSON analogue of the text adapter's
malformed-line strictness: honest errors, never silent zero findings.

### D3. Module-aware location resolution

`Gate` gains a runtime `Module` field (string, not parsed from YAML). The
engine, which already holds the selected target and its
`Metadata["module"]`, sets it on the gate copies it executes. The `go-test`
adapter strips the module prefix from each event's package import path to
derive the package directory and joins the reported file with it
(`example.com/mod/crypto` + `weak_test.go` → `crypto/weak_test.go`).
Module-relative paths from `-trimpath` race/panic output strip the same
prefix; non-trimpath absolute paths pass through to the runner's existing
relativization. Without a module path the adapter falls back to scope
joining, which is correct for packages at the gate scope.

Alternatives rejected: a user-declared `module` YAML field (duplicates what
the language module already detects, adds user error surface); scope-joining
only (silently wrong paths for subpackages → false MISSED verdicts);
extending `Parse` with workspace access (contract churn across all adapters
and tests for one consumer). The data-through approach keeps
`internal/gates` language-agnostic: it consumes a string, not a module.

### D4. Pattern adapter configuration

`Gate` gains `Pattern` (string). In YAML a gate may declare
`pattern: <regex>` with named capture groups `file`, `line`, `rule`,
`message` (file and message required). The configuration parser validates at
load: the expression compiles, the required groups exist, and the field is
present only when `adapter: pattern`. Parse-time semantics follow `text`:
matching lines become findings, non-matching lines are chatter, clean output
is legitimate zero findings. Validation at load keeps the fail-fast posture
of §10 instead of surfacing a broken pattern as an adapter error mid-run.

Alternative rejected: a generic `options` map on gates — speculative until a
second configurable adapter exists; one field is enough for the MVP's
"настраиваемый text adapter".

### D5. go-test event parsing

The adapter processes `go test -json` line events. For each `output` event it
records the package and the enclosing `Test` name (present for test-scoped
events); a line whose trimmed text matches the diagnostic shape
`file:line: (col: )?message` becomes a finding attributed to the innermost
enclosing failing test. Package-level events without a test produce findings
with an empty rule (compile failures, race output, panics). A stream that is
not a sequence of JSON event lines is an explicit parse error — a gate
configured without `-json` fails loudly and stays incomplete, which is the
correct honest outcome rather than invented plain-text parsing.

### D6. Severity mapping

A single shared mapping: golangci-lint severity names
(low/medium/high/critical, case-insensitive) map to the domain severities.
Absent values leave severity unknown; unrecognized values also stay unknown
and never fail the run — severity is report metadata, not an evaluation
input.

### D7. Gitleaks secret hygiene

The adapter decodes the full gitleaks finding (it must tolerate the tool's
full schema) but copies only `RuleID`, `Description`, `File`, `StartLine`
into findings. `Secret` and `Match` are dropped at the boundary; adapter
errors describe positions and causes, never raw values, following the
runner's existing safe-error pattern. Gate examples in developer docs
recommend `--redact` as defense in depth; correctness never depends on it.

### D8. Test strategy

- **Unit (always run):** table tests per adapter over fixtures in
  `internal/gates/testdata/`, each fixture carrying a provenance comment
  (tool and version it was captured from). Negative fixtures: invalid JSON,
  non-test2json streams, secret-bearing gitleaks
  output (assert absence of secret material in findings).
- **Integration (skip when tool missing):** run pinned golangci-lint and
  gitleaks against tiny synthetic workspaces through the real runner and
  assert normalized findings; `go test`/`go vet` gates run from the toolchain
  in extended scan E2E cases, exercising adapters end-to-end including
  module-path resolution on a subpackage. CI installs golangci-lint today;
  this change adds the bootstrap gitleaks install to the Go CI job so
  integration coverage is enforced there while local runs without the binary
  degrade to fixtures.
- **Regression:** every existing `text`/runner/evaluator test stays green
  unchanged.

### D9. Composition and documentation

`internal/app` registers all adapters in one registry construction.
`docs/developer/configuration.yaml` gains `-json` on the `go-test` example
and a `pattern`-adapter gate example, keeping the test-parsed document a
faithful schema sample. New configuration diagnostics (`pattern` reason) get
EN/RU keys in `internal/i18n`.

## Risks / Trade-offs

- [go test output varies across subtests, panics, races] → only documented
  shapes normalize; everything else is an explicit parse error. Incomplete
  results are honest; silent misses are not.
- [golangci-lint/gitleaks JSON schema drift] → unknown fields tolerated,
  pinned-version fixtures plus real-tool integration tests guard the mapped
  fields.
- [CI runs `go test` with a 30s timeout] → synthetic integration projects
  stay two-to-four files; integration tests skip on missing tools; gitleaks
  install is cached by the standard Go module cache.
- [User-supplied regex on adversarial output] → output size is already
  bounded by the declared output limit; the expression compiles once at
  configuration load.
- [Module path absent (non-Go target, missing metadata)] → documented
  fallback to scope joining; go-test on non-Go targets is not an MVP
  configuration anyway.

## Migration Plan

Purely additive: no existing configuration, adapter or report behavior
changes; existing configs parse identically. Rollback is a revert of the
commit range; no persisted state is affected.
