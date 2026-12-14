# GateProof Web browser audit

Baseline `9ecd475880546e54d29ef43537827f664c598ac0`, 15 December 2026.
The Web check passes once. The first priority is releasing mock sessions.
Faster scheduling alone cannot make the suite repeatable.

## Coverage at the baseline

The [standalone configuration](../../../../web/playwright.config.ts) collects
108 Chromium cases from 10 files, 2,898 lines of specs. Eight groups
generate 64 cases across EN/RU, dark/light and 320/1280 CSS pixels.
The policy, offline and live loops check additional combinations within
one case. Counts below are collected tests. Preserve the transitions and
assertions inside each test even if files or titles change.

| File under web | Cases | Evidence to preserve |
| --- | ---: | --- |
| e2e/entry.spec.ts | 12 | Static origin, asset types, reload, skip and focus order, preferences, history, fallback and contrast |
| e2e/home.spec.ts | 9 | Production Home to demo and setup, no API/cookies/download, injection resistance, filter reset and evidence |
| e2e/setup.spec.ts | 12 | Local validation and privacy, refs, denied and unsupported input, keyboard selection, duplicate targets, revocation and late inspection |
| e2e/configuration.spec.ts | 11 | Upload, template, diagnostics, oversized request, discovery after 422, policy denial, focus and correction |
| e2e/selection.spec.ts | 14 | Catalog retry and mismatch, custom overrides and reset, review limits, hostile labels and a negative focus contrast control |
| e2e/execution.spec.ts | 11 | Consent, accepted launch with lost response, SSE cursor after reload, foreign access, cancellation, failed baseline, interrupted progress, timeout and access loss |
| e2e/mock.spec.ts | 2 | Static build excludes mock endpoints, real client replay and final snapshot via EventSource, foreign report denial, filters, download and revocation |
| e2e/report.spec.ts | 20 | Scoped responses on the built SPA, overview and edge states, matrix, evidence, keyboard filters, JSON failures and retry, navigation and schema 2 partial results |
| e2e/offline.spec.ts | 3 | Hosted and portable image equality, denied storage, hostile content, damaged files, exact JSON and offline HTML |
| e2e/import.spec.ts | 14 | Local file and drop, oversize and malformed data, precision, private fields, replacement, history, CLI and Web file round trips |
| live/assessment.spec.ts | 3 | Chromium, approved public and synthetic private Git, real cancellation, baseline and running states, reload, evidence, expiry, foreign access, CLI replay and cleanup |
| live/github.spec.ts | 4 | Chromium and WebKit, default branch inspection and revocation, pinned page policy recovery and JSON verification |

