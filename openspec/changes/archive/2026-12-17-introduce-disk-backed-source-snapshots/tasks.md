# Tasks

## 1. Reference and session contract

- [x] 1.1 Export the S01 SHA and deterministic fixtures from the design. Verify checksums, valid scenarios, Git budgets and expected Local IDs against S01.
- [x] 1.2 Write failing tests for early configuration, absence, conflicting reads and explicit precedence. Introduce the session and read-only capture ports and pass the contract suite with test doubles.
- [x] 1.3 Test private staging and sealed readers before implementation. Verify canonical source exclusion, permissions, concurrent reads, substitution rejection and repeated close on Linux and macOS.

## 2. Source providers

- [x] 2.1 Add Local regression tests first and stream selected files into staging. Match reference IDs for modified and untracked files, empty files and reordered directories. Remove the checkout and verify retained reads.
- [x] 2.2 Inject links, pipes, path collisions, partial writes, cancellation, exhausted storage and cleanup errors. Make Local fail closed and assert no original changes or silent cleanup failures.
- [x] 2.3 Extend Git transport tests before streaming advertisements and upload responses. Verify cumulative limits, redirects, DNS policy, credential scope, timeout, moved refs and tag peeling with synthetic TLS fixtures.
- [x] 2.4 Add malformed and valid pack fixtures first. Stream inflation and verify checksum, object IDs, declared lengths, entry limits and bounded writes on oversized or truncated data.
- [x] 2.5 Test and implement disk-backed REF and OFS resolution. Check forward and missing bases, chains, cycles, overflow, copy ranges, actual output, cancellation and cumulative expansion charges.
- [x] 2.6 Stream pinned configuration and tree extraction against failing selection and unsafe mode tests. Verify identical files and revision, credential exclusion and scratch cleanup on success and each failure.
- [x] 2.7 Update the implementation architecture overview for the source lifetime and verify its links and agreement with both provider tests.

## 3. Workspace and assessment integration

- [x] 3.1 Add failing manager tests for foreign allocations, root replacement, interrupted creation and cleanup failure. Implement checked streaming allocation and release and verify parallel copy independence.
- [x] 3.2 Extend Verify tests with missing, extra, altered, linked and partial files across buffer boundaries. Compare both streams plus additions and assert cancellation and bounded reads.
- [x] 3.3 Test internal command copies before replacing whole-tree reads. Verify probes, downloads and validation see current inputs, discard repairs, preserve caches and never start after copy failure.
- [x] 3.4 Migrate Core, CLI, language fixtures and mutation bindings after adding lifecycle tests. Verify explicit/default settings, elapsed deadlines, one capture, checkout removal, early exits and cleanup before terminal status.
- [x] 3.5 Run all 24 scenarios serially and concurrently with editing gates. Verify baseline isolation, one validation, replay failures, ordered results and unchanged verdicts against S01.
- [x] 3.6 Update EN/RU safety and troubleshooting for CLI disk use, stable input and cleanup recovery. Exercise both guides with synthetic inputs and retain terminal evidence.

## 4. Web ownership

- [x] 4.1 Add failing inspection, review and launch tests before moving capture ownership. Verify abandonment, changedLaunch, drift, denied access, duplicate requests, queue rejection and timeout without dispatch leave no temporary trees.
- [x] 4.2 Test admission and dispatch races under the race detector. Implement single ownership transfer and verify queued cancellation, deadline, setup cutoff, owner expiry and shutdown finish cleanup exactly once outside the server lock.
- [x] 4.3 Test the separate runner with a large synthetic launch. Replace payload JSON with checked leased access and verify bounded messages, manifest tampering rejection, no credentials, no refetch and identical reviewed inputs.
- [x] 4.4 Inject startup, pipe, supervision, parent-loss and removal failures. Verify safe cleanup, public terminal ordering, retained cancellation causes, report consistency and independent expiry.
- [x] 4.5 Verify trusted Web launch and recovery against the real backend. Update both guide languages, inspect representative evidence and run Docs checks including pnpm examples from docs/site.

## 5. Paired evidence and integration

- [x] 5.1 Supply the unprivileged Linux CI harness and both probe overlays. Verify identical exports, counter accuracy including nested executor copies, instrumentation parity and reproducible cold and warm cache setup.
- [x] 5.2 Run the design matrix and isolated sweeps. Publish raw pairs, both full SHAs, environment, numeric reference limits, observed timing, concurrency, disk, I/O and RSS in the implementation PR. Resolve regressions and repeat affected pairs before merge.
- [x] 5.3 Run repository Go CI including race, integration, pinned lint and secret checks, macOS compatibility and strict OpenSpec validation. Attach results and guide evidence to the implementation PR.

## Workflow follow-up

- After verification, sync the approved deltas, archive S02 and update the Track S roadmap in the implementation PR. Validate synced specifications and check links after the move.
