# Tasks

## 1. Run-local accounting

- [x] 1.1 Start with failing fake-clock tests for overlapping and staggered totals, zero, gaps, recovery, overflow and late samples. Implement the independent reducers and verify under the race detector.
- [x] 1.2 Test Linux and Darwin identity and RSS readers with synthetic engine, guards, nested tools, shared mappings, PID reuse, denied reads and short children. Verify summed resident bytes against OS readings and preserve standalone builds.
- [x] 1.3 Add failing allocated-block tests for Git staging, snapshots, parallel copies, scratch, caches, sparse files, hard links and root replacement. Implement bounded observation and rerun S04 admission, teardown and security tests.
- [x] 1.4 Exercise slow and blocked reads with deterministic deadlines. Verify a missed tick clears only the affected value, work stays bounded and cancellation releases workers without changing execution results.

## 2. Reports and CLI

- [x] 2.1 Agree closed schema 2 fixtures with report and Web owners. Test old schema 1 and 2, extended full and partial JSON, size boundaries, duplicates, invalid integers and unknown fields before updating Go readers and writers. Verify exact round trips.
- [x] 2.2 Wire CLI collection around application.Scan. Exercise trusted local and Git runs through cleanup and verify JSON peaks, unchanged interactive output, thresholds, exit codes and early error paths.
- [x] 2.3 Add standalone HTML rendering tests before updating both locales. Compare embedded JSON downloads, observed labels, zero and unavailable states offline with scripts and external requests restricted to the existing viewer policy.

## 3. Backend and API

- [x] 3.1 Test launch staging, review exclusion, retries, rejection and queue cancellation before moving observer ownership with launchStorage. Verify one owner and no retained rejected data.
- [x] 3.2 Test supervised runner attachment, guard isolation, startup failure, timeout, malformed replies, parent loss and cleanup errors before wiring hooks. Verify final peaks after reconciliation and no change to lease or pipe limits.
- [x] 3.3 Add failing contract cases for revisions, terminal values, opt-ins and legacy clients. Update OpenAPI, examples and generated types and verify regeneration and schema checks.
- [x] 3.4 Implement authorized status reads after testing two simultaneous jobs, expiry and cross-session denial. Verify unchanged SSE cursors, bounded logs, redaction and no external transmission.
- [x] 3.5 Add mock clock tests and fixtures for quiet gates, missed observations, cancellation and reconnect. Validate snapshots and matching full and partial reports against the contract.

## 4. Web and guides

- [x] 4.1 Test polling with delayed, duplicate and reordered responses before updating execution. Verify one-second refresh, stale clearing, reconnect, cancellation priority, log position and teardown in EN/RU.
- [x] 4.2 Test browser import with valid and invalid shared fixtures before extending validation and Overview. Verify exact peaks across online, local, offline and legacy reports without upload.
- [x] 4.3 Coordinate assessment.md and reports.md with Track D. Update EN/RU workflow, recovery and interpretation including RSS sharing, reservations, sampling gaps and reader compatibility. Exercise both paths with synthetic examples, inspect screenshots and run all Docs checks including pnpm examples from docs/site.

## 5. Integration evidence

- [x] 5.1 Run trusted real CLI and Web runner tests on Linux and macOS with concurrent and staggered workloads, interruptions and unavailable readings. Compare terminal peaks across status, Overview, JSON, import and HTML and verify cleanup and unchanged verdicts.
- [x] 5.2 Compare large-workspace costs with the pre-change revision and record timing, CPU, allocations, missed ticks, cleanup and full-log polling volume in the implementation PR.
- [x] 5.3 Run Go CI, race tests and pinned lint, Web CI and production Playwright with mock API. Review loopback pnpm dev:mock in EN/RU, both themes, 320 and 1280 CSS pixels, keyboard, focus, contrast and accessibility. Inspect actual screenshots and attach representative evidence.
- [x] 5.4 Obtain independent agent review, fix findings, rerun affected checks and record results and any design amendments in the implementation PR.

## Workflow follow-up

- After verification sync deltas, archive O02 and update the Track O roadmap in the implementation PR. Validate synced specs strictly and check relocated links and diff.
