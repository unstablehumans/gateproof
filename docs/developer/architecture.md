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
| `cmd/gpweb` | Trusted loopback service composition, runner and supervisor modes. |
| `internal/backend` | API v1, execution-free review, sessions, scheduling, event replay and temporary reports. |
| `cmd/gateproof` | Standalone commands, flags, locale resolution, progress on stderr, report on stdout, exit codes and signal handling. |
| `internal/app` | Composition root: the only package importing concrete language modules; assembles the registry, catalog, adapter registry, translator and engine ports, authorizes gate commands and runs native assessments. |
| `internal/architecture` | Repository-level enforcement tests: import boundaries and the synthetic-language extensibility test. |
| `internal/bootstrap` | Pins external development tools installed outside `go.mod` (gitleaks) via `go generate`. |
| `internal/domain` | Shared kernel: language identifiers, assessment states, severities, categories, versions. Deliberately tiny; scenario types live in catalog, gate types in gates, verdicts in evaluator. |
| `internal/catalog` | Scenario data model with load-time validation, the embedded catalog loader and deterministic queries. |
| `internal/engine` | Assessment lifecycle: the state machine with an explicit transition table, the orchestration skeleton over ports, bounded parallel scenario scheduling and typed progress events. Performs no process execution and no filesystem access beyond workspace helpers. |
| `internal/evaluator` | Evidence-based judgment as pure logic: evidence matching with baseline subtraction, verdict determination, metrics. |
| `internal/execution` | Language-neutral command requests, outcomes and failure categories. |
| `internal/execution/lease` | Directory leases that retain private launch storage through child exit. |
| `internal/execution/native` | Trusted host execution and process supervision. |
| `internal/gates` | Gate model with declared success and blocking criteria, the adapter contract, result and findings models, normalization. |
| `internal/i18n` | Translator over embedded `en`/`ru` bundles with stable dotted keys; English default and fallback. |
| `internal/language` | The language module contract, the containment-checked workspace, and the static registry. |
| `internal/language/contract` | The exported contract test kit every language module runs from its own tests. |
| `internal/language/golang` | Go manifest discovery, toolchain facts, dependency preparation, applicability and mutation checks. |
| `internal/language/testlang` | The synthetic language module used by architecture tests. |
| `internal/usage` | Run-scoped resident memory and allocated disk observations, independent of storage admission. |
| `internal/storage` | Per-assessment reservations, allocated blocks, volume checks and private runner handoff. |
| `internal/workspace` | Admission, private generations, verified transfer, restoration and release. |
| `internal/mutation` | Deterministic template rendering, synthetic secrets and immutable add-only plans with checked replay. |
| `internal/report` | The versioned assessment report model built from engine results, with terminal, JSON and standalone HTML renderings. Gate arguments never enter the report. |

## Boundary Rules

The rules are enforced by tests in `internal/architecture`, not by
convention:

1. **Only `internal/app` imports concrete language modules.** No other
   package may import `internal/language/golang` or
   `internal/language/testlang`. The core never branches on language
   identifiers; language-specific facts travel as generic metadata keys.
2. **Only `internal/execution/native` imports `os/exec` directly.**
   Composition may reach it transitively: `internal/app` freely, and the
   `cmd/gateproof` and `cmd/gpweb` entrypoints as consumers — the binary never imports
   `os/exec` or a concrete language module directly, and every core
   package is refused even transitive access.
3. **All workspace file access is containment-checked.** Reads and
   writes go through `language.Workspace` and its `fs.FS` view; paths
   escaping the workspace root fail with `language.ErrEscapesWorkspace`,
   including symlink escapes.
4. **Scenario data is data-only.** Adding a scenario to the catalog
   requires no core package change; implementations are templates plus
   narrow hooks. Scenario file paths and evidence predicates are
   declared relative to the selected target's root and anchored at
   assessment time.
5. **Contract values are never localized.** Identifiers, statuses,
   verdicts and YAML/JSON values stay stable across locales; only
   human-facing messages come from `internal/i18n`.
