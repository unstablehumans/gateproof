# Design

## Context

[W07c](../../../../web/src/setup/reviewedSetup.ts) retains an exact
launch binding for one confirmed target. [W03](../../../../api/README.md)
already defines reviewed launch, protected REST operations and SSE replay.
[W04](../../../../web/mock/run.ts) advances independently of subscriptions.
[Report](../../../../web/src/report/ReportRoute.tsx) already checks access
and serves both complete and partial documents.

## Goals / Non-Goals

Connect these boundaries within Online Assessment. The browser presents
server facts. Policy, execution, masking and evaluation stay with the
service and engine. Preserve language extensibility by using supplied
identifiers and counts, with no tool, language or fixture branches.
Keep the existing API, mock, demo and report behavior.

## Decisions

### D1. Make launch an explicit handoff

Place the warning, labeled checkbox and launch button next to the reviewed
settings in `web/src/setup/`. Explain host account access, lack of container
isolation and the trusted-only restriction before the action. Never accept
consent from YAML, URL parameters or preferences. Tie it to the current
binding, reset on invalidation and recheck the active inspection, deadline,
binding, acknowledgment and idle state synchronously on activation.

Build one `Wire["Launch"]` from the exact binding plus
`native_acknowledged: true`. Rebuilding from the displayed effective
settings could change the YAML or turn inheritance into an override.
Guard repeated activation before yielding to asynchronous work.

Use `#/assessment/:id/execution` in the existing hash router. On launch,
put the reviewed UUID in this path at dispatch, before waiting for a
response. A refresh during acceptance can then find the run. The ID
grants no access. Until launch it stays private. Discard the editor and
review on departure, as required by W07. Inform the user before launch
that leaving setup clears the draft.

Keep a single transient launch attempt at the common route owner in
`web/src/app/`. The user action starts the POST once and hands the
pending result, original deadline and exact retry request to the matching
execution screen. Never initiate a POST from a mount, location change or
replayed effect. Scope the attempt to this navigation, clear it on
departure or page hide and ignore stale results. A fresh route mount
without that attempt only reads session and status. This avoids persisting
YAML in navigation state and avoids double submission under StrictMode.

### D2. Separate refusal from uncertain delivery

Use the [typed client](../../../../web/src/shared/api/client.ts) with
the existing same-origin, no-store mutation and response checks. Keep
retry data only while necessary. Give each error safe localized guidance.

| Launch response | Action |
| --- | --- |
| Valid snapshot (202 or identical replay 200) | Forget the request and follow the snapshot, including an already terminal one. |
| QUEUE_FULL or SERVICE_UNAVAILABLE | Explain the specific refusal. Offer explicit retry with the identical request while still current. |
| STALE_SETUP | Drop the request. Require reinspection, review of the new effective settings and fresh consent. |
| BAD_REQUEST, POLICY_DENIED, NOT_FOUND or a 422 code | Drop the request. Explain the specific correction or access problem and offer fresh setup. Never reveal ownership. |
| Transport failure, unexpected response or unusable success | Check status with the same ID before offering retry. Never manufacture a new ID. |
| Current 401 or deadline | Clear the entire attempt and stop as in D5. |

A 404 **on the status check after uncertain delivery** can precede
acceptance. Keep the uncertainty visible, offer a status check and allow
only explicit identical replay while the in-memory attempt still exists.
Serialize these actions. Stop offering replay as soon as status finds the
run. A direct visit or reload has no payload to replay. On 404 show a
neutral missing message and allow manual recheck in case of delayed
acceptance. No run list, background search or silent replacement session.

### D3. Follow snapshots and ordered notifications

Keep execution state and effects in `web/src/execution/`, scoped to the
route ID. Validate the ID with the v1 schema before any request. Use the
session deadline from setup for launch. On a fresh visit read `session()`
then `status(id)`. Check response ID, finite matching expiry, completed
count within total, non-regressing sequence and counts, and pending report
only for active states. Reject contradictory snapshots safely. Use the
canonical terminal enum. Never classify an unavailable report as failure
of the assessment itself.

Render the latest coherent snapshot with W02 controls and tokens. Use
canonical status text and icons, localized guidance, UTC deadline, exact
counts and optional current work. Show baseline outcomes separately using
the same fields as Report. Distinguish no recorded gates from a pass.
Show log levels and the bounded masked tail with clear empty and truncation
messages. Render plain text only. Avoid raw output, error bodies, tool
arguments, invented verdicts or client-side masking heuristics.

