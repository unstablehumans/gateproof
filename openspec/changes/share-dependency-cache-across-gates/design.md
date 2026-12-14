# Design

## Context

See `proposal.md` for motivation. Relevant constraints verified in the
current code:

- Gate commands are non-internal requests. `internal/gates/runner.go`
  builds them without `Env`, and `internal/execution/native/command.go`
  gives every invocation a private `HOME`, `TMPDIR` and `XDG_CACHE_HOME`
  and denies any `Env` on non-internal requests. Go derives its default
  module and build cache locations from `HOME`, so every gate invocation
  starts with empty caches and, with the go command's default proxy
  settings, may download into scratch that is removed after the command.
- Internal Go operations already share the caller-resolved host caches.
  `app.RunNative` resolves them, validates them against the assessed
  source with `workspace.CheckCache` and passes them to
  `golang.NativeTools`, whose `goEnvironment()` sets `GOTOOLCHAIN=auto`,
  the pinned `GOPROXY`, `GOSUMDB`, `GOENV=off`, `GOWORK=off`, `GOMODCACHE`
  and `GOCACHE`.
- `engine.Run` prepares the target (`detect`, bind gates, authorize,
  `PrepareToolchain`), evaluates applicability, runs the baseline gates
  and only then calls `scheduleScenarios`. Everything before the baseline
  is sequential.
- The composition already carries language-specific wiring: `RunNative`
  authorizes the fixed internal argument vectors (`VersionArgs`,
  `CheckArgs`), injects `PrepareHome` and configures the executor per
  assessment (`Locale`, `Timeout`, `OutputBytes`, `Workspaces`,
  `Scratch`, `Policy.Commands`).
- Project configuration has no environment surface: the strict parser
  (`internal/config/parser.go`) rejects unknown keys, so a gate
  definition cannot carry environment values.
- The Web runner passes per-job cache directories through
  `NativeOptions` (`cmd/gpweb/runner.go`).
- The archived `implement-native-execution` design chose private gate
  caches with "measure before introducing shared caching". This design
  supersedes that decision for gate commands; the implementation PR
  records before and after timings.

Empirical go behavior (verified with the local go1.26.0):

- `go help mod download`: "With no arguments, download applies to the
  modules needed to build and test the packages in the main module: the
  modules explicitly required by the main module if it is at 'go 1.17'
  or higher, or all transitively-required modules if at 'go 1.16' or
  lower."
- Download writes nothing to standard output and may print progress and
  errors to standard error, so the exit status is the success criterion.

## Goals / Non-Goals

**Goals:**

- Gate commands never download: the target's dependencies are resolved
  once, before the baseline.
- Baseline and scenario gates run under one deterministic environment,
  because the assessment compares them.
- Unmodified packages' build artifacts are reused across scenarios and
  assessments while workspace isolation, private home and temporary
  storage stay as they are.
- The core stays language-agnostic; Go specifics live in the Go module
  and the composition.

**Non-Goals:**

- No coordination mechanism (no single-flight, no lock files).
- No new progress events, CLI options, environment variables or
  configuration keys.
- No opt-out that lets gates fetch; no sharing of tool caches other than
  the Go module and build caches; no cross-job caches in the Web runner.

## Decisions

### D1: Preparation is a sequential engine step, not a coordination pattern

The engine calls the language module's `PrepareDependencies` once in
`Assessment.prepare`, directly after `PrepareToolchain`. Exactly one
caller exists per assessment by construction, and it completes before
`scheduleScenarios` starts any worker.

- The property single-flight provides (one concurrent caller computes,
  the rest wait for its result) is not needed: there are no concurrent
  callers. This design deliberately does not use the pattern's name.
- Across processes (two CLI scans, Web jobs if they ever share caches)
  the go command's own locking applies: both caches use file locking, so
  concurrent downloads of the same module are serialized and deduplicated.
  This is the reliance the archived `enable-go-remote-toolchain-and-modules`
  design already made.
