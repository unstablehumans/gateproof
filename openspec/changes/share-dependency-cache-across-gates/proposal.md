# Proposal

## Why

Every gate invocation starts with empty caches: gate commands run with a
private per-invocation home and no cache environment, so each of the
`(scenarios + 1) × gates` runs downloads the project's modules again and
rebuilds from scratch, and every run depends on the network. Bounded
parallel scenario execution multiplied throughput but left this per-run
cost untouched and deferred the shared cache to a separate change.
[MVP v1.2 §23](/docs/product/gateproof-mvp-requirements.md) requires
offline operation once dependencies are available and §27 leaves
dependency resolution and caching to design; this change realizes that
for gate runs.

## What Changes

- The language module contract gains a dependency preparation operation.
  The engine invokes it exactly once per assessment on the unmodified
  baseline workspace, after toolchain preparation and before the baseline
  gates, so baseline and scenario gates all run against dependencies that
  are already resolved.
- The Go module implements preparation by resolving the dependencies
  needed to build and test the selected module into the caller-resolved
  host module cache from the pinned public proxy, without building or
  running project tests. A vendored module needs no download, and later
  assessments reuse resolved dependencies.
- Gate commands receive a fixed environment supplied by the trusted host
  composition. For Go it points the commands at the caller-resolved host
  module and build caches and disables dependency fetching (`GOMODCACHE`,
  `GOCACHE`, `GOPROXY=off`, `GOTOOLCHAIN=auto`, `GOENV=off`, `GOWORK=off`).
  Baseline and scenario gates run under the same policy, offline, and
  reuse build artifacts. Private per-invocation home and temporary storage
  are unchanged.
- **BREAKING**: a gate that relied on downloading modules or tools during
  its own run, for example `go run example.com/tool@version`, now fails
  like any failing gate, with the go command's own diagnostic and without
  fetching. Supported gate tools are natively installed ([MVP §20]) and
  the project's own build and test dependencies are prepared before the
  baseline.
- A preparation failure ends the assessment in FAILED before any gate
  runs; it is never reported as a baseline failure, a verdict or
  evidence. Interruption during preparation maps to CANCELLED or TIMEOUT
  like other preparation work.
- No coordination mechanism is introduced. Preparation is a sequential
  step that completes before scenario scheduling, and concurrent access to
  the host caches by other processes relies on the file locking of the Go
  module and build caches.

### Non-goals

- Cross-job cache sharing in the Web runner: it keeps its per-job cache
  directories, so each job prepares once and its scenarios reuse the
  result. Sharing caches between jobs is a Web track follow-up.
- Sharing the `golangci-lint` analysis cache or any other tool cache
  besides the Go module and build caches.
- Reducing the per-scenario and per-gate workspace copies.
- Dependency preparation for languages other than Go. The contract
  addition is language-neutral; the synthetic test language completes it
  without work.
- New progress events, CLI options, configuration keys or report fields,
  and changes to the native execution warning. The warning already
  discloses dependency fetches by internal Go operations, which is what
  preparation is.
- Product requirements. No amendment is needed: §8 ordering is unchanged
  because preparation is part of target preparation before the baseline,
  §23 offline operation is realized, and §27 leaves caching to design.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `assessment-engine`: dependency preparation runs once per assessment
  after toolchain preparation and before the baseline. Its failure is a
  preparation failure, not a baseline failure, and a gate that needs an
  unprepared dependency is an unsuccessful run that never counts as
  detection.
- `language-modules`: the module contract covers dependency preparation.
  The Go module resolves the selected module's build and test
  dependencies into the caller-resolved host caches once, and Go gates run
  offline against those caches.
- `native-execution`: gate commands may receive a closed environment
  supplied by the trusted host composition. Gate requests still carry no
  environment, and gate commands do not fetch dependencies.

## Impact

- Roadmap track: post-MVP, user-requested follow-up on the Core Engine
  track shared by CLI and Web. Prerequisites are the archived
  `enable-go-remote-toolchain-and-modules` (caller-resolved host caches
  and the pinned proxy) and the archived `parallelize-scenario-execution`
  (which deferred this optimization). Both are implemented and archived;
  no MVP change is reopened.
- Shared contracts owned here: the language module contract
  (`language-modules`), the gate environment policy (`native-execution`)
  and the preparation ordering (`assessment-engine`). The only active
  change, `repair-loopback-web-setup`, owns `assessment-backend` and
  `web-configuration-editor` — no overlap. The Web runner is not
  modified.
- Implementation surface (separate PR after planning approval):
  `internal/language` (contract, contract test kit, test language no-op),
  `internal/language/golang` (preparation, gate environment),
  `internal/engine` (one preparation call in target preparation),
  `internal/execution/native` (composition-supplied gate environment) and
  `internal/app` (policy command and wiring), with tests in each.
- Testing: unit and integration tests for the environment policy,
  preparation ordering and failure mapping, and contract test kit
  coverage; a network-gated end-to-end scan proving that gates run with
  fetching disabled and that a later assessment performs no download;
  parallel scenario tests under the race detector.
- Security posture: gate commands lose the ability to download modules,
  so only internal operations that never run project code fetch. Gate
  commands gain read and write access to the caller-resolved host Go
  caches, which `design.md` evaluates against the trusted-environment
  execution model ([MVP §14, §18]). Containment checks for the cache
  directories, workspace isolation, private home and temporary storage,
  masked logs and cleanup guarantees are unchanged.
