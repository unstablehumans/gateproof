# Design

## Context

The [W03 examples](../../../../api/README.md) are independent exchanges.
For example, the completed and cancelled reports use the same ID, while
the [replay example](../../../../api/examples/replay.json) follows another
run. Serving files by URL alone would let a cancelled run later succeed.
W04 needs one consistent history per accepted ID.

## Goals / Non-Goals

Exercise the [existing client](../../../../web/src/shared/api/client.ts)
and [event decoder](../../../../web/src/shared/api/events.ts) over the
same paths a backend will serve. Provide controls for tests without adding
public endpoints, mock fields or UI. W08 owns the browser's subscription,
retry and refresh logic. Server enforcement and cleanup remain with 10.

## Decisions

### D1. Opt in at the development server

Add a documented `pnpm dev:mock` command under `web/`. Load a Vite
development middleware only on explicit mock startup, bound to loopback.
Keep modules and fixtures in `web/mock/`, outside the application entry
graph and public assets. Include them in strict typing, lint and Web tests.
Select a named case at startup using a server-only setting. Reject unknown
case names. Restart to reset the local instance. Ordinary development,
build and preview never mount it, including builds in a mode named mock.

[W01](../2026-12-13-bootstrap-web-frontend/design.md) anticipated
MSW for W04. Use the existing Vite server here. Keeping state outside the
page lets reloads retain progress, the browser manage HttpOnly cookies and
native EventSource consume a real HTTP stream. This avoids shipping a
worker or introducing a browser persistence scheme. An injected fetch stub
alone would miss these behaviors. The cost is a small HTTP adapter for
cookies, request bodies and streaming. Keep case logic independent of Vite
and test it directly as well as over loopback HTTP.

### D2. Restrict access and lifetime

Mount only the API namespace. Reject unmatched API requests locally before
SPA fallback or proxying. Check Host against the configured loopback origin,
disable cross-origin grants on the mock surface and require the exact Origin
and `X-GateProof-Request: 1` for mutations including bootstrap. Use bounded
request bodies, safe errors and `Cache-Control: no-store` on all exchanges.
Never log inputs or accept URLs as destinations, filenames or commands.

Use the v1 host-only `gateproof_session` cookie with HttpOnly, SameSite=Strict,
an API path and Secure on HTTPS. Use a dedicated loopback hostname or
browser profile because cookies span ports on the same host. Generate
opaque random session tokens and fresh assessment UUIDs in development.
Use seeded assessment IDs only in isolated tests so restarting the server
cannot reassign an old ID. Limit in-memory sessions, unused bindings, runs,
replay and listeners. Refuse excess work with an applicable v1 error.
Only bootstrap creates or resumes a session. Check lifetime before ownership
and ownership before resource details, including before opening SSE.

Schedule expiry even for idle sessions and recheck it on access. On end,
expiry or disposal, detach streams, cancel scheduled steps and drop
bindings, histories and reports. A restart loses all sessions. A disconnect
only removes its subscriber. Fresh sessions cannot acquire an old binding
or run by replaying its ID. No browser application storage, real credentials
or persistent history is involved.

### D3. Use a finite set of reviewed setups

Use W03 types and runtime schemas. Reuse compatible synthetic values from
[the examples](../../../../api/examples/) and keep additional cases local
to Web. Match documented inputs to prepared responses. This limits free-form
editing in the mock but avoids implementing a second configuration parser,
policy evaluator or scenario engine. Document supported inputs and safe
rejections, including a valid explicit YAML case with gates. Never silently
select a nearby case or fall back to repository defaults.

| Operation group | Cases to exercise |
| --- | --- |
| Capabilities, catalog, template | Registered IDs, policy limits, versioned EN/RU entries, standard, extended and custom profiles, command-free template |
| Inspect | Public and approved private samples, branch, tag and SHA, multiple targets, missing repository configuration, denied source, unsupported language |
| Validate | Discovery without a binding, repository and replacement YAML, category and ID inclusion and exclusion, exact capped nanoseconds and bytes, invalid YAML and selection |
| Launch | Acknowledgment, stale inputs or limits, policy denial, queue full, temporary failure, dropped response and exact retry |
| Status, events, cancel, report | Success, failed baseline, failure, timeout, cancellation, completion race, partial and unavailable reports, replay gap and expiry |

