# GateProof Web API v1

[OpenAPI](openapi.yaml) defines the same-origin Web boundary. Web and Backend share
ownership of the contract. Review incompatible changes with consumers before updating examples
and generated files. The API path, report schema, configuration and catalog
are versioned independently.

The [examples](examples/) are offline JSON exchanges grouped by operation
ID and status. Each `request` and `response` is the corresponding JSON body.
Headers and path parameters are specified in OpenAPI. Examples are independent
synthetic cases, including alternative outcomes for the same ID. The mock simulates state transitions. The Go service enforces server checks and cleanup.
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
| POST /session | Create (201) or renew (200) setup on explicit inspection |
| GET /session | Read the current setup cutoff without renewal |
| DELETE /session | Revoke access, close streams, cancel work and initiate cleanup (204) |
| GET /capabilities and GET /scenarios | Server limits, language and adapter IDs, versioned catalog, profiles and translations |
| POST /projects/inspect | Resolve a Git revision and discover targets and repository configuration |
| GET /config/template and POST /config/validate | Obtain an inert template or review effective settings |
| POST /assessments | Accept once (202) or return the existing snapshot on identical replay (200) |
| GET /assessments/{id} | Read authoritative status and terminal result expiry |
| POST /assessments/{id}/cancel | Request cancellation (202) or return the unchanged terminal snapshot (200) |
| GET /assessments/{id}/events | Replay and stream progress |
| GET /assessments/{id}/report | Read or download the same session-bound JSON document |

Deploy matching SPA and server builds together. The session exchange now
returns `setup_expires_at` instead of `expires_at`. Only POST renews setup.
The UTC value can be in the past while an authorized launch, queued or
active work, or retained results keep the owner alive. Setup operations
(capabilities, inspection, catalog, template and validation) then return
409 STALE_SETUP. Reinspect explicitly. A later inspection cannot extend
an earlier review binding.

Snapshot `expires_at` is absent during execution and required on every
terminal outcome, including one without a report. The server retains
each result from that transition for `report_retention_seconds` (default
86400). No request renews it. With a live owner, expired IDs return the
same 404 as foreign and unknown IDs. At last-owner cleanup the old
cookie loses access. Both downloads require a fresh JSON read. The
browser can package schema 2 as a self-contained offline HTML file.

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
   and their original setup cutoff. Validation alone creates no run.
4. Send that ID, the reviewed setup with explicit target, catalog version
   and native execution acknowledgment. The server rechecks policy, pins
   the reviewed SHA even if the ref moved, and rejects changed inputs or
   effective limits. If the SHA is unavailable, review again.
5. On a lost response check status with the prospective ID. A 404 before
   acceptance leaves the outcome uncertain. Only explicitly retry the exact
   request with the same ID. Atomically accept at most one run per binding.
   Unknown bindings cannot launch. Repeated cancellation retains actual state
   until the engine confirms termination.

### Directory preview

Set `target_preview` to true in Setup for both validation and launch. Omitting
the flag preserves the original closed v1 response. First validate without a
selector to get eligible targets and `allow_custom_targets`. If permitted,
enter an additional relative path. Exact eligible paths also work under
restricted policy. Send either `target_path` or `target_id`, then review
`target_preview.target`, `project_root`, the applicable `manifest` and ordered
`gates` with their directories. Launch with the exact validated Setup. A custom
target need not appear in the list. Never substitute its resolved ID for a path.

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
| 404 | Unknown, expired or foreign resource |
| 409 | Stale setup, pending report or permanently unavailable report |
| 422 | Invalid configuration, selection, target, language or missing acknowledgment |
| 429 | Queue full |
| 503 | Temporary service failure |

## Progress and recovery

A snapshot carries the latest sequence and up to 100 masked log summaries
of at most 512 characters each. Mark truncation explicitly. Publish retained
partial results before terminal status. A failed baseline preserves separate
gate outcomes and stops before mutation.

Pass `activity=1` on launch, status, cancellation and event requests to
receive [extended activity](examples/activity.json). Omitting it preserves
the plain log shape. This option changes neither launch identity nor cursor
ordering. Reconnect with `?after=141&activity=1` for the example snapshot.

On status GET add `resources=1` alongside `activity=1` to receive
`resource_usage` as in the example. Poll once per second while active.
Its revision advances independently of SSE sequence. On disconnect or
after two seconds without a newer revision, clear current values until
a fresh sample arrives. Preserve observed peaks across gaps. A current
value cannot exceed its peak or appear after termination. Optional
`disk.current_breakdown` belongs to that same current value and expires
with it, even when the peak remains visible.

- Read `current_gate` only during baseline. During scenario execution,
  join `active_gates` to `active_scenarios` by ID. A scenario can be
  active without a running gate. Recover these fields from status even
  if earlier log entries have been evicted.
- A log event carries the same payload as its snapshot entry. Its sequence
  matches the SSE ID. Order entries by sequence, since UTC receipt times
  can tie. Use the fixed code and associated fields for translation.
- A command end precedes gate evaluation. Gate duration uses milliseconds
  in timed summaries. A gate exit code does not establish a scenario verdict.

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

Live runs use the same schema 2 document as the CLI. Durations use
nanoseconds. The public model includes environment, limitations, selection
inventory, effective gate definitions without arguments, attributed
evidence and category summaries. Never infer verdicts or recompute rates.
Respect unavailable rates even when their numeric value is zero. Root
report paths may be empty. Discovery presents the root as a dot.

Optional schema 2 `resource_usage` stores observed memory (summed RSS)
and disk (allocated blocks) peaks in bytes. Coverage is `sampled` or
`partial` with a peak, or `unavailable` without one. A measured zero
is valid. Treat a missing extension as unavailable. Upgrade strict readers
before importing extended reports. Schema 1 stays unchanged.

Optional `disk.peak_breakdown` describes the first observation reaching
the largest disk total. A later tie cannot supply missing categories.
Both forms require all seven nonnegative safe integer counts in
`DiskBreakdown`. Their sum must equal the corresponding byte count.
Other includes unclassified owned bytes and links across categories.
Missing details leave the total usable. Never infer zeros from absence.

The [schema 2 example](examples/report-v2.json) and the shared Go
[fixtures](../internal/report/testdata/saved) exercise the live shape.
[Legacy examples](examples/reports.json) retain schema 1 with optional
fields for the demo and mock. The API path stays at v1.

See [Web developer notes](../web/README.md#web-contract) for regeneration,
verification and client usage.