6. **The composition authorizes host commands.** Every gate command is
   approved by exact program, absolute path and argument vector after
   binding the selected target and before the first toolchain probe.
   The composition also supplies the Go toolchain
   directory on gate PATHs from its own host knowledge, never from the
   ambient environment or the project.

## How to Add a Language Module

1. Create `internal/language/<lang>` implementing `language.Module`:
   identity, project detection, toolchain preparation, dependency
   preparation, applicability evaluation and mutation validation.
   Operations are named in language-neutral terms — `ValidateMutation`
   runs the language's toolchain check, which is not necessarily a
   compiler. `PrepareDependencies` resolves the target's dependencies
   into caller-resolved host caches so gate commands can run against
   them without network access; a language without resolved
   dependencies completes it without work. The contract kit calls it
   and requires success without changing any workspace file.
2. Run the contract test kit from your module's tests:

   ```go
   func TestModuleSatisfiesContract(t *testing.T) {
       contract.Run(t, Module{Tools: fixtureTools}, fixture)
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
3. Users reference the adapter by name in their gate definitions.
   The native runner provides the declared input and records either
   normalized findings or a safe adapter error.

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
- The default suite is unit-speed: every package runs in seconds locally
  (`go test -race ./...`; the slowest package is the process-supervision
  suite at a few seconds). Real-toolchain tests — full scans, golangci-lint
  runs, cold-cache compiles — live behind the `integration` build tag and
  run locally (`go test -race -tags integration ./...`); CI does not run
  them. CI guards the default suite with a 30s package timeout: shared
  runners vary in speed, and a tighter kill switch flakes on runner
  slowness rather than real hangs.
- On pull requests and pushes to `main`, [Go CI](../../.github/workflows/ci.yml)
  runs `go test -race -timeout 30s ./...` and `golangci-lint run` (default
  linters plus gosec, pinned via `go install tool`). Its paths include
  package data, this overview and the configuration example read by tests.
  Update the filter when tests start reading other repository files.
- [Web CI](../../.github/workflows/web-ci.yml) covers `web/` and `api/`.
  Each workflow also runs on edits to its own file. Mixed changes run both.
- [Gitleaks](../../.github/workflows/gitleaks.yml) runs independently on
  every pull request and push to `main`, including planning and archive
  changes. It installs the pinned scanner with `go generate ./internal/bootstrap`
  and runs `gitleaks detect --redact` with full Git history.

## Configuration v1

The [example](configuration.yaml) shows the accepted keys. The caller's
explicit file wins in full. Without one, the captured root must contain
`.gateproof.yaml`. Requesting the embedded template is a separate read-only
operation. It contains no commands. `internal/config` reads one mapping up
to 1 MiB, rejects unknown or duplicate keys, aliases and merges, and
exposes schema locations and EN/RU error keys without echoing values.

Only integer `version: 1` is mandatory at the root. Empty lists mean no
declarations. Targets require unique IDs, registered languages and unique
language/path pairs. Paths use forward slashes and `.` for the root.
Repository gates run first, followed by the chosen target's gates. Within
that set names must be unique. Each gate requires the example fields
except `args` (defaults to an empty list) and `scope` (defaults to the
owner directory). Arguments are literal strings. Findings accept `stdout`,
`stderr`, `both` or `{file: relative/path}` from the working directory.
Timeouts are positive duration strings. Both criteria use nonempty integer
exit code lists from 0 through 255. The example adapter is illustrative.

Selection starts from `standard` (default, omits optional entries) or
`extended` (all entries). Include the union of specified categories and
IDs if present, then subtract all exclusions. `custom` requires inclusions
and starts from all entries. Unknown references fail, including exclusions.
Results follow catalog ID order. Report format defaults to `terminal` and
also accepts `json`. Explicit locale wins over configured locale and the
English default. Assessment timeout defaults to 15m and combined output
to 1048576 bytes per gate. For a captured repository configuration, these
defaults also cap each setting unless the trusted caller supplies a ceiling
for it. A caller can raise one ceiling without raising the other. An explicit
configuration file uses its requested limits subject to caller ceilings.

## Built-in Go scenarios

Catalog `0.1.0-dev.6` expands Standard from five to 20 static cases.
Each selected, applicable scenario incurs a fresh mutation, compilation
and gate run, so allow more time when comparing scans. To repeat the
previous selection, use `custom` with CRYPTO-001, INJ-002, QLT-001,
REL-001 and TLS-001. The first, second and fifth now require specific
gosec messages and carry version `1.1.0`. All others use `1.0.0`.

Extended adds LEAK-002 and CONC-001 through CONC-003. LEAK-002 requires
a direct or indirect requirement on `go.opentelemetry.io/otel/trace`
in the selected module. An absent requirement yields `NOT_APPLICABLE`
with `missing_otel_trace`. An unresolvable requirement can fail validation
with `ERROR`. The fixture takes a supplied span and creates no exporter.
Scanner availability does not affect applicability.

The reference suite compares each injection with a corrected control.
Detection needs new matching evidence in the designated file.

| Scenarios | Verified source of evidence |
| --- | --- |
| CRYPTO-001/002/003, TLS-001/002, SECRET-002, INJ-001/002/003 | golangci-lint with gosec. The two G402 cases distinguish skipped verification from a low minimum version. |
| REL-001/003, QLT-001/002/003 | golangci-lint with errcheck, bodyclose, govet, revive unused-parameter and staticcheck SA9003 respectively |
| SECRET-001/003 | Gitleaks github-pat and private-key rules on deterministic synthetic material. The key body cannot decode. |
| TLS-003, LEAK-001/002/003, REL-002 | Synthetic custom diagnostics with the exact scenario ID as the rule. A configured checker must provide this signal. |
| CONC-001 | `go test -race -json` on a supported host with an available C compiler |
| CONC-002/003 | `go test -json` with specific diagnostics for a worker accepting input after shutdown and a second writer entering a guarded region |

Only a configured test gate runs the auxiliary tests during assessment.
The worker test always releases and joins the worker. The map probe
holds one guard and waits for a single writer, avoiding concurrent map
writes. The race integration control supplies an absolute compiler path
to a supervised synthetic fixture. Assessment PATH stays restricted.

The `go-test` adapter retains ordinary test names on diagnostics and
frames. It also emits `go-test:data-race` at each direct access in a
complete detector report from one failed attempt on one output channel.
Caller and creation frames, passing attempts and isolated warnings
provide no race evidence.

## Project capture

`internal/source/selection` shares component matching between snapshot capture
and checks for possible project boundaries during target binding.

`internal/source` opens a session over a rooted local directory or a
pinned Git revision. The session can read the root `.gateproof.yaml`
before capture. Preparation resolves exactly one document and passes its
`source.include` and `source.exclude` paths to acquisition. A shared
component matcher applies exclusions last and requires each explicit
include to contribute an eligible regular file. The active root default
is implicitly required and checked against the preliminary read. With
explicit settings, a repository copy of that file is ordinary source data.

Local capture prunes excluded and unrelated subtrees before child opens.
It streams retained regular files to private disk storage outside the
checkout and includes selected modified and untracked bytes. The local
revision binds the selected paths and contents. The sealed capture exposes
checked read-only streams and survives edits or removal of the checkout
once capture finishes.

Symbolic links, multiply linked regular files and special files are skipped.
Local and Git capture exclude VCS metadata, hidden credential stores,
`.env` and its variants, private key files and credential files such as
`credentials.json` or `secrets.yaml`. Selected packages and source files
such as `internal/env/env.go` and `credentials/credentials.go` remain eligible.

File contents are never analyzed: committed content is project material,
and a repository containing committed secrets is assessed as committed.
A configured secret-scanning gate (gitleaks, gosec rulesets) is the
mechanism that surfaces them in the captured files. Synthetic test
data therefore never blocks an assessment. Case
collisions and unsafe names fail capture. Default budgets are 60 seconds,
10,000 entries, 64 MiB transfer and 128 MiB expanded content. Local identity
is SHA-256 over sorted slash paths and their bytes, each prefixed by an
eight-byte big-endian length. Timestamps and absolute paths are excluded.

By default, `scan` considers every regular file except those pruned by
mandatory filters and rejects acquisition beyond the trusted budgets.
YAML can narrow selection within these limits. Preparation discovers all
candidates from the capture, checks declared targets against those
candidates and binds effective gate directories before native commands.

## Scan command

`gateproof scan [source]` uses the current directory, a local path or a
public HTTPS Git URL. Git requires explicit `--trust-remote` and accepts
`--ref`. Both inputs share one bounded capture, an optional `--config`
validated before acquisition, optional `--target`, caller `--timeout`
ceiling and explicit `--locale` and `--format` overrides. `--parallel N`
bounds how many scenarios execute at once: an integer from 1 through 32,
defaulting to sequential execution. The limit is a trusted caller
decision; invalid values are usage errors rejected before capture. The
captured root supplies the default configuration. The application resolves only
the bound gates, ahead of the first native probe. The localized warning
and progress use stderr. Assessment results go to stdout.

Use `--profile standard|extended|custom` and repeated `--include-category`,
`--include-id`, `--exclude-category` and `--exclude-id` to replace the entire
selection. A replacement defaults to standard. The file and the replacement
both undergo validation. Check the file alone with `gateproof validate`
and inspect the embedded template with `gateproof init`.

Exit codes are 0 on completion, 1 for an unconfirmed requested minimum,
2 for usage or configuration errors, 3 on failed baseline, 4 for execution
errors, timeouts or insufficient credible results, and 130 on cancellation.
A completed scan with zero evaluations exits 4 if any selected scenario
applies or has unresolved applicability. If all are inapplicable it exits 0
unless a threshold was requested. `--min-prevention-rate` compares the
decimal percentage to the unrounded count ratio. Incomplete gate coverage
prevents confirmation even if another gate proved detection or blocking.

## Shared assessment report

New JSON uses schema 2. Durations use nanoseconds and rates are ratios.
Check `available` before using a rate. The engine records applicability
before baseline. The full inventory contributes to coverage, including
applicable scenarios that never started. Unknown applicability makes
coverage unavailable for the affected category and overall. Only started
rows contribute verdict counts. Partial positive verdicts remain evaluated
and also carry the incomplete flag.

Scenario gate verdicts and `gate_name` on matched evidence preserve the
matrix without duplicating it. A gate's blocking criterion alone cannot
prove a defect. The evaluator supplies category summaries and the high and
critical escape rate. Command blocking does not establish a merge policy.
Coverage does not establish security.

`gateproof report FILE` displays saved results offline, with optional
`--locale` and `--format json`. Schema 1 keeps its historical counts and
does not gain inferred gate verdicts. The viewer strips private legacy
details. Both JSON output and saved input are limited to 64 MiB. Treat
saved documents as user-supplied data. Reading one never starts commands
or establishes a new CI verdict.

[Schema 2 examples](../../internal/report/testdata/saved/) cover successful,
failed and interrupted assessments. Clients pinned to schema 1 must
update their decoders before accepting schema 2. Web accepts schema 1 fixtures and schema 2 live results.

For `scan --format html`, the CLI embeds the same bounded JSON after
threshold evaluation in a local, interactive document. The public schema 2
field `selection.format` records `html`. The saved reader accepts this
value in schema 2 only. HTML remains an explicit scan option. The CLI
never opens a browser or writes to a destination path. The versioned
[viewer](../../web/README.md#standalone-cli-viewer) shares the Web Report
components and has no API or session dependency.

## Remote Git

The source provider uses smart HTTPS on port 443 and a SHA-1 Git object
database. Supply the clone URL directly, for example
`https://code.example/repo.git`. A missing ref selects HEAD. Branches
and tags accept short or qualified names, such as `refs/heads/main`.
Ambiguous short names fail. Full commit IDs require server support for
fetching the selected object. Annotated tags resolve to the commit.
The recorded revision is the verified commit ID, even if a ref moves.

