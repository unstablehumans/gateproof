# Design

## Context

The CLI and Web application already have independent build paths. The
[README](../../../../README.md) explains how to build, run and read reports.
D01 gives users a way to find those instructions while Track D develops
the full guides. The site must remain useful without a running GateProof
instance or a hosted search service.

## Goals / Non-Goals

Make the next action clear to someone arriving with a project or a report.
Keep the reading experience consistent across language, theme and screen
size. Deliver a locally verifiable static directory. Hosting, the feature
documentation process and guided examples are separate decisions.

## Decisions

### Start with the reader's task

Use the [Immich quick start](https://docs.immich.app/overview/quick-start/)
as a reference for a short opening, logical headings and an on-page outline.
Give GateProof its own typography and visual hierarchy. Use a single
reading column, roughly 65–75 characters per line on desktop, generous
spacing and descriptive action links. Keep navigation secondary to the
article. Collapse it into labeled controls on narrow screens.

Begin with one paired entry page. Explain in a sentence what users can
learn about their gates, then offer two routes through the material.

- **Run an assessment.** Before the run links, explain that commands run
  natively and require a reviewed project and a trusted host without
  sensitive access. Distinguish the local CLI path from a trusted Web
  assessment. Point to the build and run sections of the README.
- **Read a saved report.** Name the CLI `gateproof report` command
  next to the link to the README run section so readers can skip `scan`.
  Pair it with the Web option to open a local JSON file. Explain that
  both paths show existing results without running another assessment.

Name the destination and its language before readers leave the site.
Use links to the repository README on `main` with stable section anchors.
Keep both interfaces under the relevant task. Empty chapter trees and
duplicated command sequences would obscure the first decision and drift
as the product changes. Use a second page only in test fixtures to check
non-root navigation until more guides ship.

### Build one edition in an isolated package

Use [Docusaurus docs-only mode](https://docusaurus.io/docs/docs-introduction#docs-only-mode)
in `docs/site/` with its own Node and pnpm pins, lockfile, ignore rules,
tests and English build notes. Keep package installation local to this
directory. Do not create a root workspace or import the SPA. Generate the
current checkout into a clean output directory. PRs preview the candidate
for `main` locally. Omit blogs, release snapshots, version menus and
publication steps. This avoids coupling reader access to Web sessions
and keeps Go and Web checks independent.

### Pair sources before rendering

Use [Docusaurus i18n](https://docusaurus.io/docs/i18n/tutorial) with English
at `/` and Russian at `/ru/`. Match separate sources by stable document ID
and the same relative route. Use explicit shared heading IDs for linked
sections. Link each page to its counterpart via the language control.

Check both source trees before fallback can fill translation gaps. Compare
unique IDs, routes, required section targets and site-owned message keys
in both directions. Require nonblank titles, article bodies and messages.
Check the rendered language, navigation, search labels and destinations
in the browser. Review meaning and natural phrasing manually. Comparing
file counts or requiring translated text to differ would miss mismatches
or reject valid terms such as CLI and JSON.

### Search the generated articles

Run [Pagefind](https://pagefind.app/docs/multilingual/) after the combined
production build. [Limit indexing](https://pagefind.app/docs/indexing/)
to article content and use the document language to select the index.
Serve the search client and index with the site. A hosted engine would
send queries off site. The trade-off is that full search verification
requires a production build. Keep navigation usable if search assets fail.
Treat queries as text and keep them out of outbound requests.

### Verify the same files readers use

Run Docs CI on pull requests and pushes to `main` touching `docs/site/**`,
its workflow or the linked root README. Use read-only contents permission,
checkout without persisted credentials, frozen installation and no secrets,
assessments, publishing or changes to Go and Web CI.

Fail the build on broken links, anchors and duplicate routes. Check both
generated locale trees on loopback without SPA fallback. Resolve local
links, fragments and assets against actual files. Verify README targets
against the checked-out Markdown and its GitHub heading IDs so a rename
fails the PR without live requests. Do not crawl arbitrary external URLs.
Exercise the real search index, keyboard and preference controls with
Playwright. Use synthetic fixtures outside the shipped content.

## Risks / Trade-offs

- Fallback can produce a plausible but untranslated site. Test a missing
  translation and a mismatched ID even when both trees have equal counts.
- Theme and search defaults can obscure focus or wrap long Russian labels.
  Inspect screenshots and keyboard transitions in both themes at 320 and
  1280 CSS pixels. Check text, control and focus contrast.
- A working link can still lead a reader to the wrong task. Ask independent
  reviewers to find a trusted run and open a saved report from each locale
  without coaching. Record the paths they chose, what they expect to happen
  and any confusion. Fix unclear labels or prose and repeat the walkthrough.
