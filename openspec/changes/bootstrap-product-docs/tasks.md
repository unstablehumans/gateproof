# Tasks

## 1. Isolate the site

- [ ] 1.1 From a clean checkout, record independent CLI and Web checks and add a failing Docs smoke test for the English and Russian static roots.
- [ ] 1.2 Set up the Docusaurus package under `docs/site/` with pinned Node and pnpm, a frozen lockfile and local ignore rules. Verify that a stale lock fails without edits.
- [ ] 1.3 Build only the current edition in both locales and verify direct loads and reloads from the static output on loopback without a backend or off-origin resources.

## 2. Pair pages and check destinations

- [ ] 2.1 Add failing unit tests for missing, orphaned, duplicate, mismatched and blank translations in both directions, including equal counts with different IDs.
- [ ] 2.2 Validate document IDs, relative routes, shared section targets, titles, bodies and site-owned UI messages before translation fallback. Report the affected locale and item.
- [ ] 2.3 Add failing integration fixtures for a duplicate route, broken local page, fragment, asset, language link and renamed README heading. Keep fixtures out of production.
- [ ] 2.4 Enforce strict build checks and verify generated destinations and linked README sections offline. Test a non-root pair and confirm failures identify the cause.
- [ ] 2.5 Add reader checks for CLI and Web under each task, the explicit `gateproof report` label, warning order and link labels. Write concise paired pages pointing to the existing run and saved-report instructions.

## 3. Verify reading and discovery

- [ ] 3.1 Add failing browser checks for current location, skip link, visible heading targets, reciprocal language changes, localized names, theme and keyboard focus recovery.
- [ ] 3.2 Implement responsive navigation, article typography and light and dark controls. Check the same topic after language changes and reloads.
- [ ] 3.3 Test Latin and Cyrillic searches, keyboard result selection, `JSON` before and after locale changes, empty results and retry, literal markup-like input, index failure, live feedback without focus loss and continued navigation before implementing search.
- [ ] 3.4 Index only published articles with Pagefind after the build. Verify localized results and errors with external requests blocked and fail tests on attempted query disclosure.

## 4. Run independent verification

- [ ] 4.1 Document prerequisites, clean installation, local development, production preview and verification commands in the site package README in English.
- [ ] 4.2 Add read-only Docs CI for site, workflow and root README changes on PRs and pushes to `main`. Run frozen install, tests, parity, production build, link and browser checks without credentials or deployment.
- [ ] 4.3 Run the documented checks from a clean checkout. Repeat CLI and Web checks with Docs dependencies and output present and confirm their files and workflows remain unchanged.
- [ ] 4.4 Inspect actual screenshots, contrast, focus and keyboard paths for EN/RU × light/dark × 320/1280 CSS pixels. Include representative evidence in the implementation PR.
- [ ] 4.5 Have independent reviewers find both tasks unaided in both languages, explain the expected outcome and trust boundary, and review translation quality and CI. Correct findings, repeat affected checks and record approvals.
