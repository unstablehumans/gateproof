# Tasks

Start only after planning approval and merge. For each behavior reproduce the failure in a test before implementing the fix.

## 1. Storage from acquisition

- [x] 1.1 Add trusted run limits and Linux/Darwin storage observations. Test rounding, overflow, unknown capacity, cross-volume storage, safety margin and no double debit of materialized reservations.
- [x] 1.2 Wire Local and Git staging to the ledger. Test cancellation, partial files, config lookup, overlapping delta scratch and scoped staging, publication transfer and failed cleanup under injected limits.
- [x] 1.3 Verify existing selection, identity after checkout removal, authorization, transfer and expansion limits and hostile path tests still pass.
- [ ] 1.4 Test production CLI and Web defaults with injected capacity. Verify the 4 GiB cap on a 100 GiB volume, normal successful runs, lower host and filesystem limits, free-space growth and shrinkage, and exhaustion from job growth despite ample host space.

## 2. Pool and command handoff

- [x] 2.1 Implement atomic slot and byte admission. Use deterministic contention tests for feasible waits, impossible requests, cancellation races, pool close and fair progress.
- [x] 2.2 Verify generation ownership with substituted roots, links, partial creation, repeat and foreign release, slow removal and late cleanup failure. Assert retired capacity stays charged.
- [ ] 2.3 Introduce scoped current-workspace access and bound restoration. Inject drift before transfer and after return in preparation, applicability and validation. Verify rejection with Go and a synthetic language.
- [x] 2.4 Replace nested native copying. Exercise probe, download, vendoring, validation and relative diagnostics with a one-slot watchdog and physical tree counts. Test disposable manifest repairs, deleted additions, failed restoration and exact replay.
- [ ] 2.5 Account for native scratch and generated data. Test overrun during execution, process group shutdown before removal, adapter file collection and retained cleanup errors. Check dependency preparation once and offline gate cache reuse.
- [x] 2.6 Add a Go regression test through NativeTools.Check and ValidateMutation after deleting the command generation. Compare absolute and relative diagnostics in a nested module for planned and unrelated files. Assert identical File and InMutationFiles values, no access to the retired tree and rejection of foreign roots, prefix collisions, traversal and missing files.

## 3. Scheduling and CLI

- [x] 3.1 Bound scenario admission and propagate resource causes. Test one and multiple workers, disk throttling, interruption during wait and replay, ordered partial results and cleanup before terminal status under the race detector.
- [x] 3.2 Run all 24 scenario controls with serial and parallel capacity. Verify baseline-first, single validation, editing gates, replay mismatch, INVALID versus operational errors and deterministic evidence and metrics.
- [ ] 3.3 Exercise Local and Git scans with insufficient space, warm persistent caches and unsafe storage. Assert exit 4, clean JSON, EN/RU diagnostics, preserved caches and untouched checkout.
- [x] 3.4 Update EN/RU assessment, CLI, safety and troubleshooting guides. Exercise synthetic steps and recovery on a trusted host and retain representative output.

## 4. Web ownership

- [x] 4.1 Budget inspection, review and launch discovery. Test moved refs, stale selection, rejected admission, abandoned setup and queued cancellation with disposal assertions.
- [ ] 4.2 Carry trusted remaining capacity through the private runner request. Test borrowed snapshot accounting, setup expiry, job cache growth, runner crash, parent loss, restart and malformed handoff with the real backend and runner.
- [x] 4.3 Verify safe failure paths, retention and session isolation in trusted Web integration tests. Update and exercise EN/RU Web start guidance and inspect any changed screenshots.

## 5. Integrated acceptance

- [x] 5.1 Extend scripts/s03 for paired S04 measurements. Test probe coverage, fixture parity, threshold calculations and failure detection. Verify the archived S03 comparison remains reproducible.
- [ ] 5.2 Run the design's unprivileged Linux pairs, memory sweeps and constrained comparison. Publish raw evidence, both SHAs, numeric ceilings and throughput loss in the implementation PR. Resolve breaches and rerun affected pairs.
- [ ] 5.3 Run Go unit, integration, race, pinned lint and security checks, Linux and macOS verification and applicable Web CI. Record results with independent Web review and recheck findings.
- [x] 5.4 Update the implementation architecture overview and verify ownership against the shipped paths. Run Docs checks including pnpm examples from docs/site and include bilingual evidence.

## Workflow follow-up

- In the implementation PR after acceptance, sync approved deltas, archive S04, update the Track S roadmap and verify strict validation and moved links. Leave #101 open.
