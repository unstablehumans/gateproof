# Design

## Composition and trust

Build a separate Go entrypoint under cmd/gpweb. Serve only a fixed
loopback address on a dedicated trusted host with no production access.
Check the configured authority and browser Origin directly, without
forwarded headers. No public listener or cross-origin grants. Plain HTTP
is for loopback only. Use strict host-only HttpOnly session cookies,
no-store, an exact mutation header and strict bounded JSON. Limit headers,
read time, open work, concurrent inspections and streaming writes. Use
structured operational logs with fixed messages and safe states only.

Use the existing application composition for discovery and registry data.
The HTTP package receives ports. Only the new composition entrypoint may
also depend transitively on native execution and concrete modules.
Test this exact allowance and preserve every core restriction, including
direct import ownership of os/exec. CLI builds need no Web tools.

Read immutable operator configuration at startup. Reject missing or
inconsistent policy. Exact HTTPS clone URL entries distinguish anonymous
reads and a server-provisioned read-only Basic credential scoped to one
repository. Supply secrets only to the server through private input,
never via argv, ambient credentials, repository fields or the runner.
The operator provisions read-only access at the Git service. Only smart
HTTPS upload-pack discovery and fetch are possible. Keep the existing
public address, HTTPS verification, no redirects and capture budgets for
both access modes. Private means access controlled, not an exception
for private IPs. Exercise real packs with a controlled transport in tests.
No runtime destination bypass.

## Review and admission

Inspect a captured tree in a private temporary workspace and release it
on every path. Return a commit, safe target facts (root path ".") and a
configuration presence bit. Reacquire by SHA for review and launch so no
session stores an idle checkout. Reject an unavailable or different SHA.
Reuse engine target matching, scope checks, configuration validation,
selection replacement, adapter checks and limit resolution before probes.
Review may return eligible targets without issuing an ID until one target
and a nonempty runnable configuration are resolved. Validate each bound
program and exact argv against operator entries with fixed absolute paths.
Do this before admission and enforce again at the native boundary.
Apply time and output ceilings even to explicit inputs.

Bind an unpredictable prospective ID to the owner and a SHA-256 digest
over unambiguous structured input (including exact YAML or repository
choice, SHA, resolved target and selection) and effective settings
including limits and catalog. Recheck policy before stale errors.
Serialize acceptance, replay and capacity checks. An identical accepted
request can recover its snapshot even during a Git outage. A retry never
creates another job. Discard unused reviews at a fixed cap or expiry.
Reject excess work without consuming an otherwise valid review.

## Scheduler and execution

Use memory and a lock for sessions, queue, running jobs, bounded event
rings and reports. No database or persistent job queue. Configure fixed
session TTL, worker count and pending capacity. Default to one worker,
two pending and a thirty minute session. Bound live sessions, retained
jobs, payload sizes and discovery concurrency independently. Release
the lock around capture, process I/O, cleanup and HTTP writes.
Check expiry on access and via a periodic sweep. Cancel queued work
immediately. Active work remains active until cleanup and wait complete.

Start a fresh runner process of the same executable per admitted job
through a native launcher. An in-process goroutine cannot enforce the
required server boundary. Use private pipes with bounded messages for
the pinned snapshot, effective request, trusted tool policy, progress
and one result. Never pass the server configuration, environment, session
or Git authorization. Keep caches and scratch private to the run.
Use the existing native process groups and warning, with a cancellable
context for engine work. Signal cancellation by closing the control
pipe, including on server loss. Drain output and wait. Bound termination
with a watchdog and fail closed on protocol errors, runner failure or
cleanup failure. Give each run a private temporary root, remove after
wait, handle leftovers on restart under exclusive ownership. A shutdown
revokes sessions, cancels work and drains workers. A restart recovers
no access. Native execution provides no containment against malicious
host code or deliberate process detachment. Use trusted workloads only.

## Public state

Keep status authoritative. Publish only safe typed progress (including
gate success and baseline outcomes), fixed log messages and bounded
ordered SSE replay. Subscribe without gaps using sequence under lock,
wake readers on change and reset lost continuity. Publish terminal state
and report availability atomically after finalization. Use report.Build
and the versioned public JSON with the prospective ID. No raw streams,
arguments, diagnostics or unfiltered metadata. Serve identical bytes for
view and export. Preserve schema 1 fixtures separately from schema 2
including sparse failures, root paths, inventory, environment, category
counts, evidence attribution and incompleteness. No browser evaluation.
Validate actual documents against offline contracts in addition to mocks.

## Deadline and process ownership

Validate explicit YAML and overrides before remote acquisition. The
launch request captures once, with its own start time and a deadline.
Pass the same bytes and absolute deadline through admission, queue and
IPC. Apply the tighter effective timeout from that start, including
time spent obtaining a repository default. If capture itself fails,
reject before admission. If a valid job exhausts its budget before
execution, finalize TIMEOUT without a probe. No new timeout on dequeue.

A runner and each native command have different process groups. For Web,
place a trusted supervisor between runner and each native invocation,
including probes. The supervisor owns the command group from creation,
observes runner loss via EOF and uses the existing group stop, wait and
verification path even if the runner dies abruptly. No control handles
reach a gate. Keep a separate lifetime handle or lock through supervisor
cleanup. Wait for group cleanup before removing the run directory and
publishing success. Restart must respect live ownership, never signal
stale PIDs from disk, and fail closed on unconfirmed cleanup.
