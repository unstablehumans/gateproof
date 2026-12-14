# W07c implementation plan

Start a separate implementation PR only after approval and merge of this
plan. Reread [design](design.md) and both deltas for
[selection](specs/web-scenario-selection/spec.md) and
[validation](specs/web-configuration-editor/spec.md). Confirm shared
file ownership with the Web lead. Use synthetic data only.

For each behavior below, write the failing test first, run it to verify
the intended failure, implement the smallest change and rerun to green.
From `web/`, use `pnpm exec vitest run src/setup` and, after rebuilding,
`pnpm exec playwright test e2e/selection.spec.ts`. Add EN/RU messages
together in `src/shared/i18n/messages.ts`. Keep tests with the product.

## 1. Catalog

- [x] 1.1 Test and add explicit loading in `src/setup/Configuration.tsx` and `useConfiguration.ts`. In `Selection.test.tsx` verify one session-bound GET to `/api/v1/scenarios` with no project input, no automatic requests and no duplicate while pending.
- [x] 1.2 Test and render grouped scenarios in `src/setup/Selection.tsx`. Cover version, metadata, optional entries, CWE present and absent, localized description and applicability, new language IDs and multiple categories without client eligibility decisions.
- [x] 1.3 Test and handle 503, transport errors, malformed and empty catalogs, repeated profiles, categories and IDs and missing category references. Verify manual recovery and unchanged editor and default validation.
- [x] 1.4 Start `web/e2e/selection.spec.ts` with keyboard access to the W04 catalog, held loading, recovery and no extra calls. Document and exercise opening the catalog in the EN/RU loopback walkthrough in `web/README.md`.

## 2. Selection and validation

- [x] 2.1 In `selectionDraft.test.ts` test the draft conversion in `selectionDraft.ts` against the v1 Selection schema. Verify omission on inheritance, profile-only overrides, unique ordered lists, overlapping filters, removal of empty fields and incomplete custom input.
- [x] 2.2 Test and connect advertised profiles and independent category and ID inclusion and exclusion controls. Verify keyboard labels, filter retention on profile switch, full reset, visible overrides after a source or target change and no YAML edits or automatic validation.
- [x] 2.3 Extend `Configuration.test.tsx` and validation to assert exact repository and explicit request bodies with and without overrides. Preserve uploaded CRLF and final newline, full SHA and optional target. Omit ref, inactive data and catalog version. Verify one request per validation.
- [x] 2.4 Block empty and exclusion-only custom submissions with linked correction guidance. Test adding either kind of inclusion and recovery from INVALID_SELECTION with and without diagnostics. Verify no hidden fallback, stale success or automatic retry.
- [x] 2.5 Exercise W04 in Playwright and document in EN/RU how to include REL and REL-001, exclude REL-002, reject exclusion of all REL, correct the choice and restore file settings. Verify each request and the returned IDs.

## 3. Effective review and invalidation

- [x] 3.1 Test and display the pinned SHA, source, confirmed target identity, returned profile and filters, version, scenario count and ordered IDs, gate names and exact effective limits in `src/setup/Review.tsx`. Verify inherited nonstandard settings and service values distinct from client assumptions.
- [x] 3.2 Test target discovery with and without a server-resolved target and ID, missing, duplicate, changed and unsupported targets, and responses lacking gates, scenarios or an ID. Verify explicit revalidation and W07b recovery without readiness claims.
- [x] 3.3 Test the in-memory binding for a confirmed, complete review. Verify exact submitted setup, catalog version and private prospective ID stay together only for that review. Check no ID in the UI and no launch, status, events or report requests.
- [x] 3.4 Test mismatched versions and unknown profile, category, filter ID or effective ID in both loading orders. Verify blocked obsolete choices, failed reload, explicit reset, successful reload and fresh validation.
- [x] 3.5 Test and reject changed override profiles or filter membership, duplicate gate names and duplicate effective IDs without retaining a binding. Accept reordered filters and absent empty lists. Check inheritance uses the returned selection.
- [x] 3.6 Test immediate invalidation on draft changes, reverted edits, file or template replacement, target changes, revalidation and rejection. Exercise delayed catalog, validation, file and template responses including late 401. Verify no stale binding, overwritten draft or lost current feedback.
- [x] 3.7 Test current 401 with malformed, stalled or unreadable bodies, fixed expiry and hidden tabs. Verify complete clearing without bootstrap or replay. Test STALE_SETUP, Git edits, reinspection, departure, page hide, reload and history restoration separately from preference changes and skip navigation.
- [x] 3.8 Test hostile labels and synthetic sensitive markers across DOM, requests, errors, console, logs, URLs, history and storage. Verify literal rendering and no disclosure beyond intended editor and request fields.
- [x] 3.9 Extend Playwright and the EN/RU walkthrough for repository and `mock/explicit.yaml` reviews (10.5 seconds and 4096 bytes for the file), template without gates, discovery, invalidation and recovery. Use schema-checked test responses for cases outside W04.

## 4. Integration and independent review

- [x] 4.1 Run the [Web checks](../../../../web/README.md#verification) from a frozen install with pinned tools. Verify `pnpm api:check`, `pnpm check`, `pnpm typecheck`, `pnpm test`, `pnpm build` and `pnpm test:e2e` pass against production preview and the loopback mock. Check production exclusion of mock code and regressions in Home, setup and reports.
- [x] 4.2 Follow the walkthrough with `pnpm dev:mock`. Verify EN/RU × dark/light × 320/1280 CSS pixels in Playwright including keyboard flow, focus, axe, 4.5:1 text and 3:1 control and focus contrast, long values, overlap and overflow.
- [x] 4.3 Open and inspect actual screenshots from the matrix covering catalog, profiles, filters, pending, discovery, incomplete and confirmed reviews, errors and recovery. Fix and reinspect defects and include representative evidence in the implementation PR.
- [x] 4.4 Obtain independent review from a subagent who did not implement W07c. Check request fidelity, target and catalog conflicts, session races, privacy, accessibility and W08 boundaries. Fix findings, repeat affected checks and record the recheck.
- [x] 4.5 Verify strict OpenSpec validation, whitespace, pinned Gitleaks and PR CI. Check the diff leaves Phase 2, API, mock, routing and deployment untouched. List any design amendments explicitly for review.

## Workflow follow-up

- Archive only after implementation merge and explicit user approval.
