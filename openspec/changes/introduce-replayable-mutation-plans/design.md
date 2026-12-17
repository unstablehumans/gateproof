# Design

## Context

At `7eb57cc`, `internal/engine/project.go` prepares dependencies after the toolchain. The Go implementation can invoke `go mod download`. The engine holds that workspace through the assessment and copies its files for baseline gates. Scenario workers start from the captured map. In `internal/app/composition.go`, `registryMutator.Mutate` renders, anchors, applies and calls the language module once. The engine keeps this directory alive while `snapshotWorkspace` reads it through `workspace.Files` for every gate. Thus the two paths can inherit different incidental writes. Rendering and full validation already happen once per scenario.

## Goals / Non-Goals

Implement [ADR-06 through ADR-08 and ADR-13](../../../docs/developer/source-workspace-architecture.md) with the existing Local and Git snapshots, workspace manager and scheduler. Keep the plan private to one scenario run. There is no serialized format, cross-assessment cache, new language API or workspace Fork operation.

## Decisions

### Establish the input boundary before scheduling

Use a scoped preparation helper in the engine. Keep discovery, gate authorization, toolchain, dependency preparation and applicability in their existing order. Compare the private tree with the capture after dependency preparation before applicability consumes it and again before release. On success retain only target facts, configuration, decisions and authorized cache effects. Release before baseline, including on early exits. Supply each baseline gate directly from the capture.

Treat added, changed or missing project files as drift. Fail preparation before gates if tools silently repair inputs. Copying repairs into later workspaces would change the assessed revision. Silently discarding them could make an offline gate fail for a different reason. Characterize complete and missing sums, vendoring and local replacements with trusted fixtures first. Keep Go-specific commands in the module, pinned proxy and cache policy unchanged, CLI host caches separate from Web job caches and private home and scratch outside the tree. Never repair the user's checkout.

### Separate generation from use

Replace the combined engine mutator port with a planner returning a scenario-local plan with context-aware application and validation operations. App composition resolves the implementation and module once. Reuse secret selection and rendering, validate raw target-relative paths before joining and freeze an ordered private copy of mutation.AddFile values. Strings hold fixed content. Give the language module a fresh path list and a read-only defect predicate over those values through language.Mutation. Keep Go package placement and native checks in ValidateMutation. The test language exercises the same boundary.

Pair the engine-owned capture with an assessment-local unique identity and revision. Compare that binding, target ID, language, canonical root, frozen target metadata and scenario ID and version against the current request before each application. Pass identity from the capture used to populate the copy independently of the plan. A branch name or target directory alone cannot identify the input. Keep mutable maps and slices private or copied. Drop references after the worker finishes. Never log plan bytes, file contents or credentials.

### Make replay independently checkable

Preflight the whole list for unsafe components, duplicate or overlapping paths, links, non-directory ancestors and existing entries. Account for filesystem aliases on supported volumes. Use rooted exclusive creation with private permissions even after preflight. The current general Workspace.WriteFile can truncate an existing path. On a race, cancellation or partial write discard the whole private copy. Never retry by overwriting.

Create each workspace from the same snapshot with the existing manager. Verify regular-file paths and bytes against the snapshot plus planned additions after application, and again after validation before accepting its result. Walk via checked root handles and workspace.OpenRegular, reject unsafe entries, compare in cancellable chunks and check for missing names. Avoid constructing another full tree map for comparison. File identity here follows snapshot path and content semantics. The exclusive private directory and supervised tool lifetime are essential. These checks do not sandbox hostile native processes.

### Scope ownership and outcomes

A worker generates once, applies once for validation and calls the module once. Preserve evaluator.ValidationVerdict for genuine invalidity on unchanged inputs. Operational failure or drift yields scenario ERROR. Finish validation release before entering the gate loop. For each gate create from the snapshot, apply and verify without invoking the planner or validator, then run and collect adapter outputs including report files before release. Regeneration risks changing the defect. Copying the validation tree would retain accidental writes. Batch and Hybrid execution lose per-defect attribution.

Route replay errors through the existing named gate failure and progress path. Never synthesize successful exits or findings. Continue after local failures with fresh copies. Keep gate-name baseline correlation, target-anchored evidence, aggregation, completeness and report ordering unchanged. A silent edit has no evidentiary value. No gate may observe an earlier fix.

Check context before allocations, writes and command launch. Preserve completed results. Stop supervised processes before disposing of directories. Use the existing independent bounded cleanup context, join release failures with the primary cause, stop admissions on cleanup failure and drain workers before terminal progress. Keep cancellation and deadline precedence. Preserve manager rollback for partial creation.

## Risks / Trade-offs

- Input drift can expose projects with incomplete dependency metadata → document the failing phase and how to prepare a complete trusted revision before rerunning. Cover CLI and Web in both languages.
- Full verification costs reads → compare it with the existing per-gate directory walk. Cumulative writes still include every clean copy. No throughput improvement is assumed.
- Parallel workers can retain multiple maps → retain current worker limits and measure memory separately from disk. No disk budget or pool in S01.

### Linux comparison protocol

No Linux measurements are available in this plan. Before implementation attach the parent measurements and derived limits to the planning review. Record exact parent SHA, unprivileged Linux host, filesystem, tool versions, fixture sizes and digests, gates, selected scenarios and cache reset procedure. Repeat unchanged on the candidate. Use many small files, fewer large files and a monorepo with a small target within acquisition limits. Capture the full repository. Compare one and four workers, cold and warm caches separately, with at least five runs per cell.

Record end-to-end, capture, queue wait, workspace creation, validation, gate and cleanup durations, peak simultaneous copies, peak disk occupancy, cumulative bytes copied and peak resident memory. Separate assessment storage from persistent caches. Use matched external tracing or test instrumentation on both builds, document sampling and distinguish unobservable values from zero.

For each cell and measured duration, peak disk and RSS, set the review limit to the parent median plus the greater of three parent median absolute deviations and one measurement resolution unit. Compare candidate medians. Require no increase in peak copy count or cumulative project bytes copied for identical successful workloads, no verdict differences and exactly one generation and full validation per valid scenario. Report breaches, repeat noisy cells and resolve regressions before acceptance. These are proposed comparison rules. Numeric limits require the recorded parent data.

## Migration Plan

After planning approval and merge, replace the internal port and its fakes together in a separate implementation PR. Run the existing controls and comparison matrix before rollout. Revert that implementation PR to restore the previous copy path if necessary. No persisted data or API migration is required.
