## 1. Confirm activity at the source

- [x] 1.1 Write failing engine tests for one mutation application across replays and none on application failure. Emit the confirmed signal and pass both cases.
- [x] 1.2 Test native start and end timing with a controlled slow command. Wire the observer through gate execution and verify denied launches, probes and workspace failures produce no spurious start.
- [x] 1.3 Forward scoped updates through the runner. Test parallel ordering, cancellation, timeout and unchanged CLI output and verdicts under the race detector.

## 2. Serve recoverable activity

- [x] 2.1 Add failing contract cases for both projections, malformed entries and inconsistent active pairs. Update OpenAPI, examples and generated client validation until contract checks pass.
- [x] 2.2 Maintain scoped activity in status. Verify same-name parallel gates, preparation, baseline failure, delayed cleanup and runner loss with backend tests.
- [x] 2.3 Emit timed summaries including cleanup and report availability. Test ordering, exit versus verdict, failed launch, unavailable reports, masking with synthetic secrets and owner isolation.
- [x] 2.4 Verify status and SSE agree across projection changes, duplicate launch, 100-entry eviction, replay reset and slow consumers. Check runner output bounds with maximum selection.

## 3. Present and recover execution progress

- [x] 3.1 Add deterministic mock runs for slow baseline, concurrent activity, failure and cancellation. Verify snapshot and replay parity against both contract variants.
- [x] 3.2 Request extended activity and render scoped work. Test reload, reconnect, terminal clearing, legacy fallback and access loss in the Web suite.
- [x] 3.3 Render EN/RU timed entries and keyboard follow controls. Test truncation, scroll preservation, resume, language changes and focus with incoming events.

## 4. Verify the integrated feature

- [x] 4.1 Run Go tests, race checks and pinned lint. Exercise a trusted synthetic assessment against the real backend and verify activity before exit, recovery and cancellation.
- [x] 4.2 Run Web CI including production Playwright with mock API. Review loopback dev:mock screenshots in EN/RU, both themes, 320 and 1280 CSS pixels. Verify contrast, keyboard and accessibility.
- [x] 4.3 Update both assessment guides and screenshots. Exercise documented steps and run Docs checks including pnpm examples from docs/site.
- [x] 4.4 Obtain independent Web review, resolve and recheck findings, and include representative screenshots and verification results in the implementation PR.

## Workflow follow-up

- Sync approved deltas, archive O01 and update the Track O checklist in the implementation PR.
- Validate synced specifications and links after the move. Wait for merge before O02 planning.
