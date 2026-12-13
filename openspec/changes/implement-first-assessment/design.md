# Design

## Context

Changes 01–03 delivered the engine orchestration, configuration, source capture,
workspaces and native execution, exercised with test doubles, a controlled
recording adapter and an empty catalog. See `proposal.md` for why the first
real assessment lands now.

Constraints that shape this design:

- Import boundaries (enforced by `internal/architecture`): only
  `internal/execution/native` imports `os/exec` directly; only `internal/app`
  imports concrete language modules; no other package may reach either.
- The engine reads configuration inside `Run` (capture), while native
  authorization must exist before any command starts.
- Evidence matching (`internal/evaluator`) is pure and exact:
  `EvidenceSpec.Files` entries compare against `gates.Finding.File`.
- `source.Policy` with no `Include` selector captures only the root
  configuration; the caller must define the source selection.
- All localization flows through `internal/i18n` with EN/RU parity; contract
  values never localize.

## Goals / Non-Goals

Goals:

- One command, one report, one adapter, five scenarios — each minimal but
  production-real.
- An end-to-end test that needs nothing but the Go toolchain.
- No behavioral change to the engine lifecycle, evaluation rules, metrics,
  mutation semantics, native execution, workspace management or source capture
  beyond evidence anchoring.

Non-Goals (design-level, on top of the proposal's):

- No report file output or persistence: the report goes to stdout.
- No Scenario × Gate matrix rendering; the model carries the full per-gate
  data and the terminal shows a compact per-scenario line. Change 07 renders
  the matrix.
- No third-party output translation; tool output stays as captured.

## Decisions

### D1. CLI shape and flow

`cmd/gateproof/scan.go` owns the cobra command, flags, signal handling, output
and exit codes; the flow is:

1. Parse flags: positional `path` (default `.`), `--config`, `--target`,
   `--locale en|ru`, `--format terminal|json`, `--timeout`, and
   `--min-prevention-rate` (percent 0–100).
2. Install a signal handler (SIGINT, SIGTERM) that cancels the assessment
   context with an explicit cause; the engine maps the cause to CANCELLED and
   scan exits 130.
3. Read the configuration: the explicit file, or `<path>/.gateproof.yaml`
   bytes, decoded with `config.Read`. Failures exit 2 with a localized
   diagnostic.
4. Ask the composition root to authorize the gates (D2) and locate the Go
   toolchain. Failures exit 4.
5. Run the assessment through `RunNative` with a fresh temp parent directory
   (removed after the run), a local source provider (D3) and a progress
   subscriber printing localized lines to stderr (D10).
6. Build the report (D7), render it to stdout in the requested format.
7. Classify the exit code (D9).

`internal/app` gains the scan-facing composition: configuration pre-reading
helpers, gate authorization, and the `RunNative` invocation with CLI-supplied
options. `cmd/gateproof` stays thin: cobra wiring, signals, stdout/stderr, exit
codes.

### D2. Gate authorization happens before RunNative, in the composition root

Native authorization requires the exact `(program, path, arguments)` triple per
command, but the engine binds gates from the configuration only during capture.
The engine offers no callback for this, and adding one is out of scope. The CLI
therefore pre-reads and validates the same configuration (deterministic
`config.Read`), then authorizes:

- For every repository gate and every declared target's gates (the selected
  target is not yet known), resolve the executable with a new
  `native.Resolve(program)` helper — a `exec.LookPath` wrapper living in
  `internal/execution/native`, the only package allowed to import `os/exec`.
  Duplicate `(program, arguments)` pairs are approved once.
- An unresolvable executable fails scan before the baseline with an explicit
  error naming the gate (exit 4: the configuration is valid, the host lacks
  the tool).
- `RunNative` adds the internal Go toolchain probes itself, and the executor
  delivers the localized warning once before the first command via the CLI's
  `Warn` sink.

Alternative rejected: an engine port that authorizes gates when they bind.
It is the right long-term shape for remote sources (where the CLI cannot
pre-read the default file) and lands with change 07; the double read of a
local file is deterministic, so both agree.

