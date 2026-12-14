# Design

## Context

The site follows one edition from `main`. D01 checks routes, language
pairs and links. Those checks cannot tell whether a command in a guide
still matches the example the author tried.

## Goals / Non-Goals

Keep the workflow small enough to use in every feature PR. Help readers
recognize their goal, follow instructions and recover when the expected
result does not appear. Keep semantic validation of product behavior with
the team that can run the feature.

## Decisions

### Make ownership explicit at planning time

Put the workflow in the repository instructions and mirror the proposal
and task prompts in OpenSpec. Require user-visible proposals to identify
affected guides. A feature team can ship a focused page even when its
chapter is pending. Track D later incorporates that page into the chapter.
Internal work without a user-visible effect needs no guide. A file-based
CI rule would misclassify both kinds of change.

### Give authors a working starting point

Keep a copyable English template in `docs/developer/` outside the
published trees. Link it from the site README and include its path in
Docs CI triggers. Use a short outcome-led title, prerequisites, steps,
an observable result and a recovery path. Show how to use separate
linked EN/RU pages, stable anchors, one task with alternative interfaces
where supported, and visual evidence when it clarifies a decision.
Keep technical values stable and sample output in English where supported.
Include a small synthetic example that also exercises the checker in CI.

### Verify what the reader can copy

Use the existing Markdown parser to inspect code blocks, including
those nested in lists or quotes. Give each block a language and a simple
`example=name` marker. Compare its body with a reviewed plain-text file
in `docs/site/examples/` named `name.lang.txt`. The suffix keeps source
snippets out of product builds. Compare the ordered references in each
page pair. Normalize line endings and one final file newline only.
Check YAML and JSON syntax with the installed parsers. Keep inline names
and short expressions in prose outside this mechanism.

Reject missing markers (including indented code without a fence), blank
files, unsafe names, links through symlinks,
missing fixtures, mismatched content and invalid structured data. Report
the page, position and example without echoing sample contents. Run the
same command locally and in Docs CI. Keep screenshot collection on an
action that supports the workflow runner's Node runtime.

## Risks / Trade-offs

- Fixture equality proves what is shown. It cannot establish product
  behavior. Require the author to exercise the steps with synthetic data
  in a trusted environment, review the results and attach evidence.
  Later chapters own product-specific checks such as GateProof YAML
  validation. Never run snippets as part of the generic checker.
- Separate source and fixture text costs an extra edit. It keeps Markdown
  readable in the repository and allows product tests to reuse the exact
  input without parsing pages. Test drift in either direction.