The trusted caller can restrict exact hostnames. Each connection checks
all addresses before dialing a validated public IP with hostname TLS
verification. URL credentials, redirects, local transports, ambient proxies
and credential helpers are excluded. The provider requests a shallow pack
where supported. It checks cumulative transfer bytes across advertisements
and the upload response while streaming, verifies the pack checksum and
object IDs, and resolves Git delta chains on disk. Expansion counts
inflated entries, reconstructed bodies and selected file occurrences.
It applies source selection at tree extraction and streams retained files
into the sealed capture. Full pack transfer and reconstruction, including
excluded delta bases, still count toward the trusted limits. Git scratch
is removed before the snapshot is handed off. No checkout, hook, external filter
or submodule fetch occurs. The CLI uses public repositories. The trusted
Web service can supply read-only credentials for repositories it approves.

## Go projects

The Go module discovers root and nested `go.mod` files in stable path order,
skipping vendored modules, VCS directories and links. The root candidate
has ID `go:.` and an empty internal path. A nested candidate uses its
repository-relative path, for example `go:services/api`. Metadata keys
`module`, `go`, `toolchain` and `dependency:<module>` describe the manifest.
Only the injected toolchain provider can supply verified `version` and
diagnostics. Contract tests use controlled responses. Without a provider,
required checks return an availability error. No command or dependency
resolution runs during discovery.