The source may change between the pre-read and capture; the engine re-validates
the captured bytes, and a diverging policy can only deny a command, never run
an unapproved one.

### D3. Source selection for scan

The CLI assembles the documented selection and hands the provider to the
composition root: `scanSource(dir)` supplies
`source.Policy{Include: all regular files}` — every file eligible except
what the capture policy itself prunes (repository administration data,
recognized sensitive names, files and content) and the default entry, byte
and time limits. This is the documented §5 selection rule for scan; the
architecture notes state it in one paragraph. No project input can relax
the boundaries.

The construction lives in the CLI, not `internal/app`: the source
package's contract is "policy supplied by the trusted caller", the CLI is
that caller, and keeping the edge out of `internal/app` prevents a test
import cycle with the source package's integration tests.

### D3a. Gate commands see the Go toolchain directory

The executor builds each command's environment from the approved tool's
directory plus private home, temp and cache paths — golangci-lint and
similar gates that shell out to language tools would not find `go`. The
composition root therefore exposes `filepath.Dir(options.GoPath)` on every
gate's PATH through `execution.Request.ToolPath`. The directory comes from
the composition's own host knowledge (the resolved `go` executable),
never from the ambient environment or the project, so the controlled
invocation boundary holds: entries must be absolute and are denied
otherwise.

### D4. Scenario paths are declared relative to the target root

Current evidence matching compares `EvidenceSpec.Files` with finding paths,
and mutation templates can address the target via `{{.TargetPath}}` — but
fixed workspace-relative evidence cannot follow a mutation into a nested
module, and `{{if .TargetPath}}` conditionals in every path are hostile to
scenario authors. Decision: both `FileSpec.Path` and `EvidenceSpec.Files`
(including `PerGate` overrides) are declared target-relative:

- Catalog validation rejects paths that are not valid relative paths
  (`fs.ValidPath` already covers implementation paths; evidence predicates
  gain the same check).
- The composition's mutator anchors rendered implementation paths at
  `target.Path` before `mutation.Apply`; workspace containment still applies.
- A new `catalog` helper anchors an evidence specification at the target root;
  the engine calls it once per scenario before verdict determination. The
  evaluator stays pure and unaware of targets.
- For a root target the join is the identity, so existing fixtures behave
  unchanged.

### D5. The five scenarios

All Standard (non-optional), Go implementations, add-only, stdlib-only so
applicability is unconditional for Go targets, exported functions so default
golangci-lint linters (`unused` in particular) stay quiet apart from the defect
itself. Files live under `internal/gateproof/<scenarioid>/` inside the target.

| ID | Category | Severity | CWE | Defect (Go) | Detected by | Evidence (files ∧ identity) |
| --- | --- | --- | --- | --- | --- | --- |
| CRYPTO-001 | crypto | high | CWE-916 | `md5.Sum` password digest | gosec via golangci-lint | rule `gosec` or message `G401`/`G501` |
| TLS-001 | tls | critical | CWE-295 | `tls.Config{InsecureSkipVerify: true}` | gosec via golangci-lint | rule `gosec` or message `G402` |
| INJ-002 | injection | critical | CWE-78 | `exec.Command("sh", "-c", userInput)` | gosec via golangci-lint | rule `gosec` or message `G204` |
| REL-001 | reliability | medium | CWE-754 | `os.Remove(path)` unchecked | errcheck via golangci-lint | rule `errcheck` |
| QLT-001 | quality | low | — | statement after `return` | `go vet`, govet via golangci-lint | message `unreachable code` |

