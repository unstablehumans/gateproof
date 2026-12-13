# Tasks

Start only in a separate implementation PR after planning approval and
merge. Read the W04 artifacts and W03 contracts first. For each behavior,
write a failing test, implement the smallest passing change and rerun the
affected checks. Use only synthetic inputs.

## 1. Local boundary and verification

- [x] 1.1 Add the explicit loopback development mode with isolated case selection. Verify ordinary development stays disabled, unknown cases fail and stopping the server releases its resources. Document startup and reset in Web developer notes.
- [x] 1.2 Include mock sources and tests in Web checks. Exercise the W03 validators on a first exchange and prove incorrect fields, statuses and operation-specific error codes fail verification.
- [x] 1.3 Add production bundle and emitted asset checks to existing Web verification. Test a deliberately contaminated sample, build with mock settings and confirm preview serves no mock API or worker.

## 2. Sessions and safe requests

- [x] 2.1 Test and implement the HTTP boundary. Check Host, mutation Origin and header, bounded input, no cross-origin grants, no redirects, no-store responses and safe rejection of unmatched requests without forwarding or execution.
- [x] 2.2 Implement explicit bootstrap, resume, lookup and deletion. Check cookie attributes, 201/200/204 responses, fixed expiry, absent sessions and restart with a controlled clock. Document the lifetime and how to isolate cookies across local services.
- [x] 2.3 Verify independent instances with identical time and ID inputs reproduce results. Test isolation, capacity limits, idle expiry and disposal without real-time sleeps.

## 3. Discovery and reviewed launch

- [x] 3.1 Supply capabilities, localized catalog, template and inspection fixtures. Check supported ref forms, public and private samples, target and language IDs, repository config availability and denial cases. Document accepted inputs.
- [x] 3.2 Add discovery and launch-ready reviews. Verify repository and replacement YAML, implicit and explicit target, selection overrides, exact limits and fresh IDs. Test missing config, invalid selection, unsupported language and safe field diagnostics.
- [x] 3.3 Bind launches to a live review. Test acknowledgment over raw HTTP, foreign and unused IDs, stale IDs after restart, pinned revision, changed inputs and limits, policy precedence, queue refusal and temporary service loss.
- [x] 3.4 Verify concurrent submissions and an explicit retry after a dropped response create exactly one run. Exercise status and cancellation by prospective ID through the W03 client. Document the retry case.

## 4. Progress, cancellation and reports

- [x] 4.1 Drive successful progression and failed baseline from timed steps. Verify all active states, baseline outcomes, counts, current work, bounded masked logs and progress without readers.
- [x] 4.2 Cover FAILED, TIMEOUT and CANCELLED. Test repeated active cancellation, cancellation winning, completion winning, terminal retries and suppression of stale steps.
- [x] 4.3 Supply completed and partial report fixtures. Check pending and unavailable conflicts, baseline failure, repeated reads, mixed evidence and timeout, optional attribution and summaries, absent provisional fields and zero versus unavailable rates. Document report cases.
- [x] 4.4 Check agreement across review, snapshots and reports. Reject inconsistent identity and scenario data in negative tests. Verify synthetic sensitive markers, gate arguments and raw output never reach public results or logs.

## 5. Streaming and browser integration

- [x] 5.1 Serve SSE with bounded replay and live updates. Check all event kinds and reset against W03, reject mismatched IDs and verify heartbeat, exact framing, cursor errors, cursor precedence and the snapshot-to-subscribe race.
- [x] 5.2 Test disconnect, stale and future cursors, resumption and terminal recovery with the W03 decoder. Verify report publication before terminal delivery and listener cleanup. Document how to reproduce each recovery case.
- [x] 5.3 Exercise every v1 operation over loopback HTTP. Check each emitted response and pre-stream error against its operation. Verify uniform foreign and unknown ID errors, then revoke access during work and check streams, cleanup and 401 responses including download.
- [x] 5.4 Use isolated Chromium contexts against the opt-in server to verify client calls, native EventSource, reload, cookie isolation and report access. Keep the existing static preview checks independent. Verify the documented walkthrough without a backend.

## 6. Final verification

- [x] 6.1 From a clean checkout run the pinned frozen install, API checks, Biome, strict type check, tests, production build and Chromium checks. Confirm no dependency on Go, external services or real credentials and no tracked build output.
- [ ] 6.2 Check Web and existing Go CI, strict OpenSpec validation, Gitleaks and whitespace. Review the diff against the scenarios and record deviations in the implementation PR.
- [x] 6.3 Obtain independent review from another agent before completing implementation. Resolve findings, rerun affected checks and record the outcome in the implementation PR.
