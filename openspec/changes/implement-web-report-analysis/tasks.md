# Tasks

Start only in a separate implementation PR after planning approval and
merge. Reread W05b, W05a and W-P. Check W03 against the current shared
report and flag differences for the owners. Keep Phase 2 unchanged.
For each behavior run a failing test first, make the smallest passing
change and rerun affected checks. Use synthetic data only.

## 1. Scenario and gate presentation

- [x] 1.1 Test and render the scenario table in the W05a document view. Verify order, duplicate IDs, versions, EN/RU descriptions, categories, severities, all nine verdicts and true, false and absent incomplete flags. Scope existing overview assertions to their original regions.
- [x] 1.2 Unit test column order and per-row gate lookup with reordered, sparse, repeated and case-sensitive names, identical executables and baseline-only gates. Verify duplicate scenario IDs never share cells.
- [x] 1.3 Render the matrix with W02 cues and separate scenario and gate verdicts. Verify the W04 mixed result and distinguish missing runs, missing verdicts and duplicate names even with misleading exit codes, findings, errors and blocking flags.
- [x] 1.4 Test retained partial reports, empty scenarios and no gates. Verify no analysis for failed baseline with or without a document, unavailable, pending, expired, malformed and failed reads.
- [x] 1.5 Verify named tables, header associations, localized labels, wrapping and non-color cues in both themes. Update the report walkthrough in `web/README.md` and check its cell explanations against W03 and W04.

## 2. Shared filtering and access

- [x] 2.1 Unit test and implement exact status, category, severity and gate matching individually and together. Cover missing summaries, gate presence without a verdict, duplicate names, stable options, column selection and source order.
- [x] 2.2 Connect both views to one set of controls. Test matching and total row counts, zero matches, reset, disabled gate selection without gates and unchanged overview metrics, warnings and escapes.
- [x] 2.3 Test keyboard operation, feedback announcements, focus and in-place locale and theme changes. Verify selected values survive preference changes without additional requests.
- [x] 2.4 Exercise expiry, 401, navigation, replacement, late reads and page restoration with active filters. Check literal hostile strings and synthetic markers against DOM, requests, history, storage, console and error surfaces.
- [x] 2.5 Extend the W04 Playwright walkthrough and contributor notes. Verify DETECTED with unit TIMEOUT, reset, session isolation and retained partial results using controlled responses for timing-sensitive cases.

## 3. UI Preview and publication checks

- [x] 3.1 Add failing inventory and browser expectations first. Extend the bilingual case list with sparse and ambiguous runs, a wide matrix, no gates and no scenarios. Validate W03 responses, stable published IDs, unique destinations and missing-case detection.
- [x] 3.2 Exercise the built preview under `/gateproof/` without API interception. Check every case, filter combinations, no matches, reset, switching, direct reload, Back/Forward, preferences and static-only requests. Locate the picker by accessible name.
- [x] 3.3 Update `web/e2e/verify.ts` to check the matrix and filter recovery after reload. Test working, stale and broken builds locally, preserving revision, asset, navigation and network checks.
- [x] 3.4 Verify production isolation in both build orders, including preview-only fixture markers and access denial for a sample link without authorization. Confirm the W04 mock stays opt-in and local.
- [x] 3.5 Update `web/README.md` with bilingual preview examples, case inventory and review steps. Reproduce the documented filter and reset flow on the built preview.

## 4. Required before completing implementation

- [x] 4.1 Run Playwright on the application and preview in EN/RU × dark/light × 320/1280 CSS pixels. Check axe, focus, keyboard use, rendered contrast, associations, overflow and overlap with long labels and many gates.
- [ ] 4.2 Visually inspect actual Playwright screenshots across that matrix. Inspect mixed, partial, sparse, filtered, no-match, empty, failed baseline and access-loss states. Fix defects, repeat affected inspections and attach representative evidence to the implementation PR.
- [ ] 4.3 Obtain an independent review by another agent of the implementation diff and tests against both deltas, W03 semantics, W05a access and preview isolation. Resolve findings, repeat affected checks and visual inspection after UI changes, and record review results and limitations in the implementation PR.
- [ ] 4.4 Run frozen Web install, `pnpm api:check`, `pnpm check`, `pnpm typecheck`, `pnpm test`, both builds and `pnpm test:e2e`. Check the preview artifact against the commit, strict OpenSpec validation, Gitleaks, whitespace, CI and unchanged shared contracts and Phase 2 scope.

## 5. After implementation merge

- [ ] 5.1 Confirm the existing Pages workflow published the tested main revision. Verify its public URL in a fresh Playwright browser, including direct report reload, filtering, reset, both languages and themes and static-only traffic. Record the URL, SHA and outcome on the implementation PR.
