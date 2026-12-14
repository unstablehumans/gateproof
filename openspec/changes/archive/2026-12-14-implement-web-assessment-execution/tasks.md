# W08 implementation plan

Wait for approval and merge of this planning PR. Start a separate branch
from fresh `origin/main`. Read [design](design.md) and the deltas for
[execution](specs/web-assessment-execution/spec.md),
[validation](specs/web-configuration-editor/spec.md) and
[review](specs/web-scenario-selection/spec.md). Confirm shared file
ownership with the Web lead before editing.

For each behavior write a failing test, verify the expected failure, make
the smallest implementation change and rerun to green. Work in `web/`
with the pinned tools, locked dependencies and synthetic data only.
Run focused Vitest suites and rebuild before focused Playwright runs.
Add both translations with each visible change.

## 1. Launch from a confirmed review

- [x] 1.1 Test and add the native warning, initially unchecked consent and separate action in `src/setup/`. Verify trusted host and project guidance, account access, no isolation and draft disposal. Cover discovery, incomplete and conflicting review, setup busy, repeated validation, edits and reversions.
- [x] 1.2 Test the handoff from `ReviewedSetup.binding` for repository and explicit YAML, CRLF and final newline, inherited and overridden selection. Assert exact SHA, target, ID, version and acknowledgment, no ref, revalidation or incidental launch.
- [x] 1.3 Add the execution location to `src/app/` and one in-memory launch attempt. Verify repeated activation, StrictMode, delayed responses, refresh during submission and navigation cannot replay a POST. Preserve two destinations, static setup, Home, demo and protected report behavior.
- [x] 1.4 Test accepted and replayed snapshots, QUEUE_FULL, SERVICE_UNAVAILABLE, STALE_SETUP, policy, missing binding, bad input and every invalid launch code. Verify specific feedback, exact explicit retries only where allowed and fresh setup after rejection.
- [x] 1.5 Test lost, stalled and malformed responses with status recovery, including found, 404 before acceptance and temporary failure. Verify identical explicit replay, no extra run and disposal of the payload on success, expiry or departure.

## 2. Execution screen and live recovery

- [x] 2.1 Test and implement authorized route entry in `src/execution/`. Cover malformed ID without requests, current session then status, foreign and missing runs, invalid identity or expiry, inconsistent counts and report availability. Never bootstrap on recovery.
- [x] 2.2 Show ID, deadline, all active states, counts, zero total and optional current work. Verify empty and populated baseline, independent success, blocking, exit and timeout facts, BASELINE_FAILED without scenarios and no detection inference.
- [x] 2.3 Test empty, bounded and truncated masked tails with levels, 100 entries, 512-character limits and invalid multiline data. Verify literal labels and no duplicate or stale log entries after replacement.
- [x] 2.4 Connect the existing stream helpers. Test replay across subscription, duplicate events, all event kinds, bursts during a slow read, status ahead of delivery and terminal confirmation. Verify one subscription and bounded concurrent reads.
- [x] 2.5 Test disconnect, reset, gap, malformed frame, wrong event or assessment ID, stale reads, stalled requests and repeated failures. Verify closure before status, correct resume cursor, finite recovery and manual retry. Test status stuck at 8 after event 9 and a second disconnect without progress followed by 401 or 404. Require cleanup without a read or subscription loop.

## 3. Cancellation, reports and session boundaries

- [x] 3.1 Test single pending cancellation, active acknowledgment, progress through confirmation, already terminal response and completion during FINALIZING. Cover cancellation racing a status read, refusal, lost response, recheck and explicit retry.
- [x] 3.2 Test COMPLETED, BASELINE_FAILED, FAILED, TIMEOUT and CANCELLED with final report availability. Link available full and partial results to the existing protected Report. Verify pending and unavailable cases, retained baseline, authorized download and no premature report reads.
- [x] 3.3 Test fixed deadline during launch, streaming, recovery, cancellation and terminal display including hidden tabs. Exercise current 401 and 404 at headers with unreadable or stalled bodies, explicit session end and no implicit bootstrap. Clear protected data and release resources.
- [x] 3.4 Test route changes, Back, pagehide and persisted pageshow, skip link, delayed callbacks and superseded 401s. Verify no cached display, duplicate subscription, stale request, leaked timer or cancellation on departure.
- [x] 3.5 Check hostile labels, errors and synthetic private markers in DOM, network, URLs, history state, storage and console. Verify only the intended setup and launch bodies carry input, no interpreted markup, and no credentials, raw output or exceptions in feedback.

## 4. Browser verification and review

- [x] 4.1 Add product Playwright coverage in `e2e/execution.spec.ts` from inspection and review through launch, native SSE, refresh, Report and JSON. Cover two sessions, cancellation, terminal failures, lost response, access loss and recovery using W04 and controlled exchanges for races.
- [x] 4.2 Update `web/README.md` in EN/RU to replace console-only launch and report instructions. Exercise the walkthrough with `pnpm dev:mock` on loopback including repository and explicit input, baseline failure, logs, partial results, refused launch and expiry.
- [x] 4.3 Verify keyboard operation, accessible feedback, focus after actions and during updates, axe, 4.5:1 text and 3:1 control and focus contrast. Switch language and theme without new requests or lost state. Check long values, wrapping, overlap and overflow.
- [x] 4.4 Capture and open actual Playwright screenshots for EN/RU × dark/light × 320/1280 CSS pixels. Inspect warning, progress, baseline, logs, recovery, cancellation, expiry and report transition. Fix and reinspect defects and include representative evidence in the implementation PR.
- [x] 4.5 Run [Web CI checks](../../../../web/README.md#verification) from a frozen install. Verify `pnpm api:check`, `pnpm check`, `pnpm typecheck`, `pnpm test`, `pnpm build` and `pnpm test:e2e` with production preview and mock API. Confirm production excludes the mock.
- [x] 4.6 Obtain independent review from a subagent who did not implement W08. Check launch identity, recovery and cancellation races, privacy, access boundaries, accessibility and visuals. Fix findings, repeat affected checks and record the recheck.
- [x] 4.7 Verify strict OpenSpec validation, whitespace, pinned Gitleaks and PR CI. Check the diff leaves Phase 2, API, mock, deployment and approved requirements untouched. List any design amendments explicitly for review.

Archive only after implementation merge and explicit user approval.
