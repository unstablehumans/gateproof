# GateProof source and workspace architecture roadmap

## Track S

A developer runs GateProof on a local working tree and continues editing
while the assessment runs. Capture the selected files once, keep that
revision stable and give each gate a clean working directory. Prioritize
Linux without elevated privileges, preserve macOS support and keep
OS-specific operations behind internal interfaces.

This track prepares the source and workspace contracts for
[issue #101](https://github.com/unstablehumans/gateproof/issues/101).
It covers Local and Remote Git. The issue stays open for future providers.
The [product requirements](gateproof-mvp-requirements.md) (§§5, 7–9,
11–12, 18 and 23) and [implementation roadmap](implementation-roadmap.md)
continue to govern assessment behavior and development workflow.

## Sequence

Read the [Track S target architecture](../developer/source-workspace-architecture.md)
for the assessment lifecycle, ownership rules, design decisions and
verification points for each change.

Start after the archived [dependency cache change](../../openspec/changes/archive/2026-12-17-share-dependency-cache-across-gates/proposal.md).
Keep one Track S change active from planning through archive. Each change
needs a separate approved and merged OpenSpec planning PR before its
implementation PR. Sync the specifications and archive the completed change
in that implementation PR. Start the next change only after it merges.

- [x] S01. [`introduce-replayable-mutation-plans`](../../openspec/changes/archive/2026-12-17-introduce-replayable-mutation-plans/proposal.md) — validate one defect and replay it independently for each gate.
- [x] S02. [`introduce-disk-backed-source-snapshots`](../../openspec/changes/archive/2026-12-17-introduce-disk-backed-source-snapshots/proposal.md) — capture once on disk and stream files into private workspaces.
- [x] S03. [support-scoped-project-sources](../../openspec/changes/archive/2026-12-17-support-scoped-project-sources/proposal.md) — let users select the part of a repository needed for assessment.
- [x] S04. [introduce-bounded-workspace-pool](../../openspec/changes/archive/2026-12-17-introduce-bounded-workspace-pool/proposal.md) — limit simultaneous copies and schedule work within the disk budget.

Track S owns source capture, mutation replay and workspace provisioning.
Coordinate shared engine and language contracts, CLI configuration, Web
review and execution with their owners before editing. Preserve existing
report and API semantics. Identify reader-visible changes in each proposal
and include verified English and Russian guides in the implementation PR
under the [documentation workflow](post-mvp-roadmap.md#documentation-in-feature-prs).

## Non-functional requirements

### NFR-01 — Bounded resource consumption

Control peak disk use per assessment from acquisition through cleanup.
Account for temporary Git data, the snapshot, active and retiring copies,
scratch space and assessment-owned caches. Track persistent host caches
separately. Project configuration cannot raise host limits.

Reserve space before admitting work. If one workspace cannot fit, report
the resource failure before starting a gate. Stop admitting work on budget
exhaustion, preserve the failure cause and report cleanup failures. Native
processes can write between measurements. A software budget cannot enforce
a hard filesystem quota on arbitrary gate writes.

Avoid retaining complete project contents in memory. Measure peak memory
as total bytes increase at fixed file count and maximum file size. Track
metadata growth as file count increases separately.

### NFR-02 — Assessment time and parallelism

Reduce time spent reading unrelated files, preparing workspaces and
repeating validation. Keep independent scenarios running concurrently
when host limits and space permit. Preserve sequential execution by default,
selection order in reports and the same verdicts for deterministic fixtures.

S01 acceptance covers correctness and isolation. Git retains the pre-S01
revision `7eb57cc` for any later performance comparison.

For S02–S04, define the reference revision, workload and regression
criteria in each planning PR. Run paired comparisons on unprivileged
Linux and publish results and numeric limits in the implementation PR
before merge. Record both full SHAs and use identical exported inputs,
hardware, filesystem, tool versions, cache conditions, gates and scenario
selection. Use synthetic fixtures
within acquisition limits, including many small files, fewer large files
and a monorepo with a small selected subtree. Compare one worker with
multiple workers. Record cold and warm runs separately.

Measure end-to-end time, capture, queue wait, workspace creation, validation,
gate execution, cleanup, peak concurrent copies, peak disk occupancy,
cumulative bytes copied and peak resident memory. Count temporary native
executor copies in peak occupancy and cumulative I/O. Derive numeric
thresholds from the reference measurements using the planned criteria.
A slot limit bounds simultaneous copies. Streaming copy still writes the
selected tree on every use, so measure cumulative I/O separately from
peak space.

## Change boundaries and acceptance

### S01 — Replay one validated mutation

After a successful baseline, generate one immutable plan per applicable
scenario, bound to the captured input and target. Keep the current add-only
operations and synthetic secrets. Separate generation from replay so future
generators can supply fixed changes without being called once per gate.

Apply the plan in a private validation workspace. Check defect presence and
language validity once, then release that workspace before requesting a gate
workspace. For each gate, recreate the clean input and replay the same plan.
Reject a replay mismatch before running the gate. Preserve the distinction
between INVALID mutations and execution errors. The engine needs no operation
to fork a modified directory.

Verify all 24 scenarios against existing controls. A gate that edits, deletes
or auto-fixes files must leave later gates unaffected. Keep existing evidence
and verdict rules. Verify that preparation and validation cannot silently
change the inputs required by subsequent gates. Prepare dependencies once
per assessment and preserve the existing cache policy. Discard writes
confined to disposable internal command copies, including manifest and
checksum repairs. Continue after successful commands that make such
writes. Protect the original capture and supply its files unchanged to
baseline gates. Preserve FAILED for preparation errors and
BASELINE_FAILED for unsuccessful baseline gates.

### S02 — Capture an immutable disk snapshot

A source session resolves the input and supports reading configuration
before capture. Local includes selected uncommitted and untracked files.
Keep the stable path-and-content identity. Remote Git pins the actual commit
and preserves authorization, credential isolation and transfer and expansion
limits. Bound memory during pack ingestion and delta resolution as well as
during final file extraction.

Store the private snapshot outside the original project on disk. Use
bounded streaming copy for both providers. The workspace manager owns
allocation, containment checks and cleanup. Allow a future provider to
supply native workspace creation and release under the same guarantees.
Keep provider commands and platform details out of the engine.

Verify that editing or removing the original after capture cannot change
assessment inputs. Test unsafe entries, cancellation, partial writes and
cleanup failures. Preserve Web review and launch revalidation. Release
temporary snapshots on rejected launches, queued cancellation and session
expiry as well as normal completion.

### S03 — Select source paths before capture

Add optional `source.include` and `source.exclude` lists of explicit
repository-relative files and directories. Preserve existing behavior when
omitted. Keep relative paths and distinguish the available source tree from
the mutation target and each gate's working directory. Include supporting
libraries and tool configuration explicitly.

Read the effective configuration before walking the selected tree. Bind
the configuration used for selection to the captured input. Apply exclusions
after inclusion and preserve mandatory safety filters. Reject unsafe paths
and report missing required inputs. Test CLI and Web configuration precedence,
including a changed local configuration or a moved Git branch.

Prove that Local skips unrelated subtrees without reading their contents.
For Git, materialize only selected files. Full pack transfer may still be
necessary and remains subject to acquisition limits.

### S04 — Bound workspace allocation

Give each operation an exclusive slot for preparation, validation or one
gate. Collect results and stop child processes before cleanup. Reuse a slot
only after removing its private directory. Create a fresh tree on the next
acquisition. Retire a slot on cleanup failure and keep its remaining disk
use in the budget.

Include native executor copies in the slot count and disk reservations
through cleanup. Transfer the verified tree to each internal command
and restore the caller's inputs in the same slot. Prevent nested waits
for capacity and test one-slot progress through toolchain probing,
dependency preparation and mutation validation. Verify that disposable
writes remain isolated.

Combine the trusted scenario limit with available slots and disk reservations.
Release each slot before waiting for another. Test one-slot progress,
multi-worker execution, cancellation while waiting, disk exhaustion and
failed cleanup. Compare peak occupancy and elapsed time with the Linux
baseline. Report any throughput loss when space forces lower concurrency.

## Deferred work

New VCS providers, Windows implementation, copy-on-write and overlay
filesystems, incremental resets, automatic dependency discovery, changes to
existing source files, LLM and AST generation, parallel gates within a
scenario and scoring automatic fixes remain outside Track S. Each scenario
continues to assess one defect independently.
