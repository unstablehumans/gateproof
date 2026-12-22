---
id: assessment
slug: /assessment
title: Run an assessment
description: Choose a local Go module or a Git revision, select scenarios, track progress and confirm the outcome in the CLI or Web.
---

import TaskTabs from '@site/src/components/TaskTabs'

Use the CLI for local changes. For a Git revision, use the CLI or an
approved Web server. New to Web? [Start with the demo](./web-start.md).

> **Gates run natively** with the host account's permissions. Review the
> project, revision and commands. Use a trusted host where gates have no
> access to credentials or production systems.

## 1. Choose the source {#source}

**Git.** Use a direct HTTPS URL without credentials. Choose a branch, tag
or full commit SHA, or omit the ref for the default branch. The report
records the resolved commit. To repeat a run, use that SHA if the server
allows it.

<TaskTabs section="source">
<div data-interface="web">

Web accepts public and private repositories approved by the server.
The server handles private access. Choose **Set up an assessment**, then
**Set up project**. Enter the URL and optional ref. Choose **Inspect
project** and check the commit SHA.
If access is denied, verify the repository and ref with the operator.

</div>
<div data-interface="cli">

The commands assume `gateproof` is on your `PATH`.
Otherwise substitute the path to your binary, such as `"$lab/gateproof"`
in the [quick start](./quick-start.md) shell.

**Local project.** `gateproof scan` uses the current directory. Pass a path to
use another one. The snapshot includes modified and untracked files, even
those ignored by Git. GateProof skips links and names such as `.git`
and `.env`. It does not check file contents for secrets during capture.
Keep secrets and reports outside the project. The report identifies the
snapshot by a SHA-256 hash of paths and contents.

**CLI** accepts public repositories. Replace the sample URL and `main`
with the source and ref you reviewed. The required `--trust-remote` flag
authorizes native execution. Check the settings below before running it.

```sh example=assessment-git
gateproof scan https://code.example/project.git \
  --ref main --trust-remote
```

</div>
</TaskTabs>

## 2. Choose one Go target {#target}

