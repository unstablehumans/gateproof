# Track O — Assessment progress and resource usage

Help users see which checks are running, understand pauses during an
assessment and estimate how much memory and disk space a comparable run
will need. This [post-MVP track](post-mvp-roadmap.md) builds on the
[Web execution and reporting milestones](implementation-roadmap.md)
and [Track S workspace accounting](source-workspace-roadmap.md).
Preserve [product requirements](gateproof-mvp-requirements.md) §§8–9,
11, 13–14, 16–18 and 21–23.

## Delivery order

- [x] O01. `improve-assessment-execution-progress` — show active work and
  a detailed, recoverable Web execution log.
- [x] O02. `add-assessment-resource-usage` — show live assessment totals
  in Web and retain peak memory and disk usage in the shared report.
- [x] O02 follow-up (#169). `add-assessment-disk-breakdown` — show current
  disk categories in Web and retain the composition at the first
  observation of the highest disk total in the report.

Keep one change active from planning through
archive. Begin O02 planning only after the O01 implementation PR merges.
For each milestone, review the current code and specifications, then submit
the OpenSpec proposal, design, spec deltas and tasks in a planning PR.
After approval and merge, implement in a separate PR. Sync the specs,
archive the change and update this checklist in that implementation PR.

## O01 — Follow an assessment in Web

Keep current work visible alongside the right-hand execution log. During
baseline, identify the running baseline gate. During scenario execution,
pair each active scenario ID with its own current gate. Two scenarios can
run the same gate concurrently. Show a scenario without a gate while it
is being prepared. Clear finished work even if the run is interrupted.

The engine already emits scenario starts and completions and gate
completions. Add a reliable gate start signal. Carry current activity
through the runner and backend into the status snapshot so a refresh
or reconnect can restore it even after older log entries expire.

Record timestamped, localized summaries of preparation, baseline,
scenario starts, mutation application, gate starts and finishes, scenario
verdicts, cleanup and report availability as each is confirmed. Include
the gate name, baseline or scenario ID, and recorded duration and outcome
on completion. Keep gate exit status distinct from the evaluator's verdict.
A nonzero exit alone cannot establish detection.

Keep the latest 100 masked summaries with a truncation indicator. Follow
new entries until the reader scrolls back and let them resume following.
Exclude raw commands, arguments, process output, paths and secrets.

Verify a slow baseline, concurrent scenarios, a gate that fails to start,
baseline failure, cancellation and timeout. Check that refresh and replay
restore the correct active pairs without stale work or duplicate entries.

## O02 — Measure one assessment

### Agreed measurement scope (option C)

Measure the whole individual assessment, including parallel work. Exclude
the shared Web service, unrelated processes, other assessments and
persistent host caches.

| Resource | Include in the assessment total |
| --- | --- |
| Memory | The assessment engine and runner, gate processes and their descendants, including tools they launch |
| Disk | Assessment-owned acquisition data, source snapshot, workspace and native executor copies, scratch files and private caches |

Show current and peak values for both resources in Web during execution.
Refresh the display once per second and keep samples out of the execution
log. Restore the latest values and peaks on reconnect. Keep interactive
CLI progress unchanged.

Show peak memory and peak disk usage in Report Overview. Preserve both
through the shared versioned report, JSON export and import, and standalone
HTML. Keep older reports readable. Retain observed peaks in partial reports
when available and distinguish incomplete coverage from a measured zero.

### Measurement and verification

Compute each peak from concurrent assessment totals. Summing individual
process or workspace peaks can overstate demand when they occur at
different times. Distinguish observed disk occupancy from reserved capacity
and cumulative bytes written. Reuse Track S observations where suitable.
Preserve existing disk budget enforcement and cleanup behavior.

During O02 planning, define the memory measure, sampling interval,
measurement boundaries from acquisition through cleanup, and handling of
shared pages and short-lived children on Linux and macOS. Document any
coverage gaps. Label sampled peaks as observed values. If measurement
fails, show the affected metric as unavailable and preserve assessment
verdicts. Keep collection local and scoped to the authorized run.

Verify with synthetic child processes and temporary files, overlapping
and staggered peaks, two simultaneous assessments, interrupted runs and
missing samples. Compare the final observed peaks across Web, JSON and
HTML. Check collection overhead on large workspaces.

Defer per-gate resource breakdowns. Optional ideas for later review include
trend charts, snapshot size and peak concurrent workspace count.

## O02 follow-up — Explain disk use

Expand the live disk total to see acquisition, source snapshot, workspaces
and executor copies, dependency caches, build caches, temporary files and
other owned storage. Count links across categories once in other. Keep
the total when detail is unavailable. Preserve the observed peak breakdown
in Report Overview, JSON, local import and standalone HTML.

## Shared contracts and guides

Coordinate engine events with Core, runner accounting with native execution
and workspace owners, status and event contracts with Backend and Web,
and report compatibility with the shared report owner. Keep the Web mock
and client aligned with the API. Verify each milestone against a real
runner in a trusted environment.

Update the EN/RU assessment workflow guides for both milestones and report
interpretation for O02. Follow the [feature documentation checks](post-mvp-roadmap.md#documentation-in-feature-prs)
and Web verification workflow, including keyboard access, both themes,
320 CSS pixel layouts, screenshot inspection and independent review.
