## Context

The engine serializes progress, but gate completion can also represent a
workspace or launch failure. The runner forwards completion facts to the
service. Status stores active scenario IDs and 100 log summaries. The SPA
uses ordered SSE notifications to refresh authoritative snapshots. Closed
schemas reject unknown properties.

## Goals / Non-Goals

Explain slow and concurrent checks through confirmed activity and a
recoverable log. Keep the existing execution route, authorization,
evaluation and retention model. Exclude O02 metrics, CLI display changes,
live timers, changes to scheduling and report schema changes.

## Decisions

### Capture facts where they become true

Use an explicit per-invocation observer on the gate execution path, bound
to the scenario ID (absent for baseline) and gate name. Carry it through
the gate runner to the native command request. Signal start only after
successful process start for the actual check. Exclude version probes,
toolchain preparation and validation. Entering RunGate is too early since
policy, workspace and findings checks can still reject the invocation.
Keep supervision, pipe draining and cancellation independent of Web I/O.
Clear running activity when command execution ends, before potentially
slow findings processing and workspace release. Keep the existing final
gate completion event for the recorded outcome.

Signal mutation application once after successful application in the
validation workspace. Replays for individual gates must stay silent.
Use the serialized engine publisher and typed runner updates. Send no
raw errors or process data. Preserve existing subscriber behavior for
unrelated events and keep CLI progress unchanged.

### Keep the snapshot authoritative

Under the run lock maintain a baseline gate or scenario-to-gate mapping.
Project pairs in active scenario selection order. A start sets only its
owner's gate. Clear on command end, completion, scenario exit and terminal
transition, including runner loss. A preparing scenario can lack a pair.
Publish each visible change with a sequence advance. Use existing log
notifications for both command start and end. Keep gate completion and scenario verdict independent.

Stamp each summary once at backend receipt in UTC and use the log event
sequence as its stable identity. Keep the 100-entry tail and 128-event
replay bounds. Map confirmed transitions and runner facts to fixed codes
and allowlisted fields. Close baseline on a confirmed phase outcome or
interruption. Record cleanup at the service storage boundary and report
availability only after retention succeeds, before terminal publication
under the same lock. Never infer success from FINALIZING. Keep the
single-line masked fallback within 512 characters. Reuse public identity
validation, reject controls and avoid raw runner strings, paths or args.

### Coordinate the wire format

Opt into extended snapshots and SSE with the same optional
`activity=1` query on launch, status, cancel and event requests. Treat
this as presentation only, outside review identity and idempotency.
Document both variants in OpenAPI. Preserve legacy response shapes by
default, projecting the same ordered records with plain masked logs.
Keep one replay buffer and cursor space.

In extended status use current_gate only for baseline and active_gates
as unique scenario_id and gate_name pairs during RUNNING. Extend Log with
sequence, recorded_at (RFC 3339 UTC), code and typed details by code,
including available duration in milliseconds, exit status, timeout,
failure category or verdict. Preserve level and message. Use identical
records for status and SSE. Validate state, owner membership and sequence
consistency in the client. On replay gaps use existing snapshot recovery.
Do not reconstruct activity by reducing the truncated log.

### Keep history readable

Render localized text from codes and escaped facts in both languages.
Use service order even when timestamps tie. Preserve the reader's scroll
anchor while retained, expose truncation if evicted and offer a keyboard
resume control. Follow new entries only while at the end. Avoid moving
focus or announcing every log entry. Keep active work visible separately
from history, stacking at narrow widths.

## Risks / Trade-offs

- More updates can exhaust replay sooner. Preserve coalesced status reads,
  test slow consumers, and check runner output bounds at maximum selection.
- Gate exit and outcome can differ. Display command end separately from
  evaluation and omit unavailable exit codes or durations on launch failure.
- Two projections add contract tests but protect strict clients. Verify
  legacy and extended cursors against identical runs and mock fixtures.

## Migration Plan

Ship backend and bundled Web together with regenerated schemas and mock.
Accept legacy snapshots without inventing timestamps or associations.
Rollback the pair together. No stored report migration is needed.