Use [`.gateproof.yaml`](./configuration.md) at the project root.
Without declarations the list contains modules with a `go.mod`,
skipping `vendor` and directories starting with a dot. The root ID is
`go:.` and a nested ID looks like `go:services/api`. With declarations,
the list contains only the configured IDs. Try the
[service example](./configuration.md#targets) with ID `api`.

<TaskTabs section="target">
<div data-interface="web">

Web uses the repository file when available. **Use my YAML** sends
the full replacement to the server on validation. Omit secrets.

For the service example, choose **Clear target** if inspection selected
a module. Choose **Validate configuration** without a target to refresh
the list. Select `api` at `service1`, validate again and check the vet
gate under **Effective settings**.

When validation allows extra paths, enter `service1/cmd` in **Target directory**
and validate again. Check the directory of each gate before launching.

</div>
<div data-interface="cli">

From the repository root run `gateproof scan --target api` for the
service example. Keep the root as the source so the scan can read
the parent manifest. Confirm the report lists `api` at `service1`.
The CLI selects a sole eligible target automatically. If the ID is
unknown or several targets are available, retry with one listed ID.

Alternatively, run `gateproof scan --target-path service1`. The same
`api` checks apply. Passing `service1` as the source would omit the parent
manifest. For an unlisted package check the [path policy](./configuration.md#common).

Use `--config FILE`
to replace the root configuration. Validate the same file with
`gateproof validate --config FILE`.

If the file is missing, adapt the [minimal configuration](./quick-start.md#project).

</div>
</TaskTabs>

## 3. Select scenarios {#selection}

[Browse the scenario catalog](./catalog.md) to choose IDs by category and check their prerequisites.

- `standard` is the default. It excludes optional scenarios even if named.
- `extended` includes the full catalog.
- `custom` starts with the full catalog and requires at least one category
  or ID to include.

Inclusions keep matches for **any** listed category or ID in the profile.
Exclusions win. If nothing remains, remove an exclusion or widen the
profile. GateProof checks applicability during the run.

<TaskTabs section="selection">
<div data-interface="web">

Choose **Load catalog** to change the selection. Select a profile
to replace the file's selection or **Use configuration** to restore it.
After each edit validate again. Check the SHA, target, scenarios, gates
and limits under **Effective settings**.

</div>
<div data-interface="cli">

Any `--profile` or scenario filter replaces the entire YAML
selection. Filters alone start from `standard`. The file must still be
valid. From a project root with one target, this example selects
`QLT-001` and `QLT-002`.

```sh example=assessment-local
gateproof scan . --profile custom \
  --include-category QLT --exclude-id QLT-003 \
  --parallel 2
```

</div>
</TaskTabs>

## 4. Launch and follow progress {#run}

Both interfaces run one scenario at a time by default. After the baseline
passes, GateProof starts scenarios in selection order as working copies
and [temporary storage](./safety.md#storage) become available. Actual
concurrency can be lower than the configured maximum.

<TaskTabs section="run">
<div data-interface="web">

The operator sets how many scenarios can run in parallel per assessment (1–8).

Save a copy of any edits. Launching clears the draft even
if refused. Review the warning, confirm trust and choose **Launch
assessment**. Follow the stage, completed count and masked logs.

During `BASELINE`, **Current gate** identifies the command running on the
unchanged project. During `RUNNING`, read each gate beside its scenario
ID. Two scenarios can run the same gate. An ID alone means there is no
confirmed running command for that scenario, for example during preparation.

Compare current and peak **Memory (RSS)** and **Disk** values.
These refresh once per second, separately from the log. If the
connection drops, current readings can disappear. After reconnecting,
check the latest readings and retained peaks.

Expand **Current disk usage** under **Disk**. Compare the source acquisition
and snapshot rows with the workspaces and executor copies. If the total
keeps rising as scenarios finish, check the private dependency and build
caches separately. Watch temporary files as commands finish. **Other**
includes unclassified files and hard links shared across categories.
The rows show exact bytes while the summary may round the total.

If the breakdown is unavailable, you can still use a visible total.
Wait for the next update or reconnect. A missing row set gives no
evidence that a cache is empty.

Read **Masked logs** from top to bottom. Times are in UTC. Look for
the mutation, command start and end, then the gate result with its
duration and exit code when available. Exit code `1` alone does not
prove detection. Wait for the scenario verdict. If a command failed
to start, check the gate configuration with the operator.

Scroll up or choose **Pause scrolling** to inspect earlier entries.
The run continues. Tab to **Follow latest** and press Enter to return
to the end. Only the latest 100 summaries are kept. A notice appears
when older entries are omitted. Changing language keeps the run open.

</div>
<div data-interface="cli">

Set `--parallel` to a value from 1–32. The example runs up to two scenarios in parallel.

Run your [scan command](./cli.md#scan). Follow progress on
`stderr`. Check the revision, target and scenarios in the report on
`stdout`.

To keep [observed peaks](./reports.md#resources), add `--format json`
and redirect `stdout` to a new file outside the project. The terminal
does not display live resource readings.

</div>
</TaskTabs>

If you see `BASELINE_FAILED`, a gate failed on the unchanged project.
Fix that failure and retry. No defect was injected.

## 5. Stop or confirm the result {#stop}

<TaskTabs section="stop">
<div data-interface="web">

If launch is uncertain or updates pause, choose **Check status**.
Reload the progress page in the same browser to resume viewing the run
while access lasts.
Closing the page leaves the run active. Choose **Cancel assessment** to
stop it. If cancellation is unconfirmed, check the latest state and
retry cancellation if still active.

Choose **Open report** when available and save results by the time shown under **Available until**.

</div>
<div data-interface="cli">

Press Ctrl+C and wait for cleanup. A cancelled scan returns
exit code `130`.

</div>
</TaskTabs>

Look for `CANCELLED` to confirm cancellation. A run can finish first
with `COMPLETED`. A stopped run may have a partial report or none.

[Read the report and check the evidence](./reports.md#example)

[Back to assessments and reports](./index.md)
