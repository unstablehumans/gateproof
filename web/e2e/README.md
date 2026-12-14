# GateProof Web browser tests

Run the [Web checks](../README.md#verification) from `web/`. The standalone
suite starts its own production preview on port 4173 and synthetic mock on
4174. Leave both free. Each test gets a new context. Playwright schedules
independent cases on half the available CPUs, rounded down, with one to
five workers. Transitions within a journey stay together.

## Choose the right boundary

| Journey                         | Starting point                                              | What to preserve                                                                                                                                                                                                      |
| ------------------------------- | ----------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Static entry, Home and demo     | `entry.spec.ts` and `home.spec.ts`                          | Check actual assets, history, keyboard order, storage, cookies and unexpected traffic. Keep the entry allowlist and HTML fallback check local.                                                                        |
| Setup and active runs           | `test` from `./fixtures`                                    | The observer starts before navigation without logging in. Use `project` for explicit setup and `inspected` when inspection is a precondition. The `foreign` fixture acquires a separate session through the mock API. |
| Hosted reports on the built app | `test` from `./hosted`                                      | Open a fresh report with `hosted`. It replaces its own request log and routes. Keep a one-shot failure above the normal response.                                                                                     |
| Standalone HTML and local JSON  | `offline.spec.ts` and `import.spec.ts`                      | Use a separate offline page for the viewer. Load the built app before taking local import offline. Preserve the original bytes, network restrictions and exact numeric values.                                        |
| Trusted Go service              | [Live instructions](../README.md#trusted-live-verification) | Run the opt-in Go harness separately. Keep the loopback guard, real repository policy, pinned revisions, native runner, single worker and CLI replay. Never import mock fixtures or route overrides here.             |

Use the page and component objects in `assessment.ts`, `report.ts` and
`preferences.ts` for shared controls. The local report page in
[`import-page.ts`](import-page.ts) separates keyboard file selection, raw
file inputs and drag-and-drop from privacy and error assertions. Keep expected outcomes, exact
localized names, keyboard traversal and mouse actions in the journey.
For example, [queue recovery](assessment-recovery.spec.ts) checks the
reviewed request and the absence of a stream before pressing Retry.
A helper that launches and waits for progress would hide this boundary.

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
