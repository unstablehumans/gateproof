# Design

## Context

See [proposal.md](proposal.md) for scope. The engine already creates a baseline and a copy per scenario, then walks each input again for every gate. It currently ignores release failures and checks for cancellation after the entire gate loop. The Go module accepts a `Tools` provider. The application supplies no production provider or adapters. The architecture test currently rejects transitive dependencies on `os/exec` throughout most of the module.

## Goals / Non-Goals

Provide one supervised command path for the native gate runner and language tools. Preserve the existing injectable ports, synthetic language tests and configuration-driven preparation. Keep OS handling, Go command construction and evidence evaluation in separate packages. The native boundary is suitable only for reviewed workloads on a trusted host. It cannot constrain arbitrary code running with the same OS identity.

## Decisions

### 1. Compose native execution per assessment

Use an explicit native composition path in `internal/app`. Inject a workspace manager, a native gate runner and a Go tools provider using the same assessment-scoped executor. Use one adapter registry for preparation and normalization. Keep the existing injected path for tests and non-executing consumers. Creating an application or running `version` must never launch a process.

Keep language-neutral request and outcome types free of process imports. Only `internal/execution/native` can directly import `os/exec`. Permit that transitive dependency only there and in the composition root. Extend architecture tests to inspect direct imports and transitive dependencies, including those of concrete modules. Inject the executor through a small interface so adapters, language modules, the engine and the gate model stay independent of the OS implementation. Direct execution inside each provider would duplicate supervision and weaken this boundary.

The trusted caller supplies the approved program paths, permitted argument vectors and a warning sink. Match requested programs to absolute host tools outside the workspace and check literal arguments before launch. No ambient lookup, shell wrapper or project-defined authorization. Keep fixed internal tool operations separate from user commands. Share one startup warning across all invocations in a run. Resolve its EN/RU key using the effective locale after configuration and before the first probe. Missing authorization or a required warning sink prevents launch. This internal contract requires no new YAML setting or CLI prompt.

### 2. Materialize copies and own their lifetime

Use a private per-assessment temporary parent outside the source, supplied by trusted composition. Reject overlap with a local source before allocation. Allocate separate unpredictable directories with owner-only permissions. Record ownership by issued workspace handle and directory identity. Validate portable names using existing domain rules, create parents under a rooted filesystem handle and create regular files exclusively. Reject collisions on the host filesystem. Snapshot contents carry bytes only. Hard links or reusing a checkout would expose earlier writes to later runs.

Use one checked copy operation for baseline and mutated inputs. Check cancellation while walking and copying, reject links and non-regular entries before opening and avoid following substituted paths. Keep the original preparation and mutation copies free of command side effects by running probes and checks in disposable copies too. Pass the prepared repository-relative scope exactly once, treating `.` as the workspace root. Verify each component again at launch.

Remove partial allocations on error. Keep scratch storage separate from project data. Release only recorded allocations, close handles and remove trees without following links. Remember successful releases for idempotence. Retry remaining owned allocations at assessment teardown. Use an independent bounded cleanup context even when the assessment is cancelled.

### 3. Supervise processes and bound I/O

Start direct commands with literal arguments and no inherited stdin or additional descriptors. Construct the environment from a minimal host-approved tool path, fixed locale and fresh home, cache and temporary directories per invocation. Exclude host settings, credential helpers, tokens and agent sockets. Keep raw captures internal. Use stable localized errors and log only safe fields such as phase, gate index, duration and reason. Never forward raw process or adapter errors to logs.

Target Linux and macOS with a separate process group per invocation. Keep platform operations behind build constraints, with an explicit unsupported error before launch on hosts without supervision. A parent-only kill can leave processes running and output pipes open. Use owned pipes, concurrent draining and an independent wait for the direct child. On interruption, overflow or leader exit, terminate remaining group members, escalate to forced termination when necessary and close drains within a bounded cleanup window (proposed five seconds). Verify shutdown before reading generated files. Report unsuccessful shutdown and halt scheduling. Process groups cover cooperative descendants. A deliberately detached process is outside this trust model.

