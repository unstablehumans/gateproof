# Design

## Context

The [shell](../../../../web/src/app/App.tsx) uses hash routing. Home lists
verdicts and Online Assessment has an empty state. The W05a
[report route](../../../../web/src/report/ReportRoute.tsx) reads a session,
status and possibly a report through W03. W04 serves HTTP and SSE only
on loopback. Its fixtures use Node filesystem and crypto APIs.
The existing `pnpm preview` serves the production artifact under W04's
exclusion rules. Keep that command and meaning intact.

## Goals / Non-Goals

Make every implemented view reproducible on a static project site while
keeping one rendering path. Give reviewers direct access to transient
states. Leave product navigation, backend access, scoring and the future
W06 Demo Report under their existing owners. No new runtime dependency
or general browser API simulator is needed.

## Decisions

### D1. Compose a separate application entry

Use a dedicated HTML and React entry under `web/preview/`, a separate
Vite config and a clean sibling output `web/dist-preview/`. Document a
distinct build command and static serving instructions. Generate URLs
relative to the project root using a relative asset base and hash routes.
Serve tests at `/gateproof/` without rewrites. Disable public directory
copying in this build. Bundle all styles, icons and messages locally.

Have both entries compose the same shell, preference provider, routes
and report components. Supply a small optional area for secondary controls
inside the existing providers and outside primary navigation. Keep the
skip link first. Use W02 tokens, spacing, focus cues and shared controls
for a compact persistent synthetic-data notice and labeled case picker.
Bundle its messages solely in the preview entry. Switching a preference
preserves the case, focus and results. Default to the existing Home.
No separate gallery of screen replicas to keep in sync.

### D2. Drive the real report route locally

Pass a request function through the shared composition to the W05a
loader. Production supplies the current network implementation. Only the
preview entry selects an in-memory implementation. Preserve abort, load
invalidation, expiry and W03 `createApi` validation. Avoid monkey-patching
fetch or installing a worker that might intercept other pages. Never
fall back to the network. Restrict the preview document to local static
assets and deny connections with a preview-only content security policy.
Tests also watch attempted requests and policy violations.

Use a small typed list of cases with stable keys, EN/RU labels, destinations
and synthetic responses. Give report cases distinct, fixed synthetic UUIDs
and use the existing `#/assessment/:id/report` path. Derive selection from
the current hash so reload, history and direct links agree. Unknown valid
IDs show missing locally. Malformed routes follow the shell fallback.
Never accept a service URL, payload or arbitrary input in a link.

Serve only expected session, snapshot and conditional report reads as
in-memory responses. Reject unexpected operations locally. Hold loading
until navigation aborts it. Anchor the simulated deadline once per case
entry, with the same instant in session and snapshot. Use a deterministic
access-loss response for the expired state. Reset by leaving or reselecting
a case. Keep only the existing theme and language preferences in storage.

### D3. Cover views and keep fixtures current

Use the synthetic [report examples](../../../../api/examples/reports.json)
and W04 cases as inputs. Select only reviewed example responses at build
time and validate them against W03. Where useful, generate a sample with
the existing W04 fixture builder at build time. Never ship the Node mock,
raw example directories or input files. Keep supplied metrics, target
languages, identifiers and provisional fields unchanged. No client scoring.

| Surface | Cases to make reachable |
| --- | --- |
| Shell | Home verdict key, empty Online Assessment, unsupported location fallback |
| Report read | Held loading, pending, expired, missing, safe read failure |
| No document | Failed baseline, failed run, timeout and cancellation without retained results |
| Retained results | Completed with incomplete detection and a miss, complete report, partial cancellation with unavailable rates and zero coverage |
| Overview variants | Failed baseline with a document, absent and empty summaries, no escapes, unresolved escape, separate incomplete warning, empty baseline, multiple categories and long technical values |

Combine compatible variants. Exercise alternate paths to the same visible
state, such as a 409 and a pending snapshot, in tests. No new UI for
mock-only operations. To extend coverage, add the real view to the shared
routes, register a case with translations and data, then add its expected
visible outcome to browser tests. Compare cases against the shared route
inventory and an independently maintained state checklist. Test that
missing coverage, duplicate keys and contract drift fail verification.

### D4. Protect production in both build orders

Keep the normal Vite entry independent of all preview imports. A runtime
toggle would ship code that a URL, storage value or environment variable
could activate. Extend the [production guard](../../../../web/scripts/production.ts)
to reject preview modules, emitted chunks, assets, worker files and
distinctive strings alongside the W04 checks. Restrict Tailwind scanning
so preview-only utility classes cannot affect production CSS. Keep generated
output out of source discovery, linting and Git. Include the preview source
in formatting, strict typing and tests. Verify both build orders and inject
contamination, including copied public assets and alternate Vite modes.
Production must still enforce W05a session access on synthetic links.

### D5. Publish the exact tested output

Keep [Web CI](../../../../.github/workflows/web-ci.yml) checks and extend
PR verification to the preview and workflow changes without deployment
rights. A dedicated Pages workflow listens to every push to main with no
path filter. Reuse pinned Web tooling and frozen dependencies. Verify
contracts, both builds, isolation and browser checks before uploading
only the tested preview directory. Include the source commit in the
preview artifact for verification. No source maps, credentials or other
workspace files. Use checkout without persisted credentials.

Use a workflow-level [concurrency queue](https://docs.github.com/en/actions/how-tos/write-workflows/choose-when-workflows-run/control-workflow-concurrency)
with `queue: max` and no cancellation of running work. Serialize publication
and its live check. Before publishing, compare the candidate commit with
the last successful Pages deployment. Allow the first deployment, the
same revision for retries and descendants. Block older or unrelated
commits and fail closed on lookup errors. This lets a queued merge publish
while a subsequent merge waits. Surface queue limits or failures for recovery.
Use the [Pages artifact workflow](https://docs.github.com/en/pages/getting-started-with-github-pages/using-custom-workflows-with-github-pages)
and restrict `pages: write` and `id-token: write` to a dependent deploy job
in the protected `github-pages` environment on main. That job runs no
project code. Use read-only access for build and smoke checks.

After deployment use the returned `page_url` in a fresh Playwright context
without network stubs. Retry briefly for CDN propagation. Check the revision,
root, assets, navigation, a direct report reload, both preferences and absence
of API traffic. Fail visibly on stale or broken content. Record the URL,
SHA and run in the implementation PR after merge.

## Risks / Trade-offs

- A public site can be mistaken for a live assessment. Keep the notice
  visible in every state and avoid real inputs, credentials and execution.
- Tests cannot judge visual quality alone. Inspect Playwright screenshots
  and obtain independent agent review before finishing implementation.
- Pages setup is a one-time repository setting. Verify the destination
  and configure Actions publishing before the implementation merge.
  Failed pre-deploy checks leave the
  previous site intact. A failed live check may leave a broken site public.
  Revert the offending change on main through review, publish the corrected
  revision and recheck the real URL. Unpublish if exposure requires it.