## Assessment preparation

A non-nil `engine.Assessment.Project` selects configuration-driven
preparation. `internal/app` supplies the registries through the same engine
ports as detection. Explicit configuration is validated before capture.
Caller ceilings and explicit timeouts apply during acquisition. Without
explicit configuration, a checked early read supplies the default settings.
Its timeout counts from acquisition start. Capture retains the same
configuration bytes or fails. The engine retains the revision, effective
settings and detected target facts.
The report projects only public settings. Raw arguments, patterns, command
streams and free-form tool diagnostics stay out of the public model.

A declaration matches by language and relative path and assigns the target
its configured ID. Without declarations every detected candidate is
eligible. An implicit choice requires exactly one candidate. Gate scopes
are resolved from their owner and checked component by component before
baseline. Missing adapters, empty gate or scenario sets and unavailable
toolchains stop preparation.

Preparation runs in a fixed order: toolchain, dependencies,
applicability, baseline. Dependency preparation runs exactly once per
assessment on the unmodified baseline workspace, before any gate and
before scenario scheduling. A preparation failure ends the assessment
in FAILED before any gate runs; it is never a baseline failure, a
verdict or evidence. Cancellation or a deadline during preparation
maps to CANCELLED or TIMEOUT.

## Native composition and lifecycle

`App.RunNative` takes the source, assessment request, trusted
`NativeOptions` and progress publisher. The caller supplies an independent
temporary parent, an approved Go binary, the gate command policy, a
warning sink and an adapter registry. A local provider exposes
`LocalRoot()` for the overlap check. Each run creates a private parent
beneath the supplied directory, a workspace manager and a fresh executor.
The Go provider and gate runner share the executor. Preparation and
normalization share the same adapter registry. The original application
and the injected `EnginePorts` path remain reusable.

