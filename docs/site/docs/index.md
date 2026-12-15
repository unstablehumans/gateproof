---
id: index
slug: /
title: Assessments and reports
description: Run a GateProof assessment on a Go project or open a saved JSON report in the CLI or Web.
---

GateProof adds known defects to a copy of your Go project so you can see
which defects your quality gates catch and which they miss.

[Quick start](./quick-start.md) — Try a local assessment and see how a
small change helps `go vet` catch a defect.

## Run an assessment {#assess}

> **Before you start**, review the project and its commands. Commands run
> natively with the host account’s permissions. Use a trusted host without
> access to sensitive data or systems.

- [Run an assessment](./assessment.md) on a local project in the CLI or a Git repository in the CLI or Web. Choose a module and scenarios, follow progress or stop the run.
- [Look up a CLI command](./cli.md) to check its arguments, defaults and limits.

## Set up your checks {#configure}

- [Configure a project](./configuration.md) with one Go module or several.
- [Choose a recipe for your tool](./gates.md) and check which finding it sends to GateProof.

## Understand a scenario {#scenario}

[Find an ID in the catalog](./catalog.md) to check prerequisites, the defect and how to fix it.

## Read a saved report {#report}

[Walk through an example report](./reports.md#example) to see why a gate blocked one defect and missed another.

Open a saved GateProof JSON file to review the results without running another assessment.

- **CLI** — [Read the report with `gateproof report`](./reports.md#saved).
- **Web** — Choose [Open JSON report](./reports.md#saved) on the home page. Your browser reads the file locally without uploading it.

## Automate a scan {#automate}

[Check the execution environment](./safety.md) before you [run GateProof in CI](./ci.md). Keep the report private and verify the job status.

## Get help {#help}

[Find a symptom and what to try next](./troubleshooting.md), browse [frequent questions](./troubleshooting.md#faq) or [look up a term](./troubleshooting.md#glossary).
