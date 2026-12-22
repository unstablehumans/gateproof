---
id: reports
slug: /reports
title: Read a report
description: Trace a verdict to the gate that produced it, check the percentages and reopen a saved GateProof report.
---

import TaskTabs from '@site/src/components/TaskTabs'

A run can have **100% coverage** and still miss half the defects it
evaluated. Use this example to find the gap and decide what to change.

Already have a file? [Open a saved report](#saved).

## Follow one run {#example}

<TaskTabs section="example">
<div data-interface="web">

The example below uses a CLI report. If you have its JSON file, choose **Open JSON report** on Home. You can also [explore the demo](./web-start.md) or follow along here. The demo uses different data.

</div>
<div data-interface="cli">

Continue in `$lab/hello` after the [quick start](./quick-start.md#compare),
before cleanup. Use its reviewed `go vet ./...` command on the trusted,
credential-free host. This saves English results outside the project.
Choose a fresh filename to avoid overwriting a report.

```sh example=report-save
"$lab/gateproof" scan --profile custom \
  --include-id QLT-001 --include-id QLT-002 \
  --include-id LEAK-002 --locale en \
  --format json > "$lab/report.json" &&
  "$lab/gateproof" report "$lab/report.json"
```

</div>
</TaskTabs>

First check the assessment ID, revision, target ID (`go:.`), module
(`example.com/hello`), profile and selected IDs. Before comparing runs, also check toolchain,
gate settings and engine, catalog and scenario versions.

The run reached `COMPLETED` with no incomplete results. Under **Baseline**,
`vet` succeeded on the original copy with exit code `0` and no findings.
With `BASELINE_FAILED`, fix the [baseline](./quick-start.md#recovery)
before judging the gate.

```text example=report-matrix
Scenario × Gate
ID        vet
LEAK-002  not run
QLT-001   BLOCKED
QLT-002   MISSED
```

- **LEAK-002** — The module lacks the required dependency. The scenario is `NOT_APPLICABLE`. Check the reason whenever the matrix says `not run`.
- **QLT-001** — Under **Evidence**, `vet` reports `unreachable.go:9` and `unreachable code`. The match and blocking exit code `1` explain `BLOCKED`.
- **QLT-002** — `vet` finished with no matching finding. To catch the unused parameter, try the `unused-parameter` rule in `revive` and [check the result](./catalog.md#qlt-002) on the same selection.

## Read the verdict {#verdicts}

Read across one scenario. The first condition that fits wins.

1. `BLOCKED` — At least one gate matched the new defect and met its blocking criteria.
2. `DETECTED` — A gate matched the defect without a confirmed block.
3. `MISSED` — All relevant gates completed normally and none matched. An unrelated diagnostic or nonzero exit alone cannot prove detection.

Check completeness separately. A match from one gate still counts if
another gate timed out. Inspect the missing work before relying on a rate.

- `NOT_APPLICABLE` — Check the prerequisites. No injection was needed.
- `INVALID` — The mutation failed validation. Check whether the intended defect was present and whether unrelated issues appeared.
- `INCONCLUSIVE` — No reliable overall verdict, for example after mixed gate failures. Inspect each run.
- `ERROR`, `TIMEOUT`, `CANCELLED` — Check the error, time limit or cancellation and repeat when resolved. An unstarted scenario has no verdict.

A blocked command cannot tell you whether a merge or deployment would
be stopped. Even full catalog coverage cannot establish project security.

## Check the numbers {#metrics}

Of three selected scenarios, two applied and both were evaluated.
Count each scenario once. The **Evaluated** total includes one block,
zero detections without blocking and one miss.

<div className="report-rates">

- **Detection Rate** — Blocked plus detected, divided by evaluated. `1/2 = 50%`.
- **Prevention Rate** — Blocked out of evaluated. `1/2 = 50%`.
- **Miss Rate** — Missed out of evaluated. `1/2 = 50%`.
- **Escape Rate** — Detected plus missed, divided by evaluated. `1/2 = 50%`.
- **Scenario Coverage** — Evaluated out of applicable. `2/2 = 100%`.
- **High & Critical Escape Rate** — The same escape calculation within evaluated high and critical scenarios. Here both evaluated cases are low severity, so the rate is `N/A`.

**What if the run stopped early?** With two evaluated out of three
applicable, coverage would be `2/3` even if the third never started.
Unknown applicability makes coverage unavailable for the affected
category and the overall run.

**What if two severe cases were evaluated?** One detected without
blocking and one blocked would give `1/2 = 50%` severe escapes. If both
were blocked, the rate would be `0/2 = 0%`. A zero denominator gives
`N/A` because there is nothing to measure.

</div>

[Check a prevention threshold in CI](./ci.md#threshold)

## Estimate resource needs {#resources}

Find **Observed peaks** in the report overview, including after JSON
import or in standalone HTML. Compare runs with the same checks and
parallelism.

- **Memory (RSS)** adds resident memory across the engine, runner,
  gates and their descendants. Shared pages can count multiple times.
  Web cannot attribute shared server memory during source acquisition
  to a single assessment, so memory coverage is partial.
- **Disk** tracks occupied blocks from acquisition through cleanup.
  It includes the snapshot, working copies, scratch files and private
  caches. It excludes reservations and cumulative writes.

Expand **Disk at observed peak** in Overview, including after local import
or in standalone HTML. The rows describe the first reading that reached
the highest observed total. For example, if workspaces and caches use
80 and 10 MiB, then 20 and 70 MiB, with everything else at zero, the
peak is 90 MiB. The report keeps the first pair. Adding the two largest
individual values would overstate demand by 60 MiB.

In JSON, sum the seven values in `resource_usage.disk.peak_breakdown`
to check `peak_bytes` before rounding. **Other** includes unclassified
storage and files linked across categories, counted once. If details
are missing, use the recorded total. A later reading cannot recover
the composition of an earlier peak.

In JSON, find `memory` and `disk` under `resource_usage`. Each
`peak_bytes` value is in bytes. Check `coverage` separately for each.
Even with `sampled`, a short spike can fall between observations.
With `partial` (**Partial coverage**), some observations are missing.
With `unavailable`, there was no valid reading. Only an explicit zero
means a measured zero. Gaps leave verdicts unchanged. Allow extra room
for your next run.

Older reports may lack peaks. If an older reader rejects a new JSON
report, update the reader and reopen the original file.

## Investigate a finding {#investigate}

In **Scenario × Gate**, find the `QLT-001` row and the `vet` column. The cell gives that gate's verdict. Another gate can miss the same defect even when the scenario is `BLOCKED`.

<TaskTabs section="investigate">
<div data-interface="web">

Open **Details** in **Scenario results**. Match the gate named in **Evidence** to its entry in **Gate runs**.

[Try the filters in the demo](./web-filters.md) to see how a gate’s verdict can differ from the scenario result.

</div>
<div data-interface="cli">

Find the same ID under **Scenarios**. Read **Evidence** and **Recommendation**.

</div>
</TaskTabs>

Compare the file and rule with the expected evidence for
[QLT-001](./catalog.md#qlt-001). Here the **Rule** field shows the
matching message fragment `unreachable code`.
The findings count alone cannot confirm a match. For the `QLT-002`
miss, follow the recommendation to enable `unused-parameter` in
`revive` and repeat the assessment with the updated gate.

## Save and reopen a report {#saved}

Keep files private and outside the project. They contain project and
finding details and never expire.

<TaskTabs section="saved">
<div data-interface="web">

Choose **Download JSON** or **Download HTML** before the
**Available until** time. Only the original browser session has access,
by default for 24 hours after completion. Viewing does not extend it.
A server restart or lost cookie can end it earlier.

On **Home**, choose **Open JSON report** and select or drop the file.
It stays in tab memory without upload. Reopen it after leaving or
refreshing the page, even after online access expires.

</div>
<div data-interface="cli">

For your next `gateproof scan`, choose `--format json` or
`--format html`. Redirect stdout to a new file in a private directory.
Check stderr for write errors.

With `gateproof` on your PATH, run `gateproof report report.json`
from the file's directory. Use a regular file. The CLI rejects symlinks.
Add `--format json` for JSON output.

</div>
</TaskTabs>

**JSON** opens without rerunning project commands. Use one complete
UTF-8 file, schema 1 or 2, up to 64 MiB. Schema 1 coverage counts only
started scenarios and gate verdicts or completeness details may be missing.

**HTML** works offline in a browser with JavaScript enabled. Open only
trusted files. Choose **Download JSON** inside the report to use either
JSON reader.

**File rejected?** Check permissions, size and schema. For a truncated
file, download a fresh copy while access lasts. If Web says the report
is too complex, try the CLI on the same JSON.
