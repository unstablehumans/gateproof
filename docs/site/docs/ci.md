---
id: ci
slug: /ci
title: Run in CI
description: Keep a private JSON report, pass the scan status to your CI job and check whether GateProof confirmed a minimum prevention rate.
---

Use a CI job to ask whether your gates blocked enough of the injected
defects. Start with a known result so you can verify the job before
using it for your project.

> **Only run reviewed code on a trusted worker.** Gate commands run
> natively. Stop if the job has secrets, stored credentials or access
> to sensitive systems. [Check the execution environment](./safety.md).

## Set up one job {#job}

1. Use a dedicated Linux or macOS worker with a POSIX shell, Go 1.26,
   `go vet` and a trusted `gateproof` binary on `PATH`. No backend or
   interactive input is required.
2. For a rehearsal, follow the [quick start](./quick-start.md#compare)
   through the second run. Put the directory holding the binary on
   `PATH`. Start the step in `$lab/hello` with `go vet ./...` configured.
3. Set `REPORT_DIR` to a new absolute directory name under a private,
   writable parent outside the project. For the rehearsal, run
   `export REPORT_DIR="$lab/results"` in the same session. Use a fresh name
   on every attempt.

Run the following as a **separate shell step**. To try it locally,
save it outside the project and run it with `sh`. The final `exec`
replaces that shell so the job receives the scan's exit code.

```sh example=ci-job
set -eu
umask 077
mkdir "$REPORT_DIR"
gateproof validate >&2
exec gateproof scan --profile custom \
  --include-id QLT-001 --include-id QLT-002 \
  --min-prevention-rate 50 --format json \
  > "$REPORT_DIR/report.json"
```

Validation checks the configuration. The scan replaces its selection
with two scenarios. `vet` blocks `QLT-001` and misses `QLT-002`, so the
[prevention rate](./reports.md#metrics) is 50%. Expect exit `0`.

The report goes from stdout to `report.json`. Progress and diagnostics
stay on stderr. In your CI system, keep logs private and configure a
separate artifact step that also runs after failure. Keep the original
step status. If directory creation failed, skip artifact collection.
A file there could belong to a previous attempt.

Only retain a complete, readable file with restricted access
and a short retention period. A failed step can leave no file, an empty
file or a partial write. [Check the saved report](./reports.md#saved).

For your own project, review the revision and commands first. Install
the gate tools, [choose the target and scenarios](./assessment.md#selection)
and set a minimum appropriate for that selection. Configure your CI policy
separately if the job must block a merge.

For the [two-service example](./configuration.md#common), run from the root
and add `--target-path service2` to the scan step. Use a separate job and
report path per service. Keep the directory preview in stderr.

## Check the threshold {#threshold}

`--min-prevention-rate` takes a percentage from `0` to `100` without a
percent sign. GateProof compares the exact fraction. Two blocks out of
three (`2/3`) fall short of `67` even if the display rounds up.

- Change `50` to `50.01` in the example. The same result now exits `1`.
- Remove the option and its value. A miss alone leaves the status at `0`.
- With only `LEAK-002` on this module, every scenario is `NOT_APPLICABLE`.
  The scan exits `0` without a minimum and `1` even with a minimum of `0`.

Confirmation needs `COMPLETED`, at least one evaluated scenario and
complete results for all required work. A second gate timing out can
leave a reported 100% unconfirmed even when the first gate blocked the
only scenario.

When a minimum was requested, check `threshold.minimum_percent`,
`threshold.confirmed` and `threshold.reason` in the JSON report.
The reason distinguishes `confirmed`, `below`, `incomplete`, `no_results`
and `state` for a run that did not reach `COMPLETED`.

## Interpret the exit code {#exit-codes}

Check which command failed first. Directory creation, validation or
shell redirection can fail before `scan` starts.

If the CLI cannot write to stdout or stderr, it returns `4` even if
the run met its minimum. Check the output destination and available
space. Otherwise, configuration, terminal state and lack of credible
results take precedence over the threshold.

- **`2`** — Invalid options, configuration or target. [Check setup](./troubleshooting.md#setup).
- **`3`** — `BASELINE_FAILED`. [Fix the original check](./troubleshooting.md#baseline).
- **`130`** — Cancelled. Confirm the run stopped before starting another.
- **`4`** — Execution failed or timed out, or no scenario was evaluated despite applicable cases or unknown applicability. [Investigate the run](./troubleshooting.md#execution).
- **`1`** — The requested minimum was unconfirmed. Read the reason before changing a gate.
- **`0`** — The scan succeeded under the requested policy. Review completeness and misses too.

An individual gate's exit code belongs to that command. A successful
`gateproof report` only confirms that the viewer could read and display
the file. Neither replaces the scan status.
