---
id: concepts
slug: /concepts
title: How assessments work
description: Follow a known defect from a clean copy of a Go module to a finding, a verdict and a next step.
---

Suppose a change adds unreachable code. Would your existing checks spot
it? Would they fail the build? GateProof tests the first question and
checks whether the command met your blocking criteria. Your CI settings
determine what happens to a build.

## Start from a known state {#baseline}

An **assessment** tests the quality gates you configure, such as a linter
or a test command. Select one **target**, a Go module or a directory inside it.
GateProof works on temporary copies and leaves the original untouched.

For example, two services can share the same root `go.mod`. When you
[select `service1` by ID](./configuration.md#targets), GateProof adds files
under `service1` and uses the root module for dependencies. A separate
`tools/tool2/go.mod` governs `tools/tool2/cmd`. The nearest module wins.

The **baseline** runs your gates on the unchanged code. If one fails,
the assessment stops with `BASELINE_FAILED`. [Fix the original failure](./troubleshooting.md#baseline)
before looking for defects.

A [one-run path](./configuration.md#common) such as `service2` can have a
generated ID like `custom:go:service2`. Repeat it by path. The ID in the
report does not add a choice to the list.

## Try one defect at a time {#scenario}

Each [scenario in the catalog](./catalog.md) describes a known defect.
A **profile** narrows the list. The module and its dependencies determine
which selected scenarios apply. If a required dependency is absent, a
scenario can be `NOT_APPLICABLE` even when a scanner is installed.

GateProof prepares the files for each applicable defect once and validates
them in a separate copy. Each gate gets a fresh copy of the project with
those same files. Even if the first gate fixes or deletes the defect, the
next gate still sees it. A fix alone does not prove detection. Each
**adapter** turns a tool's output into findings.

## Decide what to change {#evidence}

A finding becomes **evidence** when it matches the injected defect.
For unreachable code, check the reported file and diagnostic.

- `BLOCKED` — The gate matched the defect and returned a blocking result.
- `DETECTED` — The gate found the defect but did not confirm a block. Check the configured exit codes.
- `MISSED` — The check finished reliably without a match. Check which packages and rules it covers.

An unrelated failure proves nothing about detection. Check
[incomplete results](./reports.md#verdicts) before comparing
[metrics](./reports.md#metrics). Change one gate and repeat the same
selection on the same revision to see whether the evidence changed.

[Start in Web](./web-start.md) or [try a local CLI assessment](./quick-start.md).
Review [safe execution](./safety.md) before running any commands.