The engine applies the resolved locale and limits before toolchain
preparation. Go telemetry is disabled in each temporary home so a helper
cannot recreate the directory after a short probe. The host configuration
is left untouched. Constructing the application and requesting its version
do not launch tools.

Gate-local failures leave subsequent gates eligible. An unsuccessful
baseline prevents mutations. Selected scenarios execute under bounded
parallelism: a dispatcher offers scenarios to at most the configured
number of workers in selection order, each worker runs its scenario gates
sequentially in independent workspaces, and runs are recorded in
selection order regardless of completion order. The concurrency limit
comes from the trusted caller and defaults to sequential execution.
Progress emission stays serialized, so subscribers see one event at a
time while scenario start and completion events interleave under
parallelism. On cancellation or assessment expiry the engine stops
scheduling new scenarios and interrupts active commands, so every
interrupted in-flight scenario records its own CANCELLED or TIMEOUT
verdict while earlier results are retained. A scenario cleanup failure
halts scheduling while in-flight scenarios finish and keep their
results. The engine attempts all releases, retries owned allocations and
publishes one terminal state. Cleanup failure yields FAILED unless
CANCELLED or TIMEOUT takes precedence. The secondary cleanup error
remains observable through `errors.Is`.

Run `go test -race -tags integration ./...` on Linux or macOS with the Go
toolchain on PATH. The native fixtures use a test catalog, recording
adapter, local Go module and controlled processes. They exercise independent
gate writes, partial detection after a timeout, baseline failure, active
cancellation, expiry, authorization failure and cleanup.