For a ready review allocate a fresh UUID and bind it to the session, a
fingerprint of the accepted input and the effective fixture. Normalize the
resolved target into the expected launch setup even when discovery picked
it implicitly. Compare structured fields independent of JSON key order.
Preserve YAML bytes, selected filters, resolved SHA, catalog and exact
limits. Retain no submitted YAML. A moved ref cannot change the pinned SHA.

For an authorized binding, check policy before staleness. Require the
acknowledgment and compare the launch with the binding. Check for an
identical accepted run before queue capacity. Commit acceptance once
before writing the response, even for concurrent retries. Simulate lost
delivery by dropping the response after acceptance in a controlled test.
Exercise missing acknowledgment with raw HTTP because the typed client
requires literal true. Test malformed requests separately from valid
negative fixtures.

### D4. Drive snapshots and streams from one timeline

Use ordered synthetic steps per case. Inject time and ID sources for
repeatable tests, with a manual clock and fresh state per instance.
Local development uses scheduled steps relative to launch and a fixed
session lifetime relative to bootstrap. Reads, reconnects and subscriber
counts never drive progress. Avoid sleep-based tests of timing boundaries.

Apply each step once, update the snapshot and bounded replay history,
then notify listeners. Include state changes, scenario starts and
completions, gate completions and masked logs. Keep the latest 100 log
summaries, each at most 512 characters, with explicit truncation. Track
replay retention separately. For failed baseline keep gate outcomes and
stop before scenarios. Cancellation marks a pending request internally.
Resolve cancellation and completion in step order, discard losing steps
and publish at most one terminal transition.

Validate the ID, required `after` cursor and any supplied Last-Event-ID.
Reject malformed headers with 400 before streaming. A valid header takes
precedence, including when it points ahead of status. Replay events strictly
after the effective cursor and attach live delivery without a gap. Each
default SSE message has a decimal ID equal to its JSON sequence. Heartbeat
comments consume no IDs. For a cursor with missing history or a future
position, emit the ID-less reset and close. A terminal event follows the
final status update and ends delivery. Release resources on disconnect.
Use a test-controlled interruption and the W03 decoder to verify recovery
from authoritative status without implementing W08.

### D5. Publish precomputed reports

Choose the matching document for the run and substitute only consistent
identity and fixture facts. Publish any retained report before terminal
status and notification. Keep pending and permanently unavailable conflicts
distinct. Include a completed case with attributable evidence, mixed gate
outcomes and supplied category and high/critical summaries. Include a
partial case without provisional fields and with unavailable and zero rates.

Follow the [v1 compatibility notes](../../../../api/README.md#report-compatibility).
Keep provisional gate verdicts, attribution, incompleteness and summaries
optional. Check links between setup, events, snapshots and reports in tests.
Never derive missing fields, score rows or turn gate failures into evidence.
Coordinate future reconciliation with Phase 2 and 10 outside W04.

## Risks / Trade-offs

- **Contract drift.** Exercise every operation through the adapter. Reuse
  [W03 checks](../../../../web/scripts/contract.mjs), generated validators
  and operation-specific error lists. Check emitted status, headers, JSON,
  empty 204 bodies, SSE framing and cross-exchange consistency. Keep tests
  of deliberately invalid input separate from valid exchange checks.
- **Accidental production inclusion.** Fail Web verification on mock modules
  in the production bundle graph or mock files and distinctive fixture data
  in emitted assets. Prove the check detects a contaminated test artifact.
  Exercise preview separately from opt-in browser tests.
- **False confidence.** Use two browser contexts and real HTTP for cookie,
  stream and reload tests. Document the simulation limits. No mock result
  establishes real execution safety, cleanup or MVP acceptance.

## Migration Plan

No stored data or API migration is required. Stop the local process to
discard its state. Before dependent changes, reverting the implementation
removes the mock and its tests without affecting W03 consumers.
