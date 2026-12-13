# Tasks

Start only after approval and merge of this planning PR, in a separate
implementation PR. Read the W05a artifacts and recheck W03 against the
current shared model. Flag discrepancies for the contract owners. For each
behavior write a failing test first, implement the smallest passing change
and rerun the affected tests. Use only synthetic data.

## 1. Overview content

- [ ] 1.1 Test and render identity, terminal state, versions, duration, revision, target facts, profile and reported count from a validated W03 report. Cover missing facts, long values and unfamiliar language IDs.
- [ ] 1.2 Present separate baseline results from a report or terminal snapshot. Test empty, unsuccessful, timed out and nonzero successful outcomes. Verify BASELINE_FAILED with and without a document stops before scenario summaries.
- [ ] 1.3 Unit test percentage and duration formatting in EN/RU. Distinguish unavailable, zero, fractional and full rates, including nonzero placeholders for unavailable values.
- [ ] 1.4 Render all counts and five rates together with interpretation guidance. Verify completed and cancelled examples, differing category summaries, empty lists and omitted summaries without recomputation.
- [ ] 1.5 Test and display true, false and absent report completeness independently of state and rates. Exercise explicit scenario warnings inside and outside the escape list, including DETECTED with 100% coverage.
- [ ] 1.6 Render the supplied high and critical count, rate and IDs. Test MISSED and DETECTED, reordered matches, unresolved IDs, absent summaries and empty lists with zero and nonzero evaluated counts.
- [ ] 1.7 Compose the responsive overview with W02 tokens, panels, technical labels and status cues. Test bilingual labels, accessible names, keyboard use and preference changes without losing report context.

## 2. Read-only integration and security

- [ ] 2.1 Add the report location under Online Assessment. Check current navigation, skip link, focus and malformed IDs. Verify both original destinations remain static and opening a report never creates a session or run.
- [ ] 2.2 Integrate W03 session, status and conditional report reads. Test loading, available partial results, pending and unavailable snapshots, both 409 codes and failed baseline. Verify preference changes trigger no reads.
- [ ] 2.3 Display fixed expiry with time zone. Use controlled time and deferred responses to verify expiry during and after load, 401, navigation, late responses, suspended page restoration and teardown.
- [ ] 2.4 Test identical unknown and foreign ID handling, invalid documents, mismatched identities, states and deadlines, transport failure and safe localized errors. Verify stale content cannot survive a failed read.
- [ ] 2.5 Exercise markup and synthetic sensitive markers. Check literal rendering, request boundaries, storage, URLs, console output and error surfaces. Confirm production excludes mock modules and examples.

## 3. Browser checks and documentation

- [ ] 3.1 Exercise the documented W04 success run through the W03 client in Playwright. Open its report in the owning context and verify the two outcomes, category, rates and warnings. Verify isolation in another session.
- [ ] 3.2 Cover partial cancellation, baseline failure, unavailable reports and loss of access with deterministic synthetic responses. Keep production preview tests independent of the mock server.
- [ ] 3.3 Test EN/RU × dark/light × 320/1280 CSS pixels in Chromium. Check wrapping, overflow, overlap, keyboard focus, non-color cues, rendered contrast and axe results.
- [ ] 3.4 Update `web/README.md` with the report link, mock walkthrough, failure cases and provisional fields. Reproduce the steps without Go, real credentials or a backend.

## 4. Required before completing implementation

- [ ] 4.1 Run the frozen Web install, `pnpm api:check`, `pnpm check`, `pnpm typecheck`, `pnpm test`, `pnpm build` and `pnpm test:e2e`. Check strict OpenSpec validation, Gitleaks, whitespace, applicable CI and scope.
- [ ] 4.2 Visually inspect actual Playwright screenshots across the locale, theme and width matrix. Inspect completed, partial, baseline failure and access loss views. Fix defects, repeat affected checks and attach representative screenshots to the implementation PR.
- [ ] 4.3 Obtain an independent review of the implementation diff and tests by another agent against W05a and W03. Resolve findings, rerun affected checks including visual inspection after UI changes and record review results, fixes and remaining limitations in the implementation PR.