Use the existing absolute assessment deadline including capture time. Derive a shorter deadline for each gate when applicable. Bound each internal probe or compile by the remaining assessment time and effective output limit. Keep a single synchronized byte counter for both streams per invocation. Preserve separate byte prefixes up to the exact limit, signal overflow on the first extra byte and stop the process. Do not buffer unbounded output before checking. Count elapsed time through process completion. Retain the initiating cause even when termination itself produces a signal.

### 4. Normalize only complete gate input

Carry termination reason and optional verified tool version alongside the existing gate result. A normal nonzero exit is a completed process. Preserve its code through normalization and let the existing declared criteria and evaluator decide success, blocking and evidence. A caller can supply a verified version tied to the approved executable. Record unknown when unavailable. Guessing a version flag would execute an extra command with unknown semantics.

Separate adapter input from stored streams. Pass selected stream channels unchanged, leaving an unselected channel empty. For a file, check absence before launch and read only a newly created, singly linked regular file under the effective scope after shutdown. Reject symlink components, aliases and special files. Use rooted access and check the opened file identity. Limit the read to the remaining bytes plus an overflow probe. Supply file bytes in the parser's first input with an empty second stream and the original source declaration. This preserves the adapter contract and avoids granting adapters filesystem access.

Skip parsing on abnormal exit, timeout, cancellation, overflow or unsafe input. Map execution and parse failures to an incomplete result with a safe cause and no findings. A gate timeout uses the existing timeout marker. Preserve already captured streams. No partial finding can enter evidence matching.

### 5. Keep Go behavior in the Go module

Implement the `Tools` provider in `internal/language/golang`. Ask the injected executor to run the approved Go binary from the selected target. Use `go version` and compare the parsed installed version with the required `go` directive. Preserve the suggested `toolchain` separately. Disable automatic toolchain switching, user Go settings and workspace discovery with `GOTOOLCHAIN=local`, `GOENV=off` and `GOWORK=off`.

For mutation validation, compile packages and test sources with `go test -c -vet=off -o <discard> ./...` using the host discard device. This avoids executing test binaries or folding vet into validation. Use vendor mode for a captured vendor tree and read-only module mode otherwise. Use private caches, optionally seeded from caller-approved local dependency data, with remote module and checksum lookups disabled. Validate local replacements relative to the selected module before invocation and reject external paths. Never use ambient credentials or a shared writable host cache. Missing dependencies are explicit check failures. These settings apply to internal Go operations. They do not rewrite configured gate arguments.

Resolve compiler locations from the target to existing project-relative files before the module checks exact mutation membership. Accept a failing compilation as diagnostics only when all failures are accounted for. Ambiguous, missing, out-of-bounds or truncated diagnostics produce a check error. Leave defect presence and issue classification with the existing validation flow.

### 6. Finalize once after cleanup

Check the assessment context before each allocation and launch and after each blocking operation. Record only attempted work. A gate-local timeout or infrastructure error still allows other gates to run. Assessment interruption takes precedence over a simultaneous gate failure. Preserve completed results and the interrupted run. Skip evaluation of a partially scheduled scenario after cancellation.

Collect release errors instead of discarding them in deferred calls. Stop new work on a cleanup failure, attempt all remaining releases and decide the terminal state once. Preserve assessment cancellation or expiry and attach any secondary cleanup failures. Otherwise cleanup failure takes precedence over ordinary baseline failure or success. Permit interruption while finalizing and publish exactly one terminal event after cleanup. Keep the existing ordinary baseline failure and scenario verdict rules.

## Risks / Trade-offs

- Native tools can read accessible host files, use the network or write outside their working directory → require a trusted workload and host account without sensitive access. The warning, path checks and environment controls do not provide isolation.
- File output can grow on disk before collection → cap reads and retained data, enforce duration and remove scratch data. Disk quotas and hostile workload isolation remain post-MVP.
- Full copies and private build caches increase latency → retain predictable independence and measure before introducing shared caching.
- OS-specific termination behavior → run real child and pipe tests on Linux and macOS and fail closed elsewhere. Use controlled helper programs and synthetic fixtures only.

## Migration Plan

No persisted data or configuration migration is required. Wire the native path through explicit composition while retaining the existing ports. Removing that wiring restores the injected-only path. Production adapters, catalog entries and the user-facing assessment command arrive in later changes.