- Alternative rejected: lazy population, where the first gate invocation
  to miss downloads while others wait. It needs in-process coordination
  across scenario workers plus cross-process locking, and it makes the
  downloader an untrusted gate command.
- Alternative rejected: a lock file around preparation. It duplicates the
  go command's locking and adds a host artifact and stale-lock handling.

### D2: Prepare before the baseline gates with an explicit internal command

An explicit step makes the baseline gates the first consumer of the same
prepared dependencies the scenarios use.

- Baseline and scenario gates then run under identical conditions, which
  the baseline-versus-scenario comparison relies on.
- A resolution problem surfaces as a preparation failure before any gate,
  never as a misleading gate failure inside a scenario.
- Alternative rejected: let the baseline gates populate the shared cache
  with network allowed and switch scenarios to offline. It needs a
  phase-dependent environment in the gate path, covers only what the
  baseline gates happen to need, makes the two phases run under different
  conditions, and reports a missing module as a scenario gate failure.

### D3: `go mod download` without arguments

Preparation runs `go mod download` as an internal request, in the selected
target's scope, with `goEnvironment()`, authorized as a fixed policy
command next to `VersionArgs` and `CheckArgs`.

- Before invoking the go command, preparation reads the selected manifest
  and rejects escaping local replacements exactly like the mutation check,
  so the go command never dereferences a path outside the project.
- Without arguments it resolves exactly the modules needed to build and
  test the main module's packages, which is the package set that
  `go test ./...`, `go vet ./...` and `golangci-lint` load.
- Success is a zero exit status. Benign progress on standard error is
  ignored. A nonzero exit fails with `golang: dependency preparation
  failed`, without raw tool output; interruption propagates as the
  context error. The command downloads only; it never builds or runs
  project code.
- Preparation does not warm the build cache. The baseline gates warm it,
  and scenarios reuse the artifacts of packages their mutation did not
  change.
- Alternative rejected: `go mod download all`. It downloads the whole
  build list, including modules the build never needs, and fails on
  `go.sum` gaps that are irrelevant to the build.
- Alternative rejected: a compile-based warm-up (`go test -c` on the
  baseline). It couples dependency resolution to compilation and pays
  the compile even when only downloads are missing.
- Alternative rejected: no step, relying on mutation validation to fill
  the cache. Validation runs per scenario inside parallel workers, which
  is the concurrent herd this change removes.

### D4: The composition supplies the gate environment to the executor

`native.Executor` gains `GateEnvironment`, set once by `app.RunNative`.
`command()` adds it to every non-internal command after the private
`HOME`, `TMPDIR` and `XDG_CACHE_HOME`, with the validation internal
environment already has: non-empty names without `=` or NUL, none of the
reserved keys (`PATH`, `HOME`, `TMPDIR`, `XDG_CACHE_HOME`, `LANG`,
`LC_ALL`), otherwise `ErrDenied` before a process starts.

- Internal requests keep using `Request.Env` and never receive the gate
  environment: they are the operations that must be able to fetch.
- `execution.Request`, `gates.Runner` and the engine ports are unchanged,
  and the rule "a gate request carries no environment" stays untouched.
- Alternative rejected: a trusted-environment field on the request,
  threaded through `GateRunner.RunGate`. It changes the engine port and
  its test doubles and opens a second environment path on requests.
- Alternative rejected: attaching the environment to gate definitions as
  runtime metadata, like the module path. Host paths would travel in gate
  values and risk reaching reports.

### D5: The contract gains `PrepareDependencies`; the Go gate environment is composition wiring

`language.Module` gains `PrepareDependencies(ctx, workspace, target)
error`, a language-neutral operation next to `PrepareToolchain`. The
synthetic test language completes it without work, and the contract test
kit calls it and checks that it succeeds and changes no workspace file.
A new language needs no core change: its module resolves dependencies
into the host caches the composition handed it.

