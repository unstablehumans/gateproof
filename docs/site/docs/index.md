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

Open a GateProof JSON file to review the results without running another assessment. Both links open the English README on `main`.

- **CLI** — [Read the report with `gateproof report`](https://github.com/unstablehumans/gateproof/blob/main/README.md#run-from-the-project-root). Skip the `scan` commands in that section.
- **Web** — Choose [Open JSON report](https://github.com/unstablehumans/gateproof/blob/main/README.md#open-a-saved-json-report-in-web) on the home page. Your browser reads the file locally without uploading it.