For an active snapshot open one native EventSource using
[`streamUrl` and `decodeEvent`](../../../../web/src/shared/api/events.ts).
Close it explicitly on error to prevent independent browser reconnects.
Use SSE as ordered notifications for status reads. A gate completion
event lacks both the full baseline record and the next gate, so replaying
deltas alone would require guessing. Fetch a fresh snapshot on progress
or logs, coalescing bursts with at most one ordinary status read in flight.
Replace the whole tail from status. This trades extra reads during active
work for accurate facts with no periodic polling or unbounded event list.

- Track the contiguous event cursor separately from the rendered snapshot.
  Ignore duplicate sequences. A snapshot can cover events still in transit.
  Skip reads for covered sequences. At dispatch, record the highest
  sequence already observed. A response below that minimum is inconsistent.
  Only events received during the read can warrant a follow-up read for
  progress the response did not cover. Never roll the view back.
- On reset, gap, wrong ID, malformed frame or disconnect, close the source,
  invalidate outstanding progress reads and get fresh status. Resume only
  after the new active snapshot's sequence. A terminal event also closes
  the source and requires a fresh read covering that event. A confirmed
  terminal snapshot from any current operation stops recovery and streaming.
- Mark stale progress as disconnected. Close the stream on a failed or
  inconsistent status read and offer manual retry without a read loop.
  After every stream error, check REST status even if automatic reconnect
  is exhausted. EventSource errors do not expose HTTP status. Process
  lost access or termination first. Allow one automatic resubscription
  without sequence progress, then require manual retry. Merely opening
  the stream does not restore the retry budget. Never retry a mutation
  automatically.

### D4. Serialize cancellation and preserve the result

Allow cancellation only for a confirmed active run. Stop the subscription
and supersede pending progress reads before the single cancel POST. This
avoids competing snapshots. Resume after the returned active snapshot's
sequence, including intervening events. While cancellation is requested,
continue showing actual state and suppress repeat submissions. A reload
cannot infer a pending request from v1 status. The server handles repeats.
On failure without access loss explain the refusal or uncertainty, read
status and allow manual retry if still active. Bound stalled operations with
an abortable request timeout. An interrupted mutation may have succeeded.

Use the actual terminal snapshot even when completion wins a cancellation
race. Keep the outcome, baseline, log tail and counts visible. Explain
BASELINE_FAILED separately. For `available` offer a link to
`#/assessment/:id/report`, including for interrupted runs. An explicit link
lets users read the terminal state without an unexpected focus change.
Leave authorization, report reads, partial results and JSON download to
the existing route. For `unavailable` explain the absence and omit the link.

### D5. Bound access and lifetime

Follow the protected Report route's transport and lifecycle pattern.
Handle current REST 401 and 404 at headers even if the body stalls.
A 404 for a previously confirmed run clears its data and stops tracking.
D2 covers the special case before launch acceptance.

Enforce the original UTC deadline independently of network activity.
Check time before actions and publication, arm a capped timer and recheck
on visibility changes. Stop work on expiry or lost access.
Clear pending requests, protected data, consent, actions and retry payloads.
A session replacement must never extend the original deadline.

Check the live route and operation identity for each response, rejection,
timer and stream callback. Ignore superseded work including late 401s.
Cancel requests, close subscriptions and clear timers on departure.
Clear the protected DOM on pagehide before browser caching. On persisted
pageshow start with fresh authorized reads. A skip link or preference
change preserves the current screen. Never send cancellation on departure.
Do not store data in history state, application storage, console, analytics
or error details. The only persisted preferences remain locale and theme.

### D6. Verify in the application

Use matching EN/RU messages, accessible labels and concise live feedback
for stage changes and recovery. Keep logs readable without announcing
each line. Preserve focus during updates and give it a predictable target
when an action disappears. Test long identifiers and summaries in both
themes from 320 CSS pixels.

Exercise the [loopback cases](../../../../web/README.md#repeatable-cases)
with synthetic inputs. Use deterministic clocks, held responses and
schema-checked fixtures for exact races, invalid streams, stalled bodies
and expiry. Verify native browser delivery and reload against W04 as
well as the production build without mock code. Follow the
[Web verification procedure](../../../../web/README.md#verification).

## Risks / Trade-offs

- Reload discards the original request by design. Only status recovery
  remains available. A known refusal that requires changed input costs
  another setup, avoiding persistence of repository or document details.
- A quiet stream provides no proof of continued access. The deadline
  always applies. Earlier revocation is observed on stream closure or
  the next protected call. W08 cannot prove server cleanup or masking.
- W04 has short timing windows for partial cancellation and expiry. Use
  controlled tests for those boundaries and avoid timing-dependent sleeps.

## Delivery and rollback

After planning approval and merge, deliver Web code, tests, translations,
walkthrough and visual evidence in a separate PR. Reverting that PR
restores setup through review and direct protected reports without a data
migration. Archive only with explicit user approval.
