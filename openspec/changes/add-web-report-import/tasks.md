## 1. Saved document reader

Start after planning approval and merge in a separate implementation PR.
Read the merged artifacts and demonstrate each regression test failing
before implementing the corresponding behavior. Use synthetic data only.

- [ ] 1.1 Add Vitest cases for the unchanged saved v1 and v2 fixtures and Web example response bodies. Verify the suite exercises both versions without a Go build.
- [ ] 1.2 Test and implement bounded file reading and decoding. Cover the 64 MiB boundary, UTF-8, truncation, multiple roots, escaped duplicate keys, depth and complexity limits.
- [ ] 1.3 Test and implement version-specific validation and schema 1 projection. Verify legacy markers stay hidden, optional Web facts survive and schema 2 private fields and invalid references fail closed.
- [ ] 1.4 Test and preserve numeric precision and threshold decisions. Check large CLI limits and durations, exact percentage text, overflows, unavailable rates and values that round into range.
- [ ] 1.5 Verify worker cancellation, worker failure and display limits with adversarial synthetic inputs, including sparse matrices with very long repeated gate labels, and a successful retry.

## 2. Local Web flow

- [ ] 2.1 Test and add Home navigation, the empty import route and EN/RU controls. Verify two primary destinations, direct entry, history and no API calls.
- [ ] 2.2 Test and connect picker and drop to the same reader. Verify progress, cancellation, invalid drops, safe error announcements, focus and same-file retry.
- [ ] 2.3 Test and integrate the shared report and threshold presentation. Verify baseline failure, preparation failure, sparse interrupted work, incomplete detections, all four filters, reset, details, recommendations and preference changes.
- [ ] 2.4 Test and display supplied overall and category partial counts in the local report. Assert that explicit zero remains distinguishable from absence.
- [ ] 2.5 Test and implement replacement, close and page lifecycle cleanup. Race reads with newer input and navigation, including same-ID replacements and back/forward cache restoration. Check that protected and demo views remain isolated.

## 3. Browser acceptance and review

- [ ] 3.1 Add product Playwright coverage for both input methods on the static build. Open saved CLI JSON and actual JSON downloads from Web and standalone CLI and Web HTML. Verify recorded values and local analysis after online expiry.
- [ ] 3.2 Exercise malformed, oversized and hostile files and recovery. Monitor network, storage, history, console, page errors and downloads for synthetic markers. Go offline before the first drop and retry without network or storage. Verify fresh authorization on protected navigation.
- [ ] 3.3 Update the Web walkthrough with supported sources, limits, local lifetime and recovery. Follow it on loopback using `pnpm dev:mock` and synthetic inputs.
- [ ] 3.4 Check shared viewer drift with `pnpm viewer:check`. If needed, coordinate the generated refresh with Phase 2, run `pnpm viewer:refresh` and verify offline and Go-only builds and report tests.
- [ ] 3.5 From `web/`, run `pnpm install --frozen-lockfile`, `pnpm api:check`, `pnpm check`, `pnpm typecheck`, `pnpm test`, `pnpm viewer:check`, `pnpm build` and `pnpm test:e2e` against production and mock. Keep mocks out of production.
- [ ] 3.6 Inspect actual screenshots in EN/RU and both themes at 320 and 1280 CSS pixels. Check keyboard use, focus, contrast, layout and accessibility. Include representative evidence in the implementation PR.
- [ ] 3.7 Obtain independent agent review, fix findings and rerun affected checks. Run strict OpenSpec validation and `git diff --check`. Record outcomes and any design amendments in the implementation PR.
