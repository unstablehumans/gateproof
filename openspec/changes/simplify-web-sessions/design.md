## Time and ownership

Today `Server.access` creates one context with a fixed deadline. Launch
review and queued jobs inherit it. The same deadline controls the sweeper,
SSE, every snapshot and three independent browser flows. Increasing the
timeout would still cut off late launches. Renewing everything on reads
would let a background tab keep old data indefinitely.

Use one host-only HttpOnly strict browser cookie and separate lifetimes.

| Resource | Starts | Ends |
| --- | --- | --- |
| Setup | Explicit project inspection bootstraps or resumes the owner | `session_seconds` later (existing default 1800, range 1–86400) |
| Launch and run | Authorized launch enters source review | Final outcome under existing assessment timeout, cancellation or failure |
| Result, logs and events | First terminal transition, including queued timeout and cancellation | `report_retention_seconds` later (new default 86400, range 1–86400) |

Use server UTC time. At equality access has ended. Retention applies even
when no report exists. Discard sources, runner resources and credentials
as soon as their existing lifecycle allows. Never retain them for export.
Keep results in memory. Restart, explicit revocation and loss of the cookie
can cut access short. The availability date is an upper bound.

A valid explicit inspection requests a setup window automatically. A
repeat bootstrap on a live owner renews setup alone. Never extend earlier
review bindings, results or execution budgets. Bind each prospective ID
to its setup cutoff and digest. Reject new launch attempts with an
expired unused ID. An accepted ID follows its run lifetime, including
identical replay. A new setup
can coexist with earlier reports. Home, demo, typing, refresh, status,
streams and downloads never create or renew ownership. A current setup
clears its draft on its own cutoff or confirmed access loss. A stale tab
cannot erase another tab's run. No periodic keepalive.

## Server transitions and cleanup

Use a cancellable owner context for revocation and shutdown. Give setup
requests their own bounded contexts. Under the server lock verify the
owner and binding before launch review. Protect that in-flight launch
from setup expiry by atomically reserving the valid binding and
capturing its digest and cutoff. Leave one reservation per ID through
pruning and review capacity pressure. Bound reservations by the review
limit. Concurrent identical submissions await the same admission
decision within the request budget. Return 202 once, then 200 with the
owned snapshot, or the same rejection on failure. Changed input cannot
join the reservation. Only the holder may commit after cutoff using the captured
proof. On failure restore the binding only if still valid and retryable.
Keep preflight request limits and count acquisition
and queue time against the existing job deadline. A reservation cannot
bypass revalidation, rejection, capacity or the single-admission check.
Release it on all exits. Recheck revocation before committing. An
identical racing request or a lost response must never start a second job.

Active work keeps its owner alive without a connected browser. User
cancellation stops only the chosen job. Preserve TIMEOUT versus CANCELLED.
Revocation closes streams and cancels reservations and work immediately,
including after setup expires. Late callbacks cannot republish data.
Handle terminal publication under the same lock for queued and running
paths. Assign the result deadline once with the final state and optional
report, before notifying subscribers. Replays and retries preserve it.

Use the same locked pruning rules on access, admission and the periodic
sweep. Check status, events, cancellation, report reads and both replay
paths. Reject expired items even between ticks. Drop each expired run,
its replay data and unused expired bindings. Remove the owner when no
setup, launch, nonterminal work or retained result remains. Preserve the
64-owner, 32-binding and 16-run limits and bounded queue. Prune before
capacity checks. A full store rejects new work without evicting promised
results. A longer retention interval consumes more memory and can delay
admission. Operators can reduce retention. Keep all context and stream
reads race-free and avoid waiting on I/O while holding the lock.

## Web contract and recovery

Update v1 in lockstep for this source-built service. Regenerate schemas,
validation and examples. Older clients equate unrelated deadlines and
must reload matching assets. Document this semantic migration and the
new policy in the operator example and Makefile.

- POST /session creates (201) or resumes (200). Rename the session
  timestamp to `setup_expires_at` in both POST and GET. It describes
  only the latest setup window and can be in the past on GET while
  work or results keep the owner alive. GET has no side effects.
  Reject inspection, template, validation, capabilities and catalog
  calls outside this window with 409 STALE_SETUP for a live owner.
  Capture the cutoff on entry and refuse late publication against it
  even if another tab renewed setup. Keep status, events, cancel,
  report, accepted replay and explicit revocation available.
- Snapshot `expires_at` is absent while nonterminal and mandatory on
  every terminal state. Reject inconsistent combinations. Do not
  compare it with the setup cutoff. SSE terminal events prompt a
  fresh status read. Access errors remain 401 for a lost owner and
  indistinguishable 404 for expired, foreign or unknown IDs under a
  live owner. Keep strict origin, mutation header, cookie transport,
  no-store, refusal of foreign IDs and explicit DELETE semantics.
- Transfer control from setup to execution on explicit submission.
  Disarm the setup timer for that execution even before the response.
  On uncertain delivery check the original ID without replaying launch.
  At the review cutoff discard the retry payload and disable retries.
  Keep the original ID for status checks even if a late 404 leaves
  delivery uncertain. A definitive rejection directs users to inspect
  again when the review has expired.
  Continue bounded recovery and handle network loss separately from
  confirmed access loss.
- Arm the browser result timer from authoritative terminal status.
  Recheck on visibility changes, history restoration and before file
  delivery. Clear protected data, actions, timers and subscriptions
  on expiry or known loss. Reject stale callbacks. Use localized guidance
  about the project or result and how to start again. Show the fixed UTC
  date on the report only. Never offer automatic recovery by replacement
  cookie or cached data.

## Portable export

All live results use schema 2. Offer HTML only for schema 2 because
the offline viewer validates that schema. Preserve JSON alone for legacy
schema 1 fixtures. Add full and partial schema 2 mock cases for parity.
Use the same validated report read and equality check for either button.
Serialize the fresh full public document, preserving its original format,
locale and values. Keep one pending action per view. Build a downloadable
Blob locally using the trusted, reproducible viewer template from
`internal/report/viewer.html` as a build input. Keep the template out of
the running page DOM. Split at exactly one data marker. Encode literal
less-than characters in JSON as Unicode escapes and concatenate the
parts without replacement-string interpolation. Preserve CSP hashes and
licenses. Never evaluate supplied text or pass it through an HTML parser.
Keep the offline build independent of online controls and check viewer
drift. This reuses the existing offline experience without serving
executable reports from the trusted origin or adding another API.

Check route, ownership failures and expiration again before delivery.
Use a filename based only on the validated ID and chosen extension.
Release Blob URLs and discard failed or stale output. Downloaded files
can contain sensitive data and remain usable after hosted removal.
Explain this in both languages. Keep download actions out of the demo
and keep local HTML limited to its existing offline JSON action.
