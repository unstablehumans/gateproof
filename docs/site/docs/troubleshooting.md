---
id: troubleshooting
slug: /troubleshooting
title: Troubleshooting
description: Diagnose Git access, setup errors, failed gates, stalled assessments and missing reports in GateProof CLI and Web.
---

Start with the first step that failed. Before retrying, check that the
[project and host are safe to use](./safety.md). For unexpected verdicts,
see the [FAQ](#faq) and [glossary](#glossary).

## GateProof cannot open the repository {#source}

Check the [Git URL and ref](./assessment.md#source). Use a direct HTTPS
URL without credentials and a branch, tag or full commit SHA.

- **CLI** accepts public repositories. Supply `--trust-remote` only after
  reviewing the revision and commands. Confirm the SHA in the report.
- **Web** requires server approval. If access is denied, confirm the
  repository and revision with the operator. Choose **Inspect project**
  again and verify the SHA before launching.

## Setup fails or the target is missing {#setup}

**Web keeps showing “Access ended” during inspection.** Enter the URL
and choose **Inspect project** again. If that fails, try another browser
profile. If both profiles fail, ask the operator to check server availability.

An older mock API on `127.0.0.1` may have left a cookie that interferes
with the local server even on a different port. In browser developer tools,
open cookie storage for `127.0.0.1`. Remove only `gateproof_session` with
path `/api/v1` if present. Keep the cookie at `/` and all other site data.
Inspect the project again and check the resolved commit SHA.

**No target or several choices.** Check each declared directory
and look for a valid `go.mod` there or in a parent inside the project.
In the CLI, pass one eligible ID
with `--target`. In Web, choose **Clear target**, then
**Validate configuration**. Select a listed target and validate again.

**Invalid configuration.** [Check the YAML](./configuration.md#validate).
Run `gateproof validate` with the same file as the scan. Static validation
cannot confirm that a tool is installed. In Web, ask the operator about
any policy refusal. After validation, check the target and gates under
**Effective settings**.

**A required source path or gate directory is missing.** Check the
[include and exclude lists](./configuration.md#source) against the exact
revision. Include a permitted file under every named root and keep each
declared module's `go.mod` and the files that give its gate directories
that layout. Check exact case and remove exclusions that hide needed
inputs. In the CLI, `validate` can succeed even when a scan exits `2`
for missing files. In Web, validate the corrected configuration again.

**Source filters could hide a module.** Selecting only `go.mod` and
`services/api` leaves `services/go.mod` unaccounted for.
[Include the whole directory](./configuration.md#targets) `services`,
keep the root manifest and dependencies, then retry.

**Web requests a fresh review.** Reopen the setup, inspect the intended
revision and validate the chosen YAML again. If the branch advanced and
you want the earlier revision, enter its full SHA in **Git ref**.

If `--target-path` fails, remove any `--target` flag. Check spelling, case,
the [active policy](./configuration.md#common) and available shared gates.
Use a listed ID for ambiguous paths. Rename a declaration that collides
with a generated ID. In Web, clear the path and validate again after edits.

## The run stops before injection {#baseline}

If the CLI or Web reports `FAILED` during dependency preparation, check
module availability and local `replace` paths. Temporary edits to `go.mod`
and `go.sum` during downloads never reach baseline gates. If Go reports
a missing checksum, verify dependencies in a trusted copy, save the
reviewed changes in the project and rerun on the updated revision.

`BASELINE_FAILED` means a gate failed on the unchanged copy. No defect
was injected. Under **Baseline**, find the unsuccessful gate and check
its exit code and errors.
On a [disposable copy](./gates.md#retry), check the reviewed command,
working directory and output format. Fix the underlying failure or
adapter settings. Retry and confirm every baseline gate succeeds.

Selecting `service1` still prepares dependencies for its whole module.
Resolve local `replace` paths from the nearest `go.mod` directory and
include those dependencies in the snapshot. If a repository gate runs
`go vet ./...` from the root and fails in `service2`, fix that package.
For a service-only check, declare the command under the `service1`
target's `gates`. Confirm the gate list meets your team's requirements.

## Progress stalls or a gate fails {#execution}

**Web stopped updating.** Choose **Check status** before launching
another run. Closing the tab leaves the assessment running.
[Cancel explicitly](./assessment.md#stop) and look for `CANCELLED`
if you need to stop it. The run may finish first.

**`TIMEOUT` or `ERROR`.** Check which gate or stage stopped. For a
timeout, compare the gate and [assessment limits](./configuration.md#limits).
For a gate error, check tool availability and whether the adapter can
read its output. Correct the cause and retry. Confirm the affected
scenario now has a [reliable verdict](./reports.md#verdicts).

If GateProof cannot reproduce the validated files exactly, it skips that
command and records `ERROR` for the gate. Other gates may still detect
the defect. Check access to temporary storage and retry. Confirm that
every gate for the scenario finished without an execution error.

## Temporary storage is unavailable or cleanup failed {#storage}

Storage exhaustion stops the assessment. In the CLI, look for exit code 4
and read the diagnostic on standard error. Keep any available partial report
and rerun after resolving the storage problem.

- **CLI** — Check free space and write access in the system temporary
  directory. On Linux and macOS, set `TMPDIR` to an existing private
  writable directory outside the project if you need a different volume.
  Try fewer concurrent scenarios with `--parallel 1` to reduce peak
  temporary use. For a local scan, keep the checkout available until
  capture finishes.
- **Web** — Ask the server operator to check write access and disk space
  for both Git acquisition and working copies. Choose **Check status**
  for an existing run. After an unsuccessful launch, inspect the project
  again, validate the configuration and confirm the reviewed SHA before
  retrying.

If cleanup failed, wait until the run and its commands have stopped.
Ask the operator or the owner of the temporary directory to check it for
leftover assessment data before retrying. Keep any available report for
diagnosis and verify that the next assessment reaches a terminal status.

## The report is missing or will not open {#results}

**Access ended** in Web? A saved copy still works. Without one, an
expired report cannot be recovered. A new assessment gives a new result.

**File rejected.** Check for one complete UTF-8 JSON report, schema 1
or 2, up to 64 MiB. If truncated, download it again while access lasts. In
trusted standalone HTML, choose **Download JSON** first. Open the
[local copy](./reports.md#saved) with `gateproof report report.json`
or **Open JSON report** in Web. Confirm the assessment ID.

## Frequently asked questions {#faq}

**Does the injected defect change my checkout?** GateProof adds it to
a disposable copy. Commands still run with the host account's permissions.
[Review them first](./safety.md#host).

**Can I read a result without giving Web access to the project?**
Yes. [Open a saved JSON report](./reports.md#saved) locally in the CLI
or browser. You do not need a new scan.

**Why did the scan exit with `0` despite `MISSED`?** Without a minimum
prevention rate, misses alone do not fail a scan. See [exit codes and thresholds](./ci.md#exit-codes).

**Why did a selected scenario get `NOT_APPLICABLE`?** The module did not
meet a prerequisite. Check the [catalog examples](./catalog.md#examples)
and select a module that meets the requirements.

## Glossary {#glossary}

- [Target](./assessment.md#target) — the directory selected for assessment.
- [Gate](./gates.md) — a configured command and rules for reading its result.
- [Baseline](#baseline) — gate runs on the project before any defect is added.
- [Scenario](./catalog.md) — a known defect with prerequisites and expected evidence.
- [Evidence](./reports.md#investigate) — a new finding matching the injected defect.

[Back to assessments and reports](./index.md)
