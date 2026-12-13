# GateProof Web API v1

[OpenAPI](openapi.yaml) defines the same-origin Web boundary. Phase 4A owns
it until Phase 4B starts. Coordinate changes with the backend team from then
on. Review incompatible changes with consumers before updating examples
and generated files. The API path, report schema, configuration and catalog
are versioned independently.

The [examples](examples/) are offline JSON exchanges grouped by operation
ID and status. Each `request` and `response` is the corresponding JSON body.
Headers and path parameters are specified in OpenAPI. Examples are independent
synthetic cases, including alternative outcomes for the same ID. W04 will
simulate state transitions. Change 10 owns server checks and cleanup.
Changes 11–12 verify behavior with the server.

## Session and access

Use HTTPS in trusted deployments. Plain HTTP is limited to loopback
development. Accept only same-origin calls without redirects or cross-origin
grants. Every mutation, including session creation, requires the browser's
exact trusted Origin and `X-GateProof-Request: 1`. Set a host-only HttpOnly
SameSite=Strict cookie, Secure on HTTPS, and return `Cache-Control: no-store`.
Never put credentials in the URL or application storage.

| Exchange under /api/v1 | Result |
| --- | --- |
| POST /session | Explicit bootstrap creates (201) or resumes (200) with a fixed UTC expiry |
| GET /session | Read current expiry without extending it |
| DELETE /session | Revoke access, close streams, cancel work and initiate cleanup (204) |
| GET /capabilities and GET /scenarios | Server limits, language and adapter IDs, versioned catalog, profiles and translations |
| POST /projects/inspect | Resolve a Git revision and discover targets and repository configuration |
| GET /config/template and POST /config/validate | Obtain an inert template or review effective settings |
| POST /assessments | Accept once (202) or return the existing snapshot on identical replay (200) |
| GET /assessments/{id} | Read authoritative status and expiry |
| POST /assessments/{id}/cancel | Request cancellation (202) or return the unchanged terminal snapshot (200) |
| GET /assessments/{id}/events | Replay and stream progress |
| GET /assessments/{id}/report | Read or download the same session-bound JSON document |

After refresh, read the session and recover status using the route ID.
An expired, ended or lost session returns 401 on all protected calls.
Clear in-memory data and stop recovery. Never silently replace the session.
Close streams and clean up outstanding work and temporary data on expiry.
If restart loses only the assessment, return the same 404 used for unknown
and foreign IDs. Apply ownership checks before disclosing resource state.

## Reviewed launch

1. Inspect an HTTPS Git URL and optional branch, tag or SHA. The server
   validates protocol, host, destination, redirects and size. Only approved
   public or pre-authorized private sources are allowed. Keep read-only
   credentials on the server and away from execution. Run no project commands
   during discovery or validation.
2. Submit the URL and resolved SHA with the captured root `.gateproof.yaml`
   by reference or an explicit version 1 document. Upload, template and editor
   text replace the entire default. Missing or invalid input fails. Keep
   repository YAML private. A supplied selection replaces just that section.
   Apply the [shared selection rules](../openspec/specs/configuration/spec.md)
   and cap timeout and output under server policy. Capabilities and review
   use integer `timeout_ns` and `output_bytes` within the safe integer range.
   A 500 ms timeout is 500000000 ns. Custom selection requires at least one
   included category or ID.
3. Review eligible targets, scenario IDs, gate names, effective limits and
   catalog version. Only a launch-ready review with one resolved target
   issues a prospective UUID. Bind it to this session and a digest of
   the reviewed input and effective setup. Limit unused bindings by count
   and session expiry. Validation alone creates no run.
4. Send that ID, the reviewed setup with explicit target, catalog version
   and native execution acknowledgment. The server rechecks policy, pins
   the reviewed SHA even if the ref moved, and rejects changed inputs or
   effective limits. If the SHA is unavailable, review again.
5. On a lost response check status with the prospective ID. A 404 before
   acceptance leaves the outcome uncertain. Only explicitly retry the exact
   request with the same ID. Atomically accept at most one run per binding.
   Unknown bindings cannot launch. Repeated cancellation retains actual state
   until the engine confirms termination.

## Errors before streaming

Use the operation's `x-error-codes` allowlist on its referenced response.
Keep codes and technical values stable across EN/RU. Diagnostics identify
a safe schema field and reason, with one-based line and column when known.
Never echo values, YAML lines, secrets, gate arguments, raw output or exceptions.

| HTTP | Meaning |
| --- | --- |
| 400 | Malformed request |
| 401 | Session unavailable, including after restart |
| 403 | Origin, request header or policy denial, even if the review is stale |
| 404 | Unknown or foreign resource |
| 409 | Stale setup, pending report or permanently unavailable report |
| 422 | Invalid configuration, selection, target, language or missing acknowledgment |
| 429 | Queue full |
| 503 | Temporary service failure |

## Progress and recovery

A snapshot carries the latest sequence and up to 100 masked log summaries
of at most 512 characters each. Mark truncation explicitly. Publish retained
partial results before terminal status. A failed baseline preserves separate
gate outcomes and stops before mutation.

[Stream samples](events.sse) illustrate default SSE messages after sequence
8 for the [two-scenario run](examples/replay.json) and a separate reset
control example. Each decimal event ID equals its
JSON sequence. Heartbeat comments and reset have no ID. The stream media
type points to the payload schemas through `x-data-schema`.

- Subscribe with `?after=8`. Replay from 9 including events between status
  and subscription, then continue live. A browser reconnect carrying
  `Last-Event-ID: 11` resumes at 12 even with the original query cursor.
- Ignore duplicates. If the cursor is outside retained history send reset
  and close. A reset, gap, wrong assessment, malformed data or transport
  error requires closing the stream and reading status before resuming.
- Read status once more on a terminal event. Stop on termination or lost
  access. Use REST to distinguish expiry, missing runs and temporary errors.

## Report compatibility

Reference revision [86fe850](https://github.com/unstablehumans/gateproof/tree/86fe850/internal/report)
introduced Phase 2 schema 1. Durations and timeout are nanoseconds. Keep
`available: false` separate from a genuine zero rate. Preserve counts,
canonical verdicts, localized text and every engine-supplied result.
Only expose safe metadata, findings and diagnostics. Gate arguments never
belong in a report. A nonzero exit alone proves no detection.

The optional fields marked provisional in OpenAPI cover gate verdicts,
finding attribution by gate name, per-scenario and report incompleteness,
category summaries and high/critical escapes. [Report examples](examples/reports.json)
include both a projected full document and a partial document without
those extensions. Missing values stay unavailable. Do not infer matrix
cells, metrics or coverage from other fields. Reconcile with Phase 2
change 07 and backend change 10 before live integration.

See [Web developer notes](../web/README.md#web-contract) for regeneration,
verification and client usage.