The identity dimension mixes rules and messages deliberately: it validates the
EvidenceSpec vocabulary (exact rule match, message substring, per-dimension
alternatives) against real tool output shapes. `go vet` alone detects none of
the first four — an honest MISS that demonstrates the product's value; with
gosec enabled the same scenarios flip to DETECTED/BLOCKED. Each scenario
carries EN/RU descriptions and recommendations; the recommendations tell the
user which gate configuration detects the defect (e.g. "enable gosec in
golangci-lint").

Secret-like values are unused by these five; the synthetic-secrets machinery
stays exercised by its own unit tests until SECRET/LEAK scenarios arrive
(change 06).

### D6. Text adapter parsing and path normalization

`internal/gates` gains `TextAdapter` (name `text`), registered by the CLI in a
`gates.Registry` alongside nothing else — change 05 adds the rest.

Parsing, per line of the declared findings input (stdout and stderr channels
processed in order):

- Diagnostic shape: `^(.+):(\d+):(\d+): (.+?)(?: \(([^()]+)\))?$` — file, line,
  column, message, optional trailing rule marker (the golangci-lint text
  format puts the linter name there; gosec rule IDs travel inside the
  message).
- A line that has a location prefix (`\S.*:\d+:\d+:`) but fails the full shape
  (missing message, trailing junk) is a malformed diagnostic: explicit adapter
  error, incomplete result, no findings. This is the text adapter's honest
  share of "unparseable output is never silent".
- Lines without a location prefix are tool chatter: ignored.
- Empty findings from clean output are legitimate, not an error.

Paths: the adapter joins a relative reported path with the gate's scope to
produce a workspace-relative `Finding.File`. Absolute paths are left for the
runner, which relativizes them against `Workspace.Root()` after parsing when
the path lies inside the workspace (generic post-normalization, applies to
every adapter). Findings outside the workspace keep their absolute path and
simply never match evidence.

Alternatives rejected: a configurable regex adapter (bootstrap design assigns
text-adapter configuration specifics to change 05, and it would grow the
configuration schema now); a golangci-lint JSON adapter (one tool only, and
`go vet` — the gate that makes the E2E self-contained — would find nothing).

### D7. Report model v1

New `internal/report` package: `Build` turns an `engine.Result` plus run facts
into an immutable `Report`:

- Identity: `schema_version` (1), `assessment_id` (random UUID v4 from
  `crypto/rand` — uniqueness, not reproducibility, is the requirement), engine
  and catalog versions.
- Project and target: revision identity, target ID/language/path and its
  metadata (module path, declared and verified Go versions stay
  distinguishable as separate keys).
- Effective settings: profile, scenario counts, locale, format, timeout and
  output limits — never gate arguments (the engine already excludes settings
  from serialization; the report model has no field for them).
- Baseline and per-scenario gate runs: gate name, executable, exit code,
  duration, termination reason, timed-out flag, success and blocking flags,
  findings count, safe error category.
- Scenario results: ID, version, category, severity, CWE, verdict, reason,
  validation outcome, per-gate runs, the evidence findings that matched, and
  the scenario's localized description and recommendations (both locales
  carried; renderers pick).
- Metrics: the evaluator's counts and rates, completeness counters, final
  state, safe error summary, duration (measured by the CLI around the run).

The JSON serializer marshals `Report` directly (`encoding/json`, struct tags);
round-trip equality is tested. The terminal renderer is a separate function
taking the report, translator and locale.

### D8. Terminal rendering

Sections: header (assessment ID, state, duration), project/target, baseline
outcomes, one line per scenario (ID, severity, verdict, evidence summary),
distinctly surfaced unblocked high/critical scenarios, metrics with absolute
counts and N/A rates. Labels come from i18n; verdicts, statuses and IDs never
localize. Recommendations are printed for scenarios that escaped blocking.
The exact layout is free to evolve; snapshot tests pin EN and RU renderings
and the stability of contract values.

### D9. Exit codes and threshold confirmation

Classification order (first match wins), implemented in `cmd/gateproof` as a
small pure function over the report:

| Condition | Exit |
| --- | --- |
| configuration read or validation failed, or invalid invocation input (missing path, unsupported flag values) | 2 |
| state BASELINE_FAILED | 3 |
| state CANCELLED | 130 |
| state FAILED or TIMEOUT | 4 |
| completed, applicable > 0, evaluated == 0 (no credible results) | 4 |
| threshold requested and not confirmed | 1 |
| otherwise | 0 |

