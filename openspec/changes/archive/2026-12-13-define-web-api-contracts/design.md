# Design

## Context

W01 and W02 ship a static SPA with no API traffic. W04 needs the same
boundary that change 10 will implement. The [roadmap](../../../../docs/product/implementation-roadmap.md)
allows W03 to proceed while the Phase 2 report evolves.

## Goals / Non-Goals

Make every exchange testable offline. Keep the existing shell usable on
a static host. Describe server obligations here and exercise only contract
examples and isolated client calls in W03. W04 simulates state, W08 controls
the browser lifecycle and 10 implements enforcement.

## Decisions

### D1. One contract and one client

Use `api/openapi.yaml` with OpenAPI 3.1, local references and stable operation
IDs. Keep synthetic examples under `api/`. Use JSON with snake_case keys,
canonical enum values and UTC timestamps. Give the API path, report schema,
configuration and catalog independent versions. Require a coordinated change
for incompatible edits to established operations.

Generate and commit strict TypeScript types with `openapi-typescript`.
Use `openapi-fetch` with injectable fetch in `web/src/shared/api/`. This keeps
the typed call sites reviewable and avoids a second set of handwritten wire
interfaces. Pin compatible versions during implementation. Validate incoming
event data at runtime from the contract. Provide a stream URL builder and
decoder for browser-delivered messages. Leave connection scheduling and
UI state to W08. Importing the client starts no requests.

### D2. Same-origin session boundary

