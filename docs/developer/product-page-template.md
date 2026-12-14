---
id: find-gate-result
title: Find a gate result
slug: /find-gate-result
---

Replace the sample title with the outcome the reader wants. Start with one
sentence about when to use this page and what the reader will learn.

## Before you start {#prerequisites}

List the files, tools and permissions the reader needs. Explain any trust
boundary before the first command.

### Example data {#example}

This synthetic note identifies the result to look up in a sample report.
Replace it with data for your task and explain how to use it.

```yaml example=reader
scenario: QLT-001
gate: sample-vet
```

## Steps {#steps}

Explain how to choose a path. Keep both interfaces under the same task
when both support it. Remove any path that does not apply.

### CLI {#cli}

1. Tell the reader which directory to start in and which input to use.
2. Give the command and point out the part of its output to inspect.

### Web {#web}

1. Name the starting screen and the control to select.
2. Describe the next choice. Add an annotated screenshot with alt text
   if it helps the reader decide.

## Check the result {#result}

Name the visible change that confirms success. For this example, show how
to confirm that the result belongs to both `QLT-001` and `sample-vet`.

## If the result is missing {#recovery}

Describe a common symptom, the first thing to check and a safe way to
retry. Tell the reader how to recognize recovery.

## Before review {#review}

- Create separate English and Russian pages with the same relative path,
  ID, slug and section anchors. Check the language link in both directions.
- Translate the prose. Preserve commands, identifiers, statuses, YAML and
  JSON values. Use English sample output where supported.
- Try each path with synthetic data, check the result and recovery, and
  inspect any screenshots. Run the Docs checks and attach the evidence
  to the implementation PR.
- Remove this checklist and all author prompts from both pages.