Threshold confirmation requires: state COMPLETED, at least one evaluated
scenario, zero incomplete scenarios (INVALID, INCONCLUSIVE, ERROR, TIMEOUT,
CANCELLED — NOT_APPLICABLE is a verdict, not incompleteness) and a prevention
rate at or above the requested minimum. The all-or-nothing incompleteness rule
is deliberately fail-safe: §14 forbids an incomplete assessment from
confirming a threshold, and partial-credit heuristics would be invented
policy. Misses without a threshold exit 0.

### D10. Progress on stderr

A subscriber over `engine.NewPublisher` writes one localized line per event —
state changes, scenario start/completion (with verdict), gate completion — to
stderr. JSON output stays pure on stdout because progress never touches it.
The printer lives in `cmd/gateproof`, using the app's translator.

### D11. Localization additions

New EN/RU key groups in `internal/i18n/locales`: `cli.scan.*` (command help),
`progress.*` (state, scenario, gate lines), `report.*` (section labels, metric
names, N/A), `scan.*` (configuration, executable and toolchain failures).
Every key ships in both bundles; the parity test in `internal/i18n` enforces
it.

### D12. Testing strategy

- Unit: text adapter table tests (diagnostic shapes, malformed lines, chatter,
  rule extraction, scope joins); report build (fields, no arguments,
  incompleteness, target facts); JSON round-trip; terminal render snapshots in
  EN and RU; exit-code and threshold-confirmation tables; progress printer.
- Per scenario (§23): golden-render determinism, applicability, add-only
  application, compile validation against a real local Go toolchain (the
  pattern `internal/language/golang` already runs), no unrelated diagnostics,
  evidence matching against recorded findings from real tool output shapes.
- Integration (default suite, real `go`): a full engine run on a fixture
  module with the text adapter and a `go vet` gate — QLT-001 BLOCKED,
  CRYPTO-001 MISSED, clean baseline.
- End-to-end: `cmd/gateproof` executes the scan command against a fixture
  directory with `.gateproof.yaml` and a `go vet` gate; asserts the stdout
  report, stderr progress separation, and exit codes 0 and 1 (threshold).
- Optional golangci-lint integration test resolving the pinned binary via
  `native.Resolve`; skips when absent so environments without the tool still
  pass. CI installs the pinned tools, so it runs there.
- `internal/architecture` runs unchanged and still passes: the adapter,
  scenarios and report add no import-boundary crossings.

## Risks / Trade-offs

- [golangci-lint text output drifts across versions] → The adapter pattern is
  conservative; evidence predicates combine location with either rule or
  message; the pinned-tool integration test catches drift at CI time.
- [Users without gosec see four MISSED scenarios on first run] → By design:
  the assessment is honest, and each scenario's recommendation names the gate
  configuration that detects it.
- [Tools emitting paths the adapter cannot normalize (outside the workspace,
  rewritten prefixes) yield false MISSED] → Mitigated for the common cases
  (scope join, in-workspace absolutization); remaining shapes stay visible in
  gate output retained in the result. Change 05 revisits with structured
  adapters.
- [Double configuration read (CLI + engine) diverges if the project changes
  mid-run] → Both reads validate; divergence can only deny execution, never
  approve something the user did not declare.
- [Report model will grow (matrix, saved reports, Web API) in change 07] →
  Fields are additive under a versioned schema; `schema_version` guards
  consumers.
- [The all-or-nothing threshold rule may fail CI on a single timeout] →
  Deliberate fail-safe per §14; the report names the incomplete scenarios.

## Migration Plan

Greenfield feature on `feature/implement-first-assessment`, TDD steps per
`tasks.md`, merged when `go test -race ./...`, the pinned golangci-lint,
gitleaks, `git diff --check` and `openspec validate --all --strict` are green.
Rollback is a branch revert; no data or users exist.

## Open Questions

- Exact terminal report layout (cosmetic; evolves freely under snapshot
  tests).
- Whether the optional golangci-lint integration test should gate CI or stay
  best-effort — decided when its runtime is measured; it skips cleanly either
  way.