## Workspace Copy Lifecycle

The engine borrows the sealed capture and passes it to
`internal/workspace.Manager`. Each allocation is a distinct private directory
beneath an assessment parent outside the local source tree. The manager
chooses and checks the destination, creates files exclusively and copies
the bytes with a 64 KiB buffer. Verification compares capture and workspace
streams through EOF and checks the complete file set, including disjoint
scenario additions. Relative paths, root identity, links and non-regular
entries are checked before use.

The manager owns only handles it issued. `Release` removes one allocation and
is idempotent. `Close` retries cleanup for every allocation still owned after
an earlier release failure. Callers must invoke `Close` during assessment
finalization. The engine verifies the preparation tree against the capture and
releases it before baseline gates. Each baseline gate gets the original
capture. Before an internal command, the manager checks the current generation
against the snapshot and frozen additions, suspends module access and hands
that generation to the command. After supervision and scratch cleanup it
removes the tree, streams a fresh generation, replays the additions and
verifies the result before publishing it. The slot stays reserved throughout.
The Go module maps absolute diagnostics using the issued root spelling and
checks the corresponding regular files in the restored generation.

The CLI and Web host establish a storage budget before opening the source.
The ceiling is the smallest of 4 GiB, initial available space and the host
limit. A 64 MiB margin stays free. Admission checks current free space
against unwritten commitments and the ceiling against all charges, including
Git scratch and staged files. Each slot reserves its tree and 64 MiB for
writes. Removal failures stop admission. The Web parent retains the captured
snapshot through queueing and freezes its ledger before runner startup.
The child accounts for the borrowed data once, reserves 256 MiB for job
caches and samples growth during commands. The parent reconciles residuals
after child exit and owns final removal. Persistent CLI caches remain outside
the ledger. Sampling cannot enforce hard quotas between observations.

After baseline success, each applicable scenario freezes ordered additions
bound to the capture, target and versioned scenario. The worker applies
them in a fresh workspace, checks the file set and bytes, invokes language
validation once and checks the tree again. It releases that workspace
before acquiring a fresh capture for each gate. Replay uses exclusive
creation and verifies exact contents before launch. A mismatch gives that
gate ERROR without evidence. Subsequent gates remain independent.

Cleanup deliberately ignores parent cancellation and gets an independent
five-second deadline. Command scratch and the internal tool copy share
one window. Each operation releases its own workspace before the next allocation.
A blocked filesystem call can finish in the background. The caller
receives a cleanup timeout and stops scheduling work. Another release of
the same copy waits on the existing removal, so a retry cannot race it.
This bounds the wait without promising that the OS has removed the last
file by the deadline.

## Native gate inputs

`gates.Runner` submits the exact prepared scope, executable, arguments and
limits to the executor. A normal nonzero exit is interpreted through
declared success and blocking criteria. A version is recorded only when
verified by the caller. An empty version means unknown. No extra probe runs.

The trusted composition supplies a gate environment once per
assessment. Every gate command receives exactly those values in
addition to its private per-invocation `HOME`, `TMPDIR` and
`XDG_CACHE_HOME`; for Go they are the caller-resolved `GOMODCACHE`
and `GOCACHE` plus `GOPROXY=off`, `GOTOOLCHAIN=auto`, `GOENV=off` and
`GOWORK=off`. Nothing else is inherited. Gates therefore run offline
against dependency resolution. If either cache location is not
configured, no gate environment is supplied and gates behave as
before. Internal operations never receive it.

