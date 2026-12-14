## 1. Contract and clocks

- [x] 1.1 Reproduce the late-launch cutoff and two independent result deadlines with failing backend, contract and browser tests. Use controllable clocks and include exact boundary instants.
- [x] 1.2 Update v1 OpenAPI, examples, generated types and runtime checks together. Reject inconsistent active and terminal snapshots and test old payloads.
- [x] 1.3 Test and implement full and partial schema 2 mock cases and deterministic parity for renewal, queueing, cancellation, independent expiration, replay, revocation and cleanup. Keep mocks out of production.

## 2. Backend

- [x] 2.1 Test and wire retention defaults and bounds through gpweb and the Makefile. Preserve the setup policy and existing execution limits.
- [x] 2.2 Test and separate setup, launch reservation and revocation under concurrent validation, admission, duplicate delivery, shutdown and queue saturation.
- [x] 2.3 Test and implement terminal deadlines on all paths, including partial and absent reports. Verify disposal of sources and supervised timeout and cancellation.
- [x] 2.4 Test and enforce ownership and pruning for every read, replay, cancel and SSE path before and between sweeps. Cover 401/404, idle cleanup, isolation, quotas and capacity reuse.

## 3. Browser

- [x] 3.1 Test and implement automatic ownership on explicit inspection and localized setup recovery. Remove visible session language and timers in both locales.
- [x] 3.2 Test and implement launch handoff, uncertain delivery, reconnect, refresh and cancellation past setup expiry. Reject stale responses and never replay a mutation automatically.
- [x] 3.3 Test and apply the report-specific date, including two tabs, hidden pages, revocation, history restoration and expiry during reads.
- [x] 3.4 Test and add HTML alongside JSON using fresh authorized reads and the shared viewer. Cover legacy JSON, keyboard feedback, competing clicks, navigation, changed evidence and late responses.
- [x] 3.5 Verify hostile strings, partial results, offline interaction without storage or network, JSON equality and CLI reading after expiry. Protect existing demo and CLI behavior.

## 4. Integration and review

- [x] 4.1 Update operator, API and bilingual Web guidance for paired deployment, policy migration, cleanup, recovery, sensitive downloads and browser and server loss.
- [x] 4.2 Run Go tests with race detection, integration, both lint modes, clean builds, Gitleaks and strict OpenSpec. Run all Web CI checks including contract generation checks, viewer drift and production and mock Playwright.
- [x] 4.3 Exercise a real trusted loopback run across setup expiry, cancellation, foreign access, both exports and cleanup. Inspect EN/RU screenshots in both themes at 320 and 1280 CSS pixels, keyboard focus, contrast and accessibility. Attach representative evidence.
- [x] 4.4 Obtain independent agent review of implementation, resolve findings and rerun affected checks. Keep archiving separate pending explicit authorization.