The gate environment is target-independent for Go (host cache locations
plus fixed policy), so `golang.NativeTools` exposes it and `RunNative`
wires it next to the existing language-specific wiring. When either cache
location is not configured the accessor returns nothing and gates behave
as today: gates are never put offline without a cache to read.

- The requirement that module operations stay inside the workspace is
  read with the caller-resolved host caches as the sanctioned outside
  location, the carve-out the toolchain requirement already established.
  Preparation follows it: downloads write only to those caches.
- Alternative rejected: an optional capability found by type assertion. A
  module that forgets it silently skips preparation, and the contract
  test kit cannot check it.
- Alternative rejected: returning the gate environment from the contract
  operation. It couples a target-independent value to a target-specific
  operation and requires the request change rejected in D4.

### D6: Go gate environment values

| Variable      | Value                    | Reason                                            |
|---------------|--------------------------|---------------------------------------------------|
| `GOMODCACHE`  | host module cache        | resolved and validated by the composition          |
| `GOCACHE`     | host build cache         | resolved and validated by the composition          |
| `GOPROXY`     | `off`                    | gates fetch no module and no toolchain             |
| `GOTOOLCHAIN` | `auto`                   | use the toolchain the version probe already cached |
| `GOENV`       | `off`                    | no user Go configuration                           |
| `GOWORK`      | `off`                    | no workspace discovery                             |

- `GOSUMDB` is not set because nothing is fetched. `GOFLAGS` is not set,
  so gate arguments and the default module mode stay as configured.
- A newer toolchain required by the manifest was downloaded by the
  version probe into the module cache; `auto` finds it without network.
- Alternative rejected: the pinned proxy for gates with fetching allowed.
  It restores network dependence, lets code executed by gates trigger
  downloads, and makes "only preparation downloads" unenforceable.
- Consequence: a gate such as `go run example.com/tool@version` fails
  unless the tool module is already in the host module cache. Accepted
  as the breaking change listed in the proposal; supported gate tools are
  natively installed ([MVP §20]).
- Consequence found in review: `GOWORK=off` also disables Go workspace
  mode for gates. A repository whose gates rely on a `go.work` file, for
  example a root `go test ./...` without a root `go.mod`, is not
  supported. The README says so; workspace support, which needs
  preparation of every module in the workspace, is a follow-up change.
  Kept by owner decision, because removing only this variable would leave
  workspace-wide gates short of modules on a cold cache.

### D7: Host-shared persistent caches for gates, including the build cache

Gates use the same two directories as internal operations. Build
artifacts of dependencies are reused across the baseline, all scenarios
and later assessments, because dependencies are compiled from the stable
module cache paths. The assessed module's own packages are recompiled in
every gate run: each gate works in a fresh workspace copy at a new path
unless the gate passes `-trimpath`. The build cache is content-addressed,
so reuse does not change results.

- Alternative rejected: per-assessment directories. They need allocation,
  wiring and cleanup, give up reuse across assessments, and their
  containment of cache writes does not matter under the threat model in
  Security Boundaries. They remain the fallback if a deployment model
  ever needs it.

### D8: Modules in vendor mode skip the download

Preparation skips the download when gate commands use vendor mode: the
selected module has a vendor directory and its manifest's `go` directive
is at least 1.14, the version from which the go command defaults to
vendor mode. Older directives leave gates in module mode, so their
dependencies are downloaded as usual. Gates receive the environment in
both cases; it is harmless in vendor mode.

### D9: Failure mapping and observability

- A preparation failure fails the assessment in PREPARING as
  `engine: prepare dependencies: …`. No baseline, mutation or verdict
  exists. Cancellation and deadline map to CANCELLED and TIMEOUT through
  the existing `finish` logic.
