# Design

## Context

The shared engine (`internal/engine`) executes scenarios in a sequential
loop inside `Run` (`engine.go:292-317`), appending runs to
`Result.Scenarios` in selection order. Isolation is already structural, not
sequential: every scenario gets a fresh workspace from
`snapshot.CopyFiles()`, every gate runs in its own workspace snapshot, all
temporary directories are unique `os.MkdirTemp` allocations, and
`workspace.Manager` guards its state with a mutex. The report builder maps
inventory entries to runs by index and documents a "sequential scheduling
guarantees recorded runs are a prefix" assumption (`report.go:216-219`). The
engine emits progress events synchronously and subscribers are documented as
non-blocking (`progress.go:58-59`). Web status carries a singular
`current_scenario` (`internal/backend/run.go:36`). Product requirements §8
words the lifecycle as `baseline → последовательные сценарии → отчет`.
See `proposal.md` for motivation.

## Goals / Non-Goals

**Goals:**

- Bounded parallel scenario execution in the shared engine, covering CLI and
  Web through their existing convergence on `engine.Run`.
- A host-controlled concurrency limit with a default of 1 that keeps today's
  observable behavior, report content and test outcomes unchanged.
- Preserved determinism: selection-order results, per-scenario verdicts and
  metrics independent of scheduling.
- Interruption and cleanup semantics that stay truthful with several
  scenarios in flight.

**Non-Goals:**

- Parallel gate runs within one scenario (gates stay sequential and
  independent).
- A shared persistent Go build cache for gate commands (gates keep their
  private per-invocation cache environment).
- Any concurrency setting inside repository YAML or environment variables.
- Changes to the verdict, metric or report data models.

## Decisions

### D1: The limit comes only from the trusted caller

`scan --parallel N` (CLI) and a new operator-policy field for `gpweb`
(default 1 in both) feed one engine-level setting. Repository YAML cannot
raise it: it is a host resource grant, and the established ceilings model
lets only the trusted caller grant more than a default. The web field
follows the bounded `Workers`/`Pending` policy precedent (validated 1–8);
the CLI flag is validated 1–32. Alternative — a `limits.parallelism` YAML
field clamped by a host ceiling — rejected as broader scope (configuration
schema, editor, validation) for no trusted need; can be added later without
breaking anything.

### D2: Dispatcher with a fixed worker set, results in selection slots

`Run` replaces the sequential loop with a dispatcher that offers scenarios
in selection order to at most N workers. Each worker performs today's
`runScenario` unchanged (own workspace, mutation, sequential gates,
deferred release). Runs are stored into pre-sized slots indexed by selection
position and compacted to `Result.Scenarios` in selection order at the end;
started-but-interrupted scenarios are runs with their own CANCELLED or
TIMEOUT verdict, unstarted scenarios produce no run. This preserves the
report contract ("rows follow recorded scenario order") without completion
order mattering. Alternatives: launching one goroutine per scenario gated
by a semaphore makes "stop scheduling after cancellation" ambiguous
(parked goroutines would start after cancel); `errgroup.SetLimit` would add
a direct dependency for a pattern the backend already implements with
`sync.WaitGroup.Go`.

### D3: The report maps runs by scenario ID

The inventory-to-run mapping in `internal/report` switches from index
correspondence (valid only while runs are a prefix) to lookup by scenario
ID. This is the sharpest correctness edge of the change: with parallel
scheduling and interruption, runs are no longer a prefix of the selection,
and an index mapping would silently attach wrong verdicts to rows. The
report data model and JSON shape do not change.

### D4: The engine serializes progress emission

`Run` wraps `ports.Progress` in a mutex-guarded emitter used by all engine
emission points (state changes, scenario starts/completions, gate
completions). Subscribers keep their single-stream, non-blocking contract:
they may now be invoked from a worker goroutine, but never concurrently.
Total event order is the lock-acquisition order; interleaving across
scenarios is expected and each event already carries its scenario ID.
Alternative — requiring thread-safe subscribers — rejected as a wider,
riskier change to CLI and web subscribers for no benefit.

