# Tasks

## 1. Isolate the development cookie

- [ ] 1.1 Coordinate with Backend and add a regression test for duplicate real cookies in both orders. Verify 401 SESSION_UNAVAILABLE on capabilities and 200 with the valid cookie alone using `go test ./internal/backend`.
- [ ] 1.2 Add failing mock boundary and browser tests for creation, exact lookup with both cookie orders, real-only rejection, secure attributes and deletion. Confirm the current mock fails the new expectations.
- [ ] 1.3 Add a failing live Playwright test with one context and two trusted loopback ports. Reproduce the failed capabilities read after mock inspection without launching an assessment.
- [ ] 1.4 Implement the mock cookie lifecycle and run the boundary and browser tests. Verify DELETE expires only the mock cookie and discards its resources.
- [ ] 1.5 Run the live case in Chromium and WebKit. Verify gpweb inspection shows the root Go module, both grants survive the return to mock before renewal, and revoking either leaves the other usable.
- [ ] 1.6 Update the local mock section of `web/README.md`. Follow its steps with a synthetic legacy cookie and verify targeted removal restores access while preserving the root cookie.

## 2. Guide users through repeated access loss

- [ ] 2.1 Add failing EN/RU setup tests for initial and repeated 401 responses during capabilities and inspection. Cover draft clearing, no replay and ignored obsolete responses.
- [ ] 2.2 Update the setup messages and rerun the tests. Verify the alternate profile suggestion is conditional and avoids session terminology and speculative diagnosis.
- [ ] 2.3 Coordinate with Track D and update both languages of `web-start.md` and `troubleshooting.md`. Exercise both recovery paths with synthetic data, check links and run the Docs checks including `pnpm examples` from `docs/site/`.

## 3. Verify integration

- [ ] 3.1 Run the Web CI checks from `web/README.md`, including production and mock Playwright suites. Verify production excludes mock code and the real API contract is unchanged.
- [ ] 3.2 Use `pnpm dev:mock` on loopback to review EN/RU in both themes at 320 and 1280 CSS pixels. Check keyboard focus, announcements, contrast and layout. Inspect screenshots and include representative evidence and live test results without credentials in the implementation PR.
- [ ] 3.3 Obtain independent Web review from an agent who did not implement the fix. Resolve findings and document recheck results.

## Workflow follow-up

- Sync both deltas, archive the change and update the roadmap in the implementation PR after verification.
- Validate the synced specifications and check links after archive. Close #168 with the implementation PR.