- A gate that needs an unavailable dependency fails the way any failing
  gate does: the go command exits nonzero without downloading, and the
  gate's declared criteria classify the exit. During the baseline that
  ends the assessment in BASELINE_FAILED, with the gate's compiler
  diagnostics as findings and no mutation; in a scenario it follows the
  existing gate-failure evaluation, and such diagnostics never match the
  injected defect, so they contribute no detection. The delta scenarios
  that describe this case as an incomplete run are corrected by a
  follow-up planning PR (owner decision).
- Preparation belongs to the PREPARING state; no progress event is added,
  because a new event would change the Web event contract owned by another
  track. The native execution warning already discloses dependency fetches
  by internal Go operations, and its text is unchanged.

### D10: The Web runner keeps per-job caches

Each job prepares once and its scenarios reuse the result. Sharing caches
between jobs is a Web track follow-up; D1's reliance on the go command's
locking covers it when it comes.

## Security Boundaries

- Trust sources for the gate environment: host cache locations from
  `NativeOptions` or `HostGoCaches()`, already validated not to overlap
  the assessed source, and constants in the Go module. No project input
  path exists: the configuration parser rejects unknown keys and gate
  requests carry no environment.
- Enforcement point: the executor is the only place a command environment
  is assembled. Reserved or malformed names fail with the `ErrDenied`
  sentinel before a process starts, so no environment value reaches logs
  or diagnostics.
- Fetch-capable operations (`go version`, `go mod download`, `go test -c`)
  download or compile only; none executes a project binary. Gate commands,
  which may execute project test code, lose the ability to fetch.
- New exposure: code executed by gates can write to the host Go caches.
  - Native execution runs gate processes directly with the user's
    privileges in trusted environments ([MVP §14, §18]); a hostile test
    binary could already write to those paths, so the scratch caches were
    cleanliness, not a boundary.
  - Go's caches are content-addressed and checksum-verified at download.
    Accidental pollution self-corrects; deliberate poisoning requires an
    attacker crafting entries.
  - Verdict impact is bounded by evidence matching: a failure unrelated to
    the injected defect does not count as detection.
  - Container isolation is the post-MVP remedy.
  - Residual risk is accepted by product decision, as the archived
    `enable-go-remote-toolchain-and-modules` change accepted host-cache
    writes for internal operations.

## Risks / Trade-offs

- [Gates that download during their own run stop working] → they fail as explicit incomplete runs with the go command's own error in the gate output; listed as breaking in the proposal; an opt-out could later be added in the composition without touching the ordering.
- [Project code executed by gates can write to host caches] → Security Boundaries above; per-assessment caches remain the fallback.
- [A gate needs a module outside the prepared set] → the gate fails with the go command's own diagnostics (for example `missing go.sum entry` or `module lookup disabled by GOPROXY=off`) and performs no download; a failing baseline ends the assessment before any mutation, and the diagnostics never count as detection. Coverage for `go test`, `go vet` and `golangci-lint` comes from the network-gated end-to-end test and from the network-free integration tests that CI runs.
- [A cold first run shows no sub-progress in interfaces] → PREPARING state and the existing warning; a progress event can follow through the Web contracts.
- [Gate durations differ from cold-cache runs] → durations are recorded per run and are not an evaluation input.
- [Host cache growth from assessed projects] → the same as building those projects on the host; the go command trims its build cache and `go clean` stays available; Web per-job caches are removed with the job.
- [Concurrent writers to the host caches] → the go command's file locking, already relied on by internal operations under parallel scenarios.
- [One more internal command per assessment] → near-instant when the cache is warm; bounded by the assessment deadline and the executor timeout.
- [Results depend on host cache state] → the same property as builds on the host; the effective toolchain version is still verified and recorded.

## Migration Plan

No configuration, flags, persisted state or report format change. Rollback
is reverting the implementation PR: gate commands return to private caches
with fetching allowed. Nothing needs cleaning up, because the caches are
the host's standard Go caches. The release note states that gates run
offline against the host caches and that `go run pkg@version` gates must
switch to natively installed tools.

## Open Questions

None.
