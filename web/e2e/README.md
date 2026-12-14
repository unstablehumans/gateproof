# GateProof Web browser tests

Run the [Web checks](../README.md#verification) from `web/`. The standalone
suite starts its own production preview on port 4173 and synthetic mock on
4174. Leave both free. Each test gets a new context. Playwright schedules
independent cases on half the available CPUs, rounded down, with one to
five workers. Transitions within a journey stay together.

## Find a test or a shared control

Start with the user journey in [tests](tests/). For example,
[queue recovery](tests/assessment-recovery.spec.ts) checks what the user
reviewed, verifies that no stream opened after refusal, then presses Retry.
Keep expected outcomes, exact localized labels, focus order and keyboard
or pointer interactions visible in the test.

- [Pages](pages/) expose navigation and controls for Home, setup,
  execution, local import and hosted reports. [ImportPage](pages/ImportPage.ts)
  handles the native file chooser, raw files and drops.
- [Components](components/) scope reusable controls to their UI region.
  [ReportPage](pages/ReportPage.ts) combines filters, tables and evidence.
  Downloads also work in standalone HTML.
- [Fixtures](fixtures/) own per-test sessions, contexts, request handlers
  and synthetic responses. They never share mutable state across cases.
- [Assertions](assertions/) check downloads, evidence, layout, keyboard
  contrast and accessibility. Each layout check also runs axe.

## Choose the right boundary

- **Static entry, Home and demo.** Keep the asset allowlist and HTML
  fallback check in [entry](tests/entry.spec.ts). Watch for unexpected
  network traffic, cookies and storage in [Home](tests/home.spec.ts).
- **Loopback mock.** Import `test` from [fixtures/test.ts](fixtures/test.ts).
  Use `project` for explicit setup and `inspected` when inspection is a
  precondition. The observer starts before navigation without logging in.
  The `foreign` fixture acquires a separate session through the mock API.
- **Hosted reports on the built app.** Import `test` from
  [fixtures/hosted.ts](fixtures/hosted.ts). Opening a report with `hosted`
  replaces its own request log and routes. Register one-shot failures
  above the normal response.
- **Local files.** Use a separate offline page for the viewer. Load the
  built app before taking local import offline. Preserve the original
  bytes, network restrictions and exact numeric values.
- **Trusted Go service.** Follow the [live instructions](../README.md#trusted-live-verification).
  Keep the loopback guard, real repository policy, pinned revisions, native
  runner, single worker and CLI replay. Never import mock fixtures or route
  overrides here.

## Keep resources isolated

- Use the current page's `session.revoke()` for explicit revocation.
  Fixture teardown checks the remaining owner's DELETE even after navigation.
  Keep the fixed mock origin because cookies span loopback ports.
- For a held request use `pause.route`, await `pause.pending` inside the
  callback and call `pause.release()` at the observed transition. Teardown
  releases and drains callbacks even if the test fails before that point.
- Use fresh `reportExample` data and schema-checked `reply` responses.
  Keep intentionally malformed bodies and duplicate-key files explicit.
  Arm waits before actions and check both the method and resource ID.
- Write files under `info.outputPath()`. Use synthetic data only.
  Keep credentials, traces, downloaded reports and run directories out of Git.

## Reproduce isolation and timing checks

After a locked installation, Chromium setup and build, run these commands
separately. Each repeat command shares one server pair across both passes.
The setup and configuration pair alone crosses the mock's 32-session limit
if sessions leak.

```sh
pnpm test:e2e --list
pnpm test:e2e support.spec.ts
pnpm test:e2e setup.spec.ts configuration.spec.ts --repeat-each=2 --workers=5
pnpm test:e2e --workers=1
pnpm test:e2e --repeat-each=2 --workers=5
```

For a comparison, use the same host, browser build and worker count.
Warm each checkout once, then record three sequential runs. Use a fresh
directory per invocation. Repeat at two workers on a constrained host.

```sh
RUN=$(mktemp -d)
PLAYWRIGHT_JSON_OUTPUT_FILE="$RUN/result.json" /usr/bin/time -p pnpm test:e2e --workers=5 --reporter=list,json --output="$RUN/results"
```

To compare with the 108 original tests, append the following file filter
to the timed command on both checkouts. Run again without the filter to
measure the cost of the additional journeys.

```sh
'(configuration|entry|execution|home|import|mock|offline|report|selection|setup)\.spec\.ts'
```

Compare titles and relative PNG paths. Report wall times, median, range,
slowest cases, failures, skips and retries. Divide summed result durations
by worker count times Playwright duration for scheduling occupancy.
Exclude build, install and live verification from the timed sample.

## Inspect the evidence

Open the actual PNGs under `test-results/` or the selected output directory.
Check EN/RU, both themes and 320/1280 CSS pixels. Representative examples
show [stale inspection](../docs/e2e/stale.png), [keyboard retry](../docs/e2e/queue-full.png),
[focus on Inspect](../docs/e2e/keyboard.png) and [local rejection](../docs/e2e/import-error.png).
These illustrate review states. The suite compares hosted and offline
rendering exactly within one run. Dynamic IDs and rendering differences
make a cross-run pixel gate unreliable. Before adopting one, pin the
renderer, fonts and timezone and prove that a deterministic Home or demo
region catches a deliberate layout change on CI.