### D5: Interruption stops scheduling; cleanup failure halts new work only

Cancellation or assessment deadline: the dispatcher stops offering work,
in-flight scenarios finish with their existing per-scenario interruption
verdicts (CANCELLED/TIMEOUT), and no run or completion event is fabricated
for unstarted scenarios. A scenario-level cleanup failure
(`execution.ErrCleanup`) signals the dispatcher to stop scheduling while
in-flight scenarios complete naturally and release their own workspaces;
their results are retained and the joined error fails the assessment after
all workers return. This matches the existing spec wording ("halt new
work, retain partial results") without inventing a new failure mode.
Alternative — interrupting in-flight scenarios on a sibling's cleanup
failure — rejected: their own cleanup is independent and their results are
valid. The single assessment deadline context is unchanged.

### D6: Web status reports the active scenario set

`current_scenario` (singular) is replaced by `active_scenarios`, an ordered
list of currently in-flight scenario IDs (selection order). The runner
child already converts engine events into backend updates; it derives the
set from scenario started/completed events, and the mutex-guarded run state
tracks it. The typed client, contract schemas, mock fixtures and execution
UI update in the same change; the backend and SPA ship together, so one
honest field beats keeping a singular and an additive list in parallel.
Counts (`done`/`total`) and the monotonic SSE sequence stay as they are.

### D7: Engine treats the unset limit as sequential

The engine normalizes a non-positive concurrency setting to 1 instead of
failing: `Ports` is constructed in many places (including existing tests)
whose zero value must keep today's behavior. Surfaces that accept user
input (CLI flag, web policy) validate their own bounds and reject invalid
values before the engine sees them.

### D8: Language-agnostic scheduling

The scheduler operates on catalog scenarios and engine ports only; language
modules, mutators, adapters and gates are untouched. The internal Go
operations that share `GOMODCACHE`/`GOCACHE` across scenarios rely on Go's
own cache file locking, which is safe under concurrency; gate commands
already receive private per-invocation `HOME`/`TMPDIR`/`XDG_CACHE_HOME` and
share nothing.

## Risks / Trade-offs

- [Resource amplification: up to N × (validation + gates) processes and
  N × (1 + gates) workspace trees] → validated bounds (CLI 1–32, web 1–8),
  default 1, and a documented note that N multiplies host CPU, memory and
  disk pressure.
- [Interleaved progress lines and events may surprise users] → every event
  and line already identifies its scenario; SSE sequences remain monotonic
  and snapshots remain authoritative.
- [A blocking subscriber would now stall all workers through the emit
  mutex] → the existing "subscribers must not block" contract is kept and
  restated in the progress-events requirement.
- [Wrong run-to-row mapping after the change] → scenario-ID keyed mapping
  with tests covering unstarted holes and out-of-order completion.
- [Race conditions in new concurrent paths] → serialized emission,
  mutex-guarded manager and run state, and new tests run under the race
  detector in CI.
- [Slow-tail convoy: the last scenarios run alone near the end] → inherent
  to bounded pools; accepted, the limit stays user-tunable.
- [Concurrent workspace cleanup bursts at assessment end] → each removal
  already runs as its own bounded cleanup job; the per-removal window is
  unchanged and cleanup correctness tests stay in place.
- [Cold per-invocation gate caches keep each scenario expensive] → expected;
  parallelism multiplies throughput rather than shrinking per-scenario cost.
  Sharing the Go build cache is a separate permitted optimization.

## Migration Plan

One implementation PR after this planning PR is approved. No data
migration: the report model, API versioning scheme and configuration format
are unchanged; `active_scenarios` replaces `current_scenario` in the same
contract revision step used for other contract updates, with the typed
client, mock fixtures and UI updated atomically in the same change.
Existing sequential behavior is the default, so rollout is opt-in per
invocation and rollback is reverting the merge.
