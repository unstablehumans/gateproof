# Tasks

Start implementation in a separate PR only after planning approval and
merge. Reread W-P and the current Web specs. For each behavior, write and
run a failing test first, implement the smallest passing change and rerun
the affected checks. Use synthetic data only.

## 1. Separate build and production boundary

- [ ] 1.1 Test static startup under a project subpath. Add an explicit preview entry, build command and isolated output with local assets. Cover clean builds in both orders and root-hosted production.
- [ ] 1.2 Extend negative production tests and guards for direct and lazy imports, preview messages, fixture markers, workers, copied files and preview-only CSS. Check alternate modes and environment, URL and storage attempts.
- [ ] 1.3 Include preview sources in type, lint and unit checks. Exclude generated output from source scans and Git. Verify ordinary development, W04 loopback and production preview still behave as specified.

## 2. Cases and interaction

- [ ] 2.1 Inventory shared routes and W05a visible states. Test unique stable keys, distinct report IDs, valid destinations, bilingual labels and missing-case detection.
- [ ] 2.2 Prepare reviewed synthetic responses. Validate schemas, operation and error pairings, IDs, deadlines and terminal states. Test invalid variants and retain provisional fields without recomputation.
- [ ] 2.3 Supply local reads through the existing W03 client in the shared report flow. Cover aborts, held loading, pending, expired, missing, safe failures, unknown requests, late reads and case reset.
- [ ] 2.4 Reuse the shell, W02 controls and preferences. Add the localized notice and case selection only to the preview. Test navigation, history, refresh, malformed links, focus and unavailable preference storage.
- [ ] 2.5 Verify completed, incomplete, sparse and cancelled reports, category and escape variants, baseline failure with and without a document, and unavailable FAILED, TIMEOUT and CANCELLED results.
- [ ] 2.6 Check that production still performs authorized reads and denies access without a session. Verify no preview code path or data can be activated there.

## 3. Browser checks and documentation

- [ ] 3.1 Serve only the built preview at /gateproof/ in Playwright. Exercise every case with independent visible expectations, direct links, reload and Back/Forward without intercepting API calls to supply data.
- [ ] 3.2 Test EN/RU × light/dark × 320/1280 CSS pixels. Check keyboard navigation, skip link, focus, axe, contrast, status cues, wrapping, overlap and overflow.
- [ ] 3.3 Fail on unexpected network attempts, policy violations, broken assets, page errors, workers or sensitive markers in storage, cookies, logs or URLs. Exercise hostile labels and unknown inputs.
- [ ] 3.4 Document local build and serving, production isolation, the case inventory and adding a case in web/README.md. Rehearse the extension steps and verify a deliberately missing case fails.

## 4. Delivery and implementation review

- [ ] 4.1 Add read-only PR checks for preview changes. Test workflow triggers and permissions including a docs-only push to main, fork PR, failed check, queued pushes and stale rerun.
- [ ] 4.2 Build and verify on every main push. Check the upload contains only tested static output with the commit identifier. Restrict Pages and OIDC writes to the dependent main deployment job.
- [ ] 4.3 Test a bounded live browser check against successful, stale and broken static sites. Wire it to the deployment URL and revision. Document Pages setup, verification, failure handling and rollback.
- [ ] 4.4 Run frozen install, API checks, formatting/lint, typecheck, unit tests, both builds, Playwright, strict OpenSpec validation, Gitleaks and whitespace checks. Confirm scope and unchanged Go CI and contracts.
- [ ] 4.5 Visually inspect real Playwright screenshots across the matrix and all screens, including loading, partial results, failures and access loss. Fix issues and repeat inspection. Attach representative evidence to the implementation PR.
- [ ] 4.6 Obtain independent review by another agent of the implementation, tests, production boundary and workflow permissions before completion. Resolve findings, repeat affected checks and visual inspection, and record results in the implementation PR.
- [ ] 4.7 Before implementation merge, verify the Pages destination, configure GitHub Actions as the publishing source and restrict the deployment environment to main. Preserve any unrelated site and flag a destination conflict.

## 5. After implementation merge

- [ ] 5.1 Confirm GitHub Actions is the Pages source, the deployment environment permits only main and the merge triggered a successful publish. Record the deployment URL and SHA.
- [ ] 5.2 Verify the live URL in a fresh Playwright browser, including revision, navigation, direct report reload, EN/RU, both themes, assets and network isolation. Record evidence on the implementation PR. Keep this task open until the real site passes.