The adapter receives only the declared stream in its original channel,
or both channels for `both`. A `{file: report.json}` source under
`services/api` must be absent before launch. The runner reads the newly
created regular file under that directory only after process cleanup,
rejecting symlinks, hard links and special files. It supplies report bytes
in the first parser input and leaves the second empty. The result retains
the original stdout and stderr separately.

Six bytes of console output leave four bytes for a report under a ten-byte
limit. A five-byte report causes overflow and skips parsing. Execution and
adapter errors leave the result incomplete, with a safe cause and no usable
findings. The recording adapter and controlled process tests in
`internal/gates` exercise these cases.

## Trusted native execution

The host caller authorizes the exact executable and argument vector for
each operation. Gate commands and internal probes use distinct approvals.
The executor requires a warning sink and emits the EN/RU warning once,
before launching the first command. Both the workload and host must be
trusted. Commands run under the host account without container isolation
and can access resources available to that account. Use a host without
sensitive access. Project input cannot grant execution permission.

Each invocation uses a fresh private home, cache directory and
temporary directory, a fixed locale and a search path limited to the
approved tool directory. The executor supplies no inherited input,
credentials or extra handles.
Gate commands additionally receive the gate environment that only the
trusted host composition supplies, set once per assessment; nothing
else is inherited from the parent environment. Internal operations
keep their per-request environment and remain the only operations that
can fetch. The executor runs commands directly and drains both pipes
concurrently under one byte budget. Only bounded internal results
retain tool streams. Operational errors exclude arguments, environment
values and raw tool output.

A gate request still carries no environment: one that supplies `Env`
is denied before a process starts. The gate environment rejects
reserved keys (`PATH`, `HOME`, `TMPDIR`, `XDG_CACHE_HOME`, `LANG`,
`LC_ALL`), empty names and names containing `=` or NUL with
`ErrDenied` before a process starts. The strict configuration parser
leaves the project no way to declare environment values for a gate.

On Linux and macOS a new process group owns each command. The supervisor
stops remaining members even on a normal leader exit, waits for the
direct child, verifies group shutdown and closes pipes. A five-second
cleanup window bounds the wait. Cleanup failures stop the assessment.
Deliberately detached processes and disk or network policies are outside
this trusted execution model. Unsupported hosts fail before launch.

## Go toolchain checks

The Go module requests a `go version` probe through the same executor
as gates. The verified version must meet the manifest minimum. Internal
requests use `GOTOOLCHAIN=auto`, `GOWORK=off` and `GOENV=off`. Go can
resolve toolchains and dependencies through the configured proxy with
checksum verification. The OpenTelemetry reference tests use a contained
local replacement and leave the assessed manifests unchanged.

Dependency preparation runs `go mod download` with no arguments as an
internal operation in the selected target's scope, with the internal
environment: `GOTOOLCHAIN=auto`, the pinned proxy
`https://proxy.golang.org`, `GOSUMDB=sum.golang.org`, `GOENV=off`,
`GOWORK=off`, `GOMODCACHE` and `GOCACHE`. The step downloads only:
nothing is built and no project test runs. Escaping local replacements are
rejected before the go command runs. A module whose gates use vendor mode
(a vendor directory and a `go` directive of 1.14 or later) needs no
download. Failures are explicit errors without raw tool output,
prefixed `golang: dependency preparation failed`. Later assessments
reuse the resolved dependencies.

The application checks the bytes of every added file. Mismatch errors
identify the path and omit file contents. The Go module rejects packages
hidden below another module boundary, excluded by a go.mod `ignore`
directive or mixed with existing Go sources.
A pre-existing file at the requested path still fails add-only mutation.

Validation uses `go test -mod=readonly -c -vet=off -o /dev/null ./...`
from the selected module. A captured vendor tree selects `-mod=vendor`.
Test sources compile without running test bodies or vet.

