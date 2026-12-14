# Design

## Context

The entry page points to the English README. New readers need a path
they can complete in their language with a predictable outcome. D02
already compares shared examples and their translations.

## Goals / Non-Goals

Offer one short path to a useful result. Explain why the result changed
and how to recover from a failed baseline. Use a local project because
the Web flow accepts repositories and a server policy, which adds
unrelated setup to a first run.

## Decisions

### One page, one experiment

Keep the introduction, source build and walkthrough together. Make the
quick start easy to find from both index pages and link back to the task
index. Keep the existing README paths for experienced users. Include a
short overview of the outcome, a prerequisites list, numbered sections,
copyable steps, a compact before/after comparison and recovery guidance
near the relevant step. Reuse the existing outline, search and language
links. Make long command blocks readable at 320 CSS pixels.

### Change only which packages the gate checks

Use a new dependency-free Go module outside the GateProof checkout and
a single `go vet` gate. Select only `QLT-001`. The first gate checks the
root package. The injected unreachable statement is in a new subpackage.
Repeat with the recursive package pattern. Show where to recognize the
clean baseline, `MISSED`, then `BLOCKED` and the matching diagnostic.
Do not present a nonzero command exit as proof of detection, an assessment
exit code as a gate verdict, or the result as proof of merge protection.

### Verify examples without running Markdown

Use D02 fixtures for commands, configuration and short English output
excerpts. Keep the binary and any reports outside the example tree.
Prefer a private temporary directory over a predictable shared path.
Use a reviewed GateProof checkout, a trusted host and a minimal environment
without credentials. Never target the checkout or an existing project.

Add a separate, opt-in local integration check for reviewers. Use a
freshly built CLI, fixed argument arrays, reviewed synthetic inputs and
disposable directories. Validate the allowed gate before launching it.
Assert the baseline, both verdicts, specific evidence and unchanged
source. Include a broken baseline as a negative control. Record the
tested environment and compare the actual terminal output with the guide.
Static CI checks the text, links, examples and reader experience without
Go, gates or access to host credentials.

## Risks / Trade-offs

Exact spacing, timings and temporary paths vary. Keep the explanation
anchored in stable facts and show only useful excerpts. A single scenario
says little about other checks. Point readers back to task selection when
they finish. If the example stops reproducing, fail verification and
investigate the difference before revising the guide.
