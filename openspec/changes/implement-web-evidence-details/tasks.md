# Tasks

Start implementation only after this planning PR is approved and merged.
Reread W05c, W05a–W05b, W03–W04 and the Preview requirements. Check
current shared model differences with the coordinator. Keep Phase 2 and
shared contracts unchanged. For each behavior write and run a failing
test first, implement the smallest passing change and rerun affected tests.
Use synthetic inputs throughout.

## 1. Scenario details

- [ ] 1.1 Test and add keyboard disclosures in the scenario table. Verify repeated IDs and versions, stable row numbers, focus, opening and closing, filtering out a row and resetting filters.
- [ ] 1.2 Verify details use the full selected scenario under a gate filter. Retain the matrix, overview and partial-report behavior. Test no details for baseline failure, empty results, zero matches and absent reports.
- [ ] 1.3 Test and render ordered gate facts with repeated names, absent verdicts, mixed detection and timeout, misleading exit codes, missing flags and no runs.
- [ ] 1.4 Unit test attribution for unique, missing, unknown, case-sensitive, duplicate and baseline-only names. Render each finding once with all fields, including empty strings, unknown severity and line zero.
- [ ] 1.5 Verify localized recommendations with and without evidence. Test in-place preference changes, preserved focus and selection, literal hostile values and absence of additional reads.

## 2. Authorized JSON download

- [ ] 2.1 Test document-only availability, including retained partial, empty and failed-baseline documents. Verify snapshot-only, pending, expired, missing and malformed states have no action.
- [ ] 2.2 Unit test document equality across object key ordering, array order, missing fields and changed evidence. Test the fresh typed report read, concurrent activation guard and unchanged original deadline.
- [ ] 2.3 Test and implement complete JSON handoff, safe filename and temporary URL cleanup. Check preparation failures, transport errors, 503, accessible progress and explicit retry.
- [ ] 2.4 Test 401 and 404 separately with valid bodies, malformed JSON, unexpected Content-Type and invalid error structures. Verify each current status takes precedence, clears the report and shows expired or missing respectively without retry. Ignore late denials from a previous page. Cover both 409 codes, invalid reports, mismatched IDs or states and changed data. Check no file, cached fallback or session bootstrap.
- [ ] 2.5 Simulate expiry during a delayed read, navigation, replacement, pagehide and history restoration. Assert no stale downloads, errors or data and no payloads in logs, history or application storage.
- [ ] 2.6 Extend the W04 browser flow to inspect REL-001, filter, switch language and compare a Playwright download with the full original response. Verify revoked and foreign access and retained partial results.

## 3. Preview and documentation in the implementation PR

- [ ] 3.1 Add failing inventory and browser checks for new report states. Extend synthetic cases and local report reads for unresolved evidence, long values, pending downloads, changed or denied reads and retry. Validate W03 payloads and keep published links stable.
- [ ] 3.2 Exercise the built Preview under the Pages path with no backend stubs. Inspect details and downloaded JSON, switch cases during a pending read and verify direct reload, static-only requests and preference-only persistence.
- [ ] 3.3 Verify production isolation in both build orders including new fixture markers and sample links without access. Preserve loopback-only mock behavior and existing Pages automation.
- [ ] 3.4 Update the Web walkthrough and bilingual Preview instructions. Reproduce the documented evidence, attribution, partial result, download and expiry steps.

## 4. Before implementation completion

- [ ] 4.1 Run Playwright against the application and Preview across EN/RU × dark/light × 320/1280 CSS pixels. Check keyboard operation, names, focus, axe, contrast, overflow, overlap and layout with long data.
- [ ] 4.2 Open and visually inspect the actual screenshots across that matrix, including filtered, expanded, sparse, empty, busy, failure and access-loss states. Fix defects, reinspect and attach representative evidence to the implementation PR.
- [ ] 4.3 Obtain independent review from another agent who did not implement W05c. Check the diff and tests against the delta, access rules, evidence attribution and production boundary. Resolve findings, repeat affected checks and visual inspection and record outcomes and limitations.
- [ ] 4.4 Coordinate compatibility with current main and Track B. Run the frozen Web install, API check, lint, typecheck, unit and integration tests, production and Preview builds, E2E and artifact verification. Check strict OpenSpec, Gitleaks, whitespace, scope and CI.

## 5. After implementation merge

- [ ] 5.1 Confirm the published revision and public URL through the existing Pages workflow. In fresh Playwright, verify the live synthetic report, details and JSON download with no backend traffic. Record the SHA, URL and outcome on the implementation PR. Await explicit user approval for archive.
