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

The CLI and Web links below open the English README on the `main` branch.

## Run an assessment {#assess}

> **Before you start**, review the project and its commands. Commands run
> natively with the host account’s permissions. Use a trusted host without
> access to sensitive data or systems.

- **CLI** — [Build GateProof](https://github.com/unstablehumans/gateproof/blob/main/README.md#build-and-inspect) and [run an assessment from the project root](https://github.com/unstablehumans/gateproof/blob/main/README.md#run-from-the-project-root).
- **Web** — [Assess an approved Git repository](https://github.com/unstablehumans/gateproof/blob/main/README.md#trusted-web-assessment) on a trusted GateProof server.

## Read a saved report {#report}

Open a GateProof JSON file to review the results without running another assessment.

- **CLI** — [Read the report with `gateproof report`](https://github.com/unstablehumans/gateproof/blob/main/README.md#run-from-the-project-root). Skip the `scan` commands in that section.
- **Web** — Choose [Open JSON report](https://github.com/unstablehumans/gateproof/blob/main/README.md#open-a-saved-json-report-in-web) on the home page. Your browser reads the file locally without uploading it.