The live count is separate. The [live harness](../../../../cmd/gpweb/live_integration_test.go)
starts two loopback services with supervised native execution. The GitHub
page case downloads only JSON despite the [walkthrough](../../../../web/README.md#trusted-live-verification)
describing both formats. Both formats are verified by
[the Chromium report flow](../../../../web/live/report.ts). Synthetic replies
and client-only replay cannot establish live acceptance.

## Findings

1. **Session exhaustion.** [The mock](../../../../web/mock/http.ts#L169)
   returns 503 when a new session would exceed 32. Closing a context leaves
   server state behind. Configuration has no session cleanup. Setup revokes
   only in one journey. The foreign context in mock closes without DELETE.
   Selection checks teardown, whereas execution depends on the final URL
   and ignores DELETE status. Offline extra contexts close on success only.
   Fix ownership and cleanup before adding tests or raising concurrency.
2. **Repeated UI mechanics.** Five specs embed the mock origin and sample
   repository. Configuration, selection and execution each construct an
   inspected setup. Import selects filters by index, while other reports use
   their names. Preference setup is interleaved with user transitions.
   Share the controls without losing assertions about which control receives
   focus or how settings persist.
3. **Mixed concerns.** The 530-line report spec builds variants, registers
   routes, records requests and drives the UI. Repeated calls to its
   `open` add handlers and observers to the same page. Offline and import
   re-create similar session, snapshot and report replies. The evidence
   helper combines schema checks, UI assertions and file reading. Live
   report inspection also manages foreign access and returns a CLI callback.
   Separate transport, page actions, data and expected outcomes.
4. **Synchronization.** Existing cases already avoid fixed sleeps and
   depend on real keyboard actions, web-first checks and native events.
   Preserve these strengths. Deferred routes need failure-safe release.
   A failed prerequisite can currently surface much later as a missing
   SHA or a timed-out interaction. Report the failed operation and status
   without logging bodies, cookies, paths or private inputs.
5. **Scheduling.** At five workers the report file follows Home on the
   last worker to finish in the median run. The other four finish by
   33.8 s versus 41.2 s. The slowest individual journeys are accepted
   launch recovery and native client replay (9.76 and 9.51 s). Each
   observes the mock's real event timeline. Preserve both. The offline
   journeys cost 5.21 and 4.88 s and check continuity in one document.

### Reproduce the isolation failure

From `web/` after build, with a fresh mock process and an output directory
outside the checkout, run the following diagnostic separately from timings.

```sh
PLAYWRIGHT_JSON_OUTPUT_FILE="$RUN/result.json" pnpm test:e2e setup.spec.ts configuration.spec.ts --repeat-each=2 --workers=5 --trace=retain-on-failure --reporter=list,json --output="$RUN/results"
```

Playwright used four workers under the five-worker limit for this subset.
Of 46 cases, 34 passed and 12 failed. The first 34 included two static
cases and 32 mock consumers. All 12 failure traces showed HTTP 503 on
`POST /api/v1/session`. Closing browsers did not free server slots before
the next case. The same problem reproduced without tracing. Keep traces
local. Successful remediation means 46 passes with the original capacity,
followed by a repeated full run sharing one server pair.

## Missing browser journeys

The lower-level suites already cover many individual branches. These
additions target browser integration, with one focused case per distinct
outcome instead of multiplying every error by the whole presentation matrix.

| Existing coverage | Additional browser evidence |
| --- | --- |
| Configuration.test.tsx covers refused replacement, invalid bytes and stale inspection. Browser setup covers accepted uploads and diagnostics. | Dismiss the native confirmation, reject malformed UTF-8, preserve the draft and recover with valid YAML. Force one stale validation after consent, reinspect with preserved Git inputs and require fresh consent. |
| Selection.test.tsx covers consent, queue refusal and exact replay. Browser execution launches repository defaults. | Validate the exact mock file and custom selection. Refuse the first launch with 429, verify no stream or automatic retry, retry by keyboard and compare the ID, catalog, configuration, selection and acknowledgment. |
| Execution already recovers an accepted POST. Selection.test.tsx covers uncertain delivery. | Lose the response, return a single 404 on the status read and reload. Require status-only recovery of the same run and no stored retry payload. |
| Execution.test.tsx covers lost cancellation. Browser and live confirm successful cancellation. | Interrupt cancellation, observe the status GET and require the real terminal result and report action when completion wins. |
| Report.test.tsx covers malformed denials. Browser failure cases exercise JSON. | Check HTML failure and explicit retry on schema 2. Observe file events, fresh reads and complete embedded JSON. Reject malformed 401 and 404 responses and clear both formats. |
| The pinned GitHub page journey verifies the JSON result in both live browsers. | Check the actual policy refusal before recovery and verify a separate authorized HTML read after reload. Compare the embedded report and downloaded JSON in Chromium and WebKit. |
| reader.test.ts covers duplicate keys and invalid UTF-8. Browser import covers malformed JSON and valid replacement. | Replace a visible local result with each invalid input through the production worker, verify removal, privacy and offline keyboard recovery. |

## Measurement protocol

Measured on macOS 26.2 arm64, 10 logical CPUs, 16 GiB RAM, Node 24.24.0,
pnpm 10.34.10, Playwright 1.66.0 and Chromium headless shell 1259.
The locked install, API checks (21), Biome, typecheck, Vitest (441 in 19
files), viewer check and build passed. Vite warned about the existing
large JavaScript chunk. Build and dependency setup are outside timings.

From `web/`, use the [Web verification steps](../../../../web/README.md#verification)
through build with matching browsers installed. Run once to warm caches,
then three times sequentially with a distinct output directory each time.
Use an empty directory outside the checkout for each value of `RUN`.
Keep both loopback ports free. Each invocation starts its own server pair.

```sh
PLAYWRIGHT_JSON_OUTPUT_FILE="$RUN/result.json" /usr/bin/time -p pnpm test:e2e --reporter=list,json --output="$RUN/results"
```

| Run | Wall seconds | Playwright seconds | Worker time in tests | Passed |
| --- | ---: | ---: | ---: | ---: |
| Warm-up | 42.55 | 41.98 | — | 108 |
| 1 | 40.78 | 40.28 | 75.2% | 108 |
| 2 | 42.02 | 41.52 | 74.8% | 108 |
| 3 | 41.78 | 41.27 | 74.5% | 108 |
| Exploratory `--fully-parallel --workers=5` | 37.70 | 37.19 | 92.5% | 108 |

Default workers resolved to five. All rows had zero failures, retries,
flaky or skipped tests. Median wall time was **41.78 s**, range
40.78–42.02 s. Worker share is summed result duration divided by five
times the Playwright duration, including startup overhead. It describes
scheduling occupancy, not CPU use. The parallel probe saved 4.08 s in
one invocation while aggregate test time rose from 153.75 to 171.93 s
against run 3. Treat this as a hypothesis for the implementation PR.

Repeat on the same host, toolchain, reporter, inputs and cache policy.
Rebaseline on the implementation base if main moves. Compare default and
candidate scheduling with five workers, plus one-worker correctness and
a constrained two-worker comparison for smaller hosts. Record each timing,
median, range, slowest tests, worker share, pass, skip, retry and failure
counts. Compare unchanged journeys first using the coverage map, then
the entire expanded suite. Keep the existing schedule unless repeated
gains exceed observed noise and the full checks remain reliable. Report
live timings separately because Git, native work and actual expiry dominate.

The separate [trusted run](../../../../web/README.md#trusted-live-verification)
on Go 1.26.12 passed all seven cases with one worker (five Chromium,
two WebKit 2405). TestLiveWeb took 283.35 s, 286.15 s wall time including
the Go invocation. The race-enabled harness passed its cleanup checks.
This is one acceptance run. The diagnostic repeat overlapped part of
the live run, outside the timed standalone samples.

## Visual evidence

Each measured default run wrote 272 PNGs (about 25 MiB). Matching relative
paths across all three runs gave 234 byte-identical images. Decoding the
remaining 38 and comparing RGBA pixels confirmed genuine differences.
Nineteen varied at 1–138 pixel positions and nineteen at 1,830–2,044.
The latter include all progress and recovery matrix images with dynamic
assessment IDs. All Home and demo captures were stable on this machine.
Inspected configuration diagnostics and execution warnings at narrow
and wide widths across both languages and themes.

Keep the existing exact comparison in `offline.spec.ts` and review the
actual screenshots. A future small trial could use deterministic Home
and demo regions after fixing renderer, OS, fonts, locale and timezone
and proving repeatability on CI and sensitivity to an intentional layout
defect. Review expected and actual images with a diff before accepting
any baseline change. The current data do not justify a blocking snapshot
library across dynamic pages or different host renderers.
