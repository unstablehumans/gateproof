# Design

## Context

`cmd/gpweb/runner.go` passes job-local module and build directories to
`RunNative`. Go preparation and compile-only validation can populate those
directories before offline gates use them. The CLI supplies persistent host
caches instead. Preserve both compositions and the common baseline and
scenario gate environment in `internal/language/golang/native_tools.go`.

The #178 synthetic writers exercised accounting. Their collection overhead
and sample sizes cannot establish mutation costs. A report preserves only
the first observed total peak, which may precede the scenarios.

## Goals / Non-Goals

Identify what grows, whether it drives the peak and what reducing it costs.
Keep experiments test-only. Exclude production tracing, changing gate
arguments, skipping validation, reducing worker counts and adjusting limits.

## Decisions

### Reproduce the workload

Extend the trusted native Web integration fixture with a versioned synthetic
module, pinned local toolchain, fixed vendored dependencies, deterministic
Go test and vet gates and a recorded ordered list of applicable mutations.
Exercise the real capture, validation, execution, accounting and cleanup
paths. Use test-only controls to stop after baseline or replay clean inputs
through equivalent validation and gate work. Verify executed commands,
scenario counts and actual overlap. Keep the source immutable.

Publish fixture, exact commands, revisions, tool versions, OS, filesystem,
CPU settings, limits, sampling cadence and raw sanitized observations.
For each worker setting (one, two), run baseline alone and a series of
increasing mutation prefixes with count-matched unchanged controls.
Start cold with empty private caches. For warm trials prime each fresh job
with identical clean work before timing. Record priming separately and
include its occupancy in whole-job peaks. Never seed from another job.
Keep cold and warm comparisons separate.

### Measure occupancy and cost

Use #169 observations from acquisition through disposal plus test-only
boundary readings before and after preparation, baseline, scenario work
and cleanup. Record timestamps, active workers, completions, coverage,
total and the same walk's acquisition, snapshot, workspace including executor
copies, dependency (GOMODCACHE), build (GOCACHE), scratch and other bytes.
Reconcile allocated bytes once, including cross-category links in other.
Keep gaps distinct from zero. Never substitute reservations or writes.

Compare post-baseline to pre-disposal changes by category against clean
controls. Divide signed build growth by completed scenarios over matched
intervals with comparable active work. Use batch endpoints under overlap,
leave baseline-only rates undefined and inspect transient samples separately.
Identify the largest sustained contributor and its share at the total peak.
Repeat with closer sampling if short phases are missed and check observer
overhead against ordinary runs.

Measure monotonic wall time and user plus system CPU for runner and child
processes through cleanup. Count actual compiler invocations by package
with a test-only tool trace in matched diagnostic replays. Verify the trace
on known cold and reused packages, distinguish repeated compilation from
gate calls and exclude trace overhead from primary timing. Publish only
sanitized counts. Missing counts remain unknown.

### Decide from evidence

Publish the baseline on #170. If growth is elsewhere or immaterial to peak,
report the measured contributor and recommend the owning follow-up.
If attribution is uncertain, repeat or report the gap. Keep current behavior
in both cases.

For material build growth, obtain explicit maintainer agreement on #170
before selecting a strategy. Record the baseline-derived minimum reduction
in observed total peak, maximum elapsed penalty, CPU and rebuild guardrails,
applicable workloads, repetitions and noise rule. Without agreement pause
optimization. No numerical target is assumed here.

Compare existing reuse with safe reuse of identical build inputs or bounded
retention at proven idle boundaries. Reuse risks stale results if inputs
differ. Reclamation risks recompilation and may come after the peak.
Keep Go policy in the Go integration. Require verified private ownership
and quiescence across all workers and descendants before removal. Skip
unsafe reclamation. Avoid cache-format assumptions and per-gate flushing.
Keep retained bytes charged and all existing failure paths intact.

Alternate current/candidate order across repeated matched pairs on the same
host with fresh private roots and identical inputs, instrumentation and
cache conditioning. Report individual pairs, median and spread by matrix
cell. Compute saved bytes as current peak minus candidate peak and costs
as candidate minus current. Show relative changes only for nonzero bases.
Reject incomplete or unequal work, changed outcomes, unsafe behavior or
missed targets. Publish rejected trials and reasons. Ship only a qualifying
strategy after repeating the comparison on the final implementation.
Otherwise retain current behavior and document the limiting trade-off.

## Risks / Trade-offs

Native runs require a trusted environment, synthetic data and no host
credentials. Test concurrent jobs, storage exhaustion and interrupted
cleanup with protected host sentinels. Sampling can miss transient peaks,
so report observed values and uncertainty. Roll back by reverting the Go
policy. No persistent migration is needed. List any design amendments in
the implementation PR. Return scope or contract changes to planning.