The Go module sets `ValidationResult.Invalid` for unusable placement
or classified compiler errors, including errors confined to added files.
Defect presence and each issue's file membership remain independent.
Invalid mutations skip gates. Unknown failures and interrupted commands
remain check errors. Validation supplies no detection evidence.

## Web service

Build `go build -o /tmp/gpweb ./cmd/gpweb` on macOS or Linux.
The trusted operator supplies private JSON on stdin. The listener binds
127.0.0.1 only. Restrict the entire host to authorized users. Never
forward this service to a public network. Local processes and users on
the same browser host are within the trust boundary. Use a dedicated
browser profile and no access to production resources.

The HTTP session cookie is host-only, HttpOnly and SameSite=Strict.
Only direct HTTP on the configured numeric 127.0.0.1 address and port
may omit Secure. Cookies span ports on the same host.

The server enforces approved HTTPS repositories and exact executable and
argument vectors. An exact repository match wins. A literal GitHub owner
and repository page URL with an optional trailing slash can also select
its approved `.git` URL. Acquisition always uses the operator entry.
The submitted URL remains part of the review binding.
Basic access, if provisioned, must already be read-only
and scoped at the Git service. Only the server performs Git reads. The
runner receives lease information, revision and manifest digest over a
private pipe. It opens the fixed snapshot child of the leased directory,
checks identity and verifies the manifest and file streams. The pipe
carries control data only. The gate allowlist does not isolate native
code. Use only reviewed repositories, revisions, tools and dependencies.

Inspection uses a bounded configuration-neutral capture to discover
provisional targets and check whether the root default is available.
Validation and scenario review use the inspected SHA, the chosen YAML
and scoped capture. Each temporary capture is closed after use. Review
IDs bind the owner, submitted setup, effective inputs and a private digest
of the configuration origin, exact bytes, scope and selected contents.
Launch acquires at the pinned revision and verifies that binding before
transferring the matching capture to a single admitted job. The runner
checks the binding against the borrowed snapshot and effective configuration
before native work. The backend attempts cleanup on rejection,
cancellation and runner failure. It records any cleanup failure before
returning the admission decision or publishing terminal status.
Admission and replay share one lock. Time in acquisition and the queue
consumes the run budget.
Up to four captures may run concurrently. Defaults are one runner, two
pending jobs, 64 sessions, 32 unused reviews and 16 jobs per session.
The policy also sets `scenario_workers`, the per-assessment scenario
concurrency: an integer from 1 through 8, defaulting to 1. Capabilities
and review responses expose the effective value as `scenario_concurrency`.
An inspection starts a setup window of `session_seconds` (default 1800).
A reservation keeps its original binding through launch acquisition.
Identical submissions share one admission decision. Revocation cancels
the owner context and all outstanding work. Setup expiration alone
cannot cancel the job. The execution timeout includes acquisition and
queue time. Terminal status and any report share a per-job deadline of
`report_retention_seconds` after termination (default 86400). Both policy
settings are integers from 1 through 86400. Reads and admission prune
expired entries under the server lock. A one-second sweep handles idle
owners. Full stores refuse new work until capacity is released.

The browser embeds the versioned offline viewer in the trusted SPA bundle.
Each export reauthorizes the full JSON document and checks its identity,
contents and deadline. HTML uses the viewer's inert data slot and CSP.
The server never hosts generated HTML. Saved files outlive online access.
Job status reports the ordered set of in-flight scenario IDs as
`active_scenarios`.

A fresh runner invokes the shared engine. A trusted supervisor owns each
native command group until shutdown. Parent loss closes a control pipe.
Worker, supervisor and gate groups are distinct. A directory lock survives
in the supervisor but is closed on tool execution. Each run has private
caches and scratch under the OS temporary directory. Cleanup uses bounded
waits and may finish in the background. Restart checks ownership and
removes leftover assessment and job directories before listening. Sessions,
reviews, the last 128 events and up to 100 masked logs per job, and reports
are memory-only. Restart loses access. No session history is recovered.
