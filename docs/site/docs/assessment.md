---
id: assessment
slug: /assessment
title: Run an assessment
description: Choose a local Go module or a Git revision, select scenarios, track progress and confirm the outcome in the CLI or Web.
---

Use the CLI for local changes. For a Git revision, use the CLI or an
approved Web server. The commands assume `gateproof` is on your `PATH`.
Otherwise substitute the path to your binary, such as `"$lab/gateproof"`
in the [quick start](./quick-start.md) shell.

> **Gates run natively** with the host account's permissions. Review the
> project, revision and commands. Use a trusted host where gates have no
> access to credentials or production systems.

## 1. Choose the source {#source}

**Local CLI.** `gateproof scan` uses the current directory. Pass a path to
use another one. The snapshot includes modified and untracked files, even
those ignored by Git. GateProof skips links and names such as `.git`
and `.env`. It does not check file contents for secrets during capture.
Keep secrets and reports outside the project. The report identifies the
snapshot by a SHA-256 hash of paths and contents.

**Git.** Use a direct HTTPS URL without credentials. Choose a branch, tag
or full commit SHA, or omit the ref for the default branch. The report
records the resolved commit. To repeat a run, use that SHA if the server
allows it.

**CLI** accepts public repositories. Replace the sample URL and `main`
with the source and ref you reviewed. The required `--trust-remote` flag
authorizes native execution. Check the settings below before running it.

```sh example=assessment-git
gateproof scan https://code.example/project.git \
  --ref main --trust-remote
```

**Web** accepts public and private repositories approved by the server.
The server handles private access. Choose **Set up an assessment**, then
**Set up project**. Enter the URL and optional ref. Choose **Inspect
project** and check the commit SHA.
If access is denied, verify the repository and ref with the operator.

## 2. Choose one Go module {#target}

Use [`.gateproof.yaml`](./configuration.md) at the project root or adapt the
[minimal configuration](./quick-start.md#project). Each `go.mod` identifies
a module. GateProof skips `vendor` and directories whose names start with
a dot when looking for modules. Declared targets limit the choices and supply their IDs. Otherwise
the root ID is `go:.` and a nested ID looks like `go:services/api`.

- **CLI** uses the only eligible target automatically. If several match,
  rerun with `--target` and one of the listed IDs. Use `--config FILE`
  to replace the root configuration. Validate the same file with
  `gateproof validate --config FILE`.
- **Web** uses the repository file when available. **Use my YAML** sends
  the full replacement to the server on validation. Omit secrets. Select
  a target and choose **Validate configuration**. If the IDs changed,
  choose **Clear target**, validate to refresh the list, select one and
  validate again.

## 3. Select scenarios {#selection}

[Browse the scenario catalog](./catalog.md) to choose IDs by category and check their prerequisites.

- `standard` is the default. It excludes optional scenarios even if named.
- `extended` includes the full catalog.
- `custom` starts with the full catalog and requires at least one category
  or ID to include.

Inclusions keep matches for **any** listed category or ID in the profile.
Exclusions win. If nothing remains, remove an exclusion or widen the
profile. GateProof checks applicability during the run.

**CLI.** Any `--profile` or scenario filter replaces the entire YAML
selection. Filters alone start from `standard`. The file must still be
valid. From a project root with one target, this example selects
`QLT-001` and `QLT-002`.

```sh example=assessment-local
gateproof scan . --profile custom \
  --include-category QLT --exclude-id QLT-003 \
  --parallel 2
```

**Web.** Choose **Load catalog** to change the selection. Select a profile
to replace the file's selection or **Use configuration** to restore it.
After each edit validate again. Check the SHA, target, scenarios, gates
and limits under **Effective settings**.

## 4. Launch and follow progress {#run}

Both interfaces run one scenario at a time by default. The CLI accepts
`--parallel` values of 1–32. The example runs up to two scenarios in
parallel. In Web the operator sets the limit per assessment (1–8).

- **CLI** — Run your [scan command](./cli.md#scan). Follow progress on
  `stderr`. Check the revision, target and scenarios in the report on
  `stdout`.
- **Web** — Save a copy of any edits. Launching clears the draft even
  if refused. Review the warning, confirm trust and choose **Launch
  assessment**. Follow the stage, completed count and masked logs.

If you see `BASELINE_FAILED`, a gate failed on the unchanged project.
Fix that failure and retry. No defect was injected.

## 5. Stop or confirm the result {#stop}

- **CLI** — Press Ctrl+C and wait for cleanup. A cancelled scan returns
  exit code `130`.
- **Web** — If launch is uncertain or updates pause, choose **Check status**.
  Reload the progress page in the same browser to resume viewing the run
  while access lasts.
  Closing the page leaves the run active. Choose **Cancel assessment** to
  stop it. If cancellation is unconfirmed, check the latest state and
  retry cancellation if still active.

Look for `CANCELLED` to confirm cancellation. A run can finish first
with `COMPLETED`. In Web, choose **Open report** when available. A stopped
run may have a partial report or none. Save results by the time shown
under **Available until**.

[Read the report and check the evidence](./reports.md#example)

[Back to assessments and reports](./index.md)
