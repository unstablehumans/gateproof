# Design

## Context and goals

The [audit](audit.md) traces the journeys to the tests on `9ecd475`.
The goal is to make actions, failures and recovery visible in each spec
while removing repeated mechanics. Preserve all existing outcomes, device
combinations, keyboard paths, raw data checks and evidence. No application
changes, test-specific endpoint, alternate UI, deployment or new framework.

## Decisions

### Organize by journey and keep transport explicit

Keep the two test directories, their separate configurations and current
commands. Use small TypeScript objects with a Playwright Page or scoped
Locator. Share neutral code under `web/e2e` in non-spec modules already
covered by TypeScript and Biome. Import these modules directly from live
where useful, as with layout today. Keep mock data and interceptors out of
that dependency path. Do not introduce another package or barrel importing
all environments.

| Responsibility | Boundary |
| --- | --- |
| Journey specs | Arrange prerequisites, perform the meaningful actions, state the expected UI, network and file results. Keep a single-use interaction inline. |
| Page objects | Assessment opens setup and coordinates inspection, execution exposes status and cancellation, report opens a given route and exposes analysis. Keep local import and standalone file navigation distinct from hosted access. |
| Component objects | Scope shared preference, project, YAML, selection, consent, filter, evidence and download controls to their owners where reused. Expose semantic controls for direct focus, order, enabled-state and keyboard checks. |
| Test fixtures | Supply objects lazily for this page and manage extra contexts, mock ownership, observers and temporary resources. Starting a session, seeding preferences or submitting a review implicitly would invalidate several journeys. |
| Test data and assertions | Read canonical examples, create fresh variants, check contract replies, capture files and reuse equivalent layout, contrast and privacy checks. Keep scenario-specific expectations at the call site. |

For example, a queue refusal case opens the inspected project, selects a
target, uploads the file and chooses the override. The spec records the
review, acknowledges the warning and launches. It checks the refusal,
request count and absence of a stream before pressing Retry. It then
compares both requests with the independent expected review and observes
progress. A helper that launches and waits for success could hide the very
failure this case exercises.

Prefer role and accessible name within the relevant region. Make localized
expectations explicit where copy matters. Use structural selectors for
hidden file inputs, geometry and intentional DOM contracts. Keep Tab, Space,
Enter, arrow traversal and actual dialogs in tests that depend on them.
Avoid a base page class, generic click wrappers, automatic translation from
product dictionaries and a universal report object with mode flags.

### Isolate resources by lifetime

- Preserve the fresh default page/context. Register mock ownership before
  navigation and observe successful bootstrap per context, including
  foreign browsers. Use the owning context's request client and the fixed
  mock origin for teardown even after navigation. Cookies span ports.
  Never infer ownership from the final page URL or create a session for
  cleanup. Track explicit revocation and reacquisition. Require a checked
  204 for an active owner and preserve existing post-revocation checks.
  An unexplained 401, 403 or 503 must fail the test.
- Release deferred routes even on assertion failure. Remove only owned
  handlers, settle outstanding work, detach observers and close additional
  contexts in failure-safe teardown. Keep the original failure and report
  cleanup errors. Output belongs under each test's output path. Share no
  mutable report, session, cookie jar, clock or path between cases.
- Keep production entry's asset allowlist and HTML fallback detection
  local to strict startup. Distinguish production tests with scoped API
  replies from untouched preview, real mock HTTP/SSE, offline files and
  live. Retain the mock client's native EventSource and the real accepted
  launch with a lost response. Synthetic states supplement those checks.
  Live remains opt-in, one worker, guarded loopback origins, real Go
  service and runner, pinned sources and approved gate. Preserve expiry,
  revocation, synthetic credential checks and offline CLI replay.
- Arm event waits before actions. Match method, origin and path, bind
  to the correct ID and assert counts. Synchronize races by holding and
  releasing a particular response or observing a UI transition. Use
  bounded web-first assertions. No sleeps, blanket network-idle waits,
  automatic retries, forced interactions or widened timeouts.

### Share only equivalent data and checks

Split typed reply construction from the existing evidence helper. Validate
normal Session, Snapshot, Report and error bodies with the existing schemas.
Make intentionally malformed responses explicit. Scope one-shot overrides
above the normal handlers and dispose previous registrations when changing
reports. Keep independent expected values, complete file comparisons and
raw JSON precision. Do not parse and reserialize inputs intended to test
duplicate keys, exact numbers, line endings or invalid bytes.

Use a shared enumeration of width, locale and theme for independent
matrix cases. Keep descriptive case names and screen-specific heights.
Preserve permutations inside a single open document where switching
preferences or retaining focus is itself the assertion. Preserve axe,
geometry, text and control contrast, outer focus checks and the deliberately
broken focus example. Keep separate download expectations for JSON bytes,
parsed values, embedded HTML content, file names and live authorization.

### Schedule only independent work

Fix resource leaks first. Compare file-level scheduling with parallel
groups for independent matrix cases and separate long-running SSE journeys.
Leave sequential transitions within a journey intact. Keep a conservative
worker bound below the session cap accounting for foreign contexts. Verify
on one worker and under contention. Avoid sharding, replicated servers,
shared logins and skipping browser steps. Use the [measurement protocol](audit.md#measurement-protocol)
to select the simplest stable improvement. Retain current scheduling if
the gain is within run-to-run noise or isolation regresses. Document the
result even if the expanded suite takes longer.

### Visual regression decision

Keep the same-run comparison of the hosted and standalone analysis, all
automated accessibility checks and actual screenshot review. Defer a
committed cross-run pixel gate. The [image comparison](audit.md#visual-evidence)
identifies candidates for a separate decision on a reproducible Linux
renderer, fonts, timezone, deterministic inputs, diff review and baseline
ownership. A broad tolerance or masks over protected data could hide real
breakage.

## Risks and rollout

Migrate one journey at a time with a before/after map of assertions and
evidence. Run that journey alone and alongside its neighbors. Test new
fixture behavior with failing probes first. For product paths already
working, verify the check catches a controlled adverse response before
restoring the expected flow. If the product violates its specification,
report the discrepancy separately and keep it visible. Do not fix the
product or relax the check here. Each migration and the scheduling change
can be reverted independently. No data migration is required.