Use a host-only HttpOnly, SameSite=Strict session cookie, Secure over HTTPS.
Use HTTPS for deployment and permit plain HTTP only for loopback development.
Scope requests to the same origin. Require the exact trusted Origin and a
fixed non-simple header (`X-GateProof-Request: 1`) for every mutation,
including bootstrap. Deny cross-origin access and redirects. See
[OWASP CSRF guidance](https://cheatsheetseries.owasp.org/cheatsheets/Cross-Site_Request_Forgery_Prevention_Cheat_Sheet.html).
This supports cookie-authenticated event streams without a URL token.

All paths below are relative to `/api/v1`. Only session bootstrap can run
without a session. Use `Cache-Control: no-store` on session-bound responses.

| Method and path | Success and meaning |
| --- | --- |
| POST /session | 201 creates or 200 resumes a session and returns its fixed `expires_at` |
| GET /session | 200 reads current expiry without creating or extending a session |
| DELETE /session | 204 revokes access, closes streams and initiates cancellation and cleanup |
| GET /capabilities | 200 registered language IDs, adapters and policy limits |
| GET /scenarios | 200 versioned catalog with profiles, categories, IDs, severity, applicability metadata and EN/RU text |
| POST /projects/inspect | 200 resolved revision, candidate targets and repository configuration availability |
| GET /config/template | 200 command-free version 1 YAML as a JSON string field |
| POST /config/validate | 200 effective setup for review including eligible targets, selected scenario IDs and limits |
| POST /assessments | 202 initial snapshot for the reviewed ID or 200 existing snapshot on identical replay |
| GET /assessments/{id} | 200 authoritative status snapshot |
| POST /assessments/{id}/cancel | 202 cancellation requested or 200 current terminal snapshot |
| GET /assessments/{id}/events | 200 text/event-stream |
| GET /assessments/{id}/report | 200 single report JSON document for viewing and download |

Refresh uses GET session and the assessment ID from the Web route. An ID
identifies a resource and conveys no authority. Never persist payloads or
credentials in browser application storage. A missing, expired, ended or
lost session returns 401 `SESSION_UNAVAILABLE`. Stop recovery and clear
session data. Never silently create a replacement. For a live session,
foreign and unknown IDs both return 404 `NOT_FOUND`, including for streams
and downloads. If restart loses only the run, use the same 404. Exact TTL,
limits and cleanup mechanics belong to 10.

Use one safe JSON error envelope before streaming starts. Include a stable
code and optional field diagnostics with schema paths, line and column when
available. Use 400 for malformed input, 403 for policy denial, 409 for stale
setup or an unavailable report, 422 for invalid configuration or selection,
429 for a full queue and 503 for temporary service failure. Preserve codes
for EN/RU. Collapse unexpected HTML, unsafe text and transport failures to
safe client errors. Never automatically repeat a launch after lost responses.

### D3. Validate exactly what will run

Inspect accepts a Git URL and optional branch, tag or commit. Public and
pre-authorized private sources use the same shape. Only the server may
resolve approved sources and use read-only credentials. No local paths,
inline credentials or browser-supplied authorization. Server policy covers
protocol, host, destination, redirects and size before access.

Bind validation and launch to the inspected URL and resolved SHA. Use the
pinned revision even if the ref moves, or return a conflict if unavailable.
Pass one configuration source, either the captured root `.gateproof.yaml`
by reference or explicit YAML text from upload, editor or template. An
explicit document replaces the default in full. Keep repository contents
server-side and return a safe effective summary. This avoids reflecting
potentially sensitive gate arguments in the browser.

Validation accepts an optional target ID and optional complete selection
override using the [shared selection rules](../../../specs/configuration/spec.md).
An override replaces only the YAML selection. Return eligible targets with
IDs, language, relative path and metadata, plus any resolved target,
effective profile, filters, gate names, limits and catalog version. Permit
target discovery before choosing from multiple candidates. Never execute
commands during inspection or validation.

Only a launch-ready validation with one resolved target returns a fresh
prospective assessment ID. Bind it to the session and a server-side digest
of the reviewed inputs and effective setup, including revision, target,
configuration, selection, catalog version and capped limits. Avoid retaining
raw YAML for this binding. Launch resubmits those inputs, the ID and explicit
acknowledgment of native execution in a trusted environment. Revalidate policy
and compare before enqueueing. Changed inputs or effective settings require
409 and a fresh review. A policy denial takes precedence.

This ID also avoids a separate lookup API after a lost launch response.
W08 can put the ID in the route before sending the request and recover via
GET status. Validation alone creates no run. Until acceptance a status read
can return 404, so a lost response leaves the outcome uncertain. Only an
explicit retry with the same ID and inputs is safe. Accept once atomically
per session and ID. Identical retries return the existing snapshot, changed
inputs conflict and an unknown binding cannot start work. Bound unused
bindings by session lifetime and server limits.

### D4. Snapshots and bounded replay

A snapshot includes assessment ID, state, baseline outcomes, progress
counts, current work if known, a bounded masked log tail with truncation
information, expiry, report availability and the latest sequence. A pending
cancellation leaves the engine state intact until confirmed. Report status
is `pending` during execution and `available` or `unavailable` at termination.
Publish any retained partial report before the terminal snapshot. A failed
baseline retains baseline results and has no mutation results.

Use one SSE message format with a decimal `id` and JSON `data` containing
assessment ID, matching integer sequence, kind and typed payload. Reference
the discriminated JSON schema from the stream description and check framed
examples separately. Cover state changes, scenario start and completion,
gate completion and bounded masked log entries. Never serialize engine
objects, raw streams or exceptions. Heartbeat comments do not advance IDs.

Start at snapshot sequence zero or later. Open the stream with `?after=N`.
For native reconnection [Last-Event-ID](https://html.spec.whatwg.org/multipage/server-sent-events.html#the-last-event-id-header)
takes precedence. Replay retained events strictly after the cursor, then
continue live in the same contiguous sequence. Ignore duplicates. For an
unavailable cursor send a reset control message without an ID and close.
On reset, gap, malformed event or stream error, close and reread REST status
before opening a new stream. A terminal event also triggers a final snapshot
read. Stop on terminal state or lost access. This handles the race between
read and subscribe without requiring permanent event storage.

### D5. Consume the shared report

Follow the Phase 2 reporting specification for identity, versions, revision,
target facts, effective settings, baseline, scenarios, validation, gate runs,
evidence, recommendations, duration, metrics and completeness. Preserve
canonical states and verdicts. Treat the report as a single resource so
download and display cannot diverge. Session expiry belongs to status.

Use the current 04 draft as a compatibility sample only. It models rates
with `available` and `value`, so an unavailable rate remains distinct from
zero. Recheck the latest Phase 2 schema before implementing. In the API
notes and schemas mark unconfirmed wire fields as provisional, particularly
gate-level attribution for matrix cells, category summaries, high/critical
escapes, incomplete coverage alongside confirmed evidence and partial runs.
Keep provisional additions optional and demonstrate both presence and
absence. Missing data stays unavailable. No Web scoring, inference from
exit codes or recalculation from rows. Reconcile with 04 and 07 as published
and coordinate remaining differences with 10 before live integration.

## Risks / Trade-offs

- Generated types can drift. Regenerate to a temporary output and compare
  in Web CI. Check local references, schemas, operations and positive and
  negative examples, including event payloads, with pinned Web tooling.
- Schemas cannot prove timing, isolation or cleanup. Use ordered examples
  and injected transports here, deterministic simulations in W04 and real
  server tests in 10–12. Keep synthetic sensitive markers out of all
  public outputs, including errors, logs and evidence.
- Keep API examples, validators used only for development and generator
  tooling outside the static build. Add `api/**` to both Web CI path filters.
  Preserve the CLI build and existing Go checks.

## Migration Plan

Introduce the contract and client together in the implementation PR.
No deployed API or stored data requires migration. Before W04, reverting
that PR restores the W02 build. Once consumers depend on the contract,
coordinate any rollback with their owners.
