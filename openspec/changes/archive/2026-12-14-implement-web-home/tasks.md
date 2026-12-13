# Tasks

Start implementation only after approval and merge of this planning PR.
Reread the approved change, current roadmap, W02, W03, W05a–W05c,
W07a and Preview requirements. Confirm shared file ownership with the
coordinator and Track B. For each behavior run a failing test first,
implement the smallest passing change and repeat affected checks. Record
red and green results. Use only fictional data.

## 1. Home and navigation

- [x] 1.1 Test and implement the localized purpose, problem, baseline-first method and limitations. Preserve the GateProof title, main H1, three verdicts, non-color cues and existing shell.
- [x] 1.2 Verify the two distinct keyboard actions and exactly two primary destinations. Link to the unchanged empty Online Assessment entry without prefilled input, session or inspection. Confirm explicit setup remains functional.
- [x] 1.3 Test and register the static demo route, current Online Assessment indicator, clear demo heading and explanation, direct reload, Back, Forward, skip target, focus and unknown-path recovery without input echo.

## 2. Public example and shared report views

- [x] 2.1 Test the independent product document against the W03 report schema and expected example facts. Author the fictional scope, baseline, scenarios, localized descriptions and recommendations, gate facts, evidence, counts, rates, summaries and completeness without client evaluation.
- [x] 2.2 Cover the protected header, snapshot states, deadline, download and feedback before sharing report presentation. Render the demo with a distinct public header and no deadline, download or report-access link.
- [x] 2.3 Exercise the shared matrix, table and all four filters, no matches and reset. Verify whole-report summaries, DETECTED alongside TIMEOUT, incomplete flags, MISSED and attributed evidence under a gate filter. Keep a visible demo label in expanded details.
- [x] 2.4 Test EN/RU content, accessible names, theme changes and canonical values in both views. Preserve focus, filters, open details and demo identification across preference changes.

## 3. Access boundaries

- [x] 3.1 Verify Home and demo with only static assets. Check direct and repeated visits, query and storage injection, locale fallback and unavailable storage. Assert no API, event stream, external request, session change, payload logging or persistence beyond preferences.
- [x] 3.2 Check malformed routes and protected links with ordinary, example and Preview IDs. Verify 401, 404, expiry and failed reads never show the demo. Retain the successful authorized JSON flow and W04 tests.
- [x] 3.3 Test navigation to the demo during delayed reads and downloads, including success before React commits the new route. Suppress stale data, errors and files. Verify independent filters and fresh protected access on return, including history restoration.

## 4. Preview and walkthrough in the implementation PR

- [x] 4.1 Add failing inventory and browser checks, then register the bilingual demo route using the product component. Preserve Home, the verdict key, existing case order and links. Verify selectors, navigation, direct reload and both the demo and Preview notices.
- [x] 4.2 Exercise the static Pages build with no stubs. Test filters, details, no matches, reset and switching between demo and simulated reports. Verify static-only traffic and preference-only storage.
- [x] 4.3 Build production and Preview in both orders. Verify the public example works in production without mock or Preview modules, data, controls or activation paths. Keep the existing guard, loopback restrictions and deployment workflow.
- [x] 4.4 Update and reproduce the bilingual Web README steps for Home, assessment entry and demo inspection, including the distinction from session-bound report access.

## 5. Before implementation completion

- [x] 5.1 Run Playwright on application and Preview at 320 and 1280 CSS pixels in EN/RU and both themes. Check keyboard operation, skip link, focus, accessible names, axe, contrast, overflow, wrapping and overlap.
- [x] 5.2 Open and visually inspect actual screenshots across the matrix, including Home actions, direct demo entry, filtered, expanded and no-match states. Fix defects, reinspect and attach representative evidence to the implementation PR.
- [x] 5.3 Obtain independent review from another agent who did not implement W06. Check content accuracy, scope, shared presentation, session isolation and production output. Address findings with tests, rerun affected checks and visual inspection and record the second review and limitations.
- [x] 5.4 Check compatibility with current main and Track B. Run the frozen Web install, API check, lint, typecheck, unit and integration tests, production and Preview builds, E2E and revision-specific artifact verification. Check strict OpenSpec, Gitleaks, whitespace, scope and CI.

## 6. After implementation merge

- [ ] 6.1 Confirm the deployed SHA and URL from the existing Pages workflow. In fresh Playwright, verify published Home, both actions, direct demo reload, identification, filtering, evidence and static-only requests. Record the SHA, URL and outcome on the implementation PR. Await explicit user approval for archive.

The user explicitly waived live GitHub Pages verification for W06 and authorized archival without it. Task 6.1 was skipped and remains unchecked.
