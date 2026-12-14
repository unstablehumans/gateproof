# Proposal

## Why

Assessments are slow because scenarios run strictly one after another in the
shared engine, so a scan's wall-clock time is the sum of every scenario's
cost. Each scenario already starts from its own fresh workspace copy and each
gate runs in its own snapshot, so isolation does not depend on sequence — the
sequential loop is the only reason the costs add up. Product requirements
[MVP v1.1 §8](/docs/product/gateproof-mvp-requirements.md) currently words
scenario execution as sequential (baseline → sequential scenarios → report),
which blocks this improvement until the wording is amended with explicit
approval.

## What Changes

- Bounded parallel scenario scheduling in the shared Core Engine: up to N
  scenarios in flight at once, N taken from a caller-controlled limit.
  Default N = 1 preserves today's sequential behavior and results.
- CLI: `scan` gains `--parallel N` — a trusted-caller option, validated and
  bounded, following the flag conventions of §14.
- Web: the operator policy gains a per-assessment scenario-concurrency
  ceiling (precedent: the existing bounded `Workers`/`Pending` policy fields
  for assessment queueing under §17). The effective limit is exposed as a
  server limit at configuration review. The web runner child plumbs it into
  the engine.
- Interruption semantics are preserved and extended to multiple in-flight
  scenarios: cancellation or deadline stops scheduling new work, interrupts
  active commands, gives every interrupted scenario its own CANCELLED or
  TIMEOUT verdict, and records no run and no completion event for unstarted
  scenarios.
- Results remain deterministic: verdicts, metrics and the report stay in
  selection order regardless of completion order; the report now maps
  recorded runs to the inventory by scenario ID instead of relying on the
  sequential prefix property.
- Engine progress emission is serialized; events already carry scenario IDs,
  so interfaces receive interleaved but individually well-formed events.
  CLI progress lines follow events as today. Web status reports the set of
  currently active scenarios instead of a single `current_scenario`, and the
  execution UI renders that set.
- Resource amplification stays bounded and host-controlled: the limit is
  capped, the default is 1, and repository YAML cannot raise it (untrusted
  input can only tighten limits, per the established ceilings model).
- Product requirements §8 is amended, with explicit user approval requested
  in this change's planning PR: the sequential wording becomes bounded
  configurable parallel scenario execution with unchanged baseline-first
  ordering and per-scenario isolation.

### Non-goals

- Parallel gate runs within one scenario — gates stay sequential and
  independent.
- Sharing a persistent Go build cache between gate invocations — gates keep
  their private per-invocation cache environment; this is a separate
  optimization the native-execution spec would already permit.
- Configuring parallelism from `.gateproof.yaml` — the repository document is
  untrusted and cannot grant host resources.
- Environment-variable configuration, TUI changes, and any change to the
  timeout model, verdict logic, metrics or report model semantics.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `assessment-engine`: scenario scheduling requirement becomes bounded
  parallel execution with preserved isolation, deterministic selection-order
  results, serialized progress events and interruption semantics covering
  multiple in-flight scenarios.
- `cli`: scan invocation gains the `--parallel` option with validation,
  bounds and a default of 1.
- `web-api-contracts`: configuration review exposes the effective
  scenario-concurrency server limit; assessment status reports the active
  scenario set.
- `web-assessment-execution`: progress presentation renders the set of
  concurrently active scenarios with the same counts, logging and recovery
  guarantees.

## Impact

- Roadmap track: post-MVP, user-requested follow-up on the Core Engine
  track shared by CLI and Web. Prerequisites — MVP changes `04`, `07`, `10`,
  `11` and `12` — are all implemented and archived; no MVP change is
  reopened.
- Shared contracts owned here: the engine progress-event contract
  (`assessment-engine`) and the web status/event schema
  (`web-api-contracts`). The active `repair-loopback-web-setup` change owns
  `assessment-backend` and `web-configuration-editor` — no overlap.
  `polish-cli-experience` is being cancelled by its owner, removing the only
  other pending `cli` delta.
- Implementation surface (separate PR after planning approval):
  `internal/engine` (scheduling loop, run slots, serialized emission),
  `internal/report` (scenario-ID keyed run mapping), `internal/backend`
  (active scenario set in run state), `cmd/gateproof` (flag and plumbing),
  `cmd/gpweb` (policy field, runner plumbing), `internal/app` (option
  wiring), plus the §8 one-line amendment in
  `docs/product/gateproof-mvp-requirements.md`.
- Testing: unit and integration tests for scheduling order, determinism,
  interruption with N > 1, progress serialization and CLI/Web plumbing,
  run under the race detector; existing sequential-path tests must pass
  unchanged with the default limit.
- Security posture unchanged: workspace containment, native-execution
  boundaries, masked logs and cleanup guarantees are preserved; the only
  new trust decision is the host-side concurrency limit.
