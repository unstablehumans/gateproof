## Context

Docs, Web and Go each have a standalone build and checks. The loopback
service snapshots a restricted SPA bundle and routes the API separately.
Help must work on that origin without giving requests filesystem access.

## Decisions

1. Keep one page per task, with stable localized headings outside the
   interface panels. Share one accessible Web | CLI control pattern and one
   preference across pages and languages. Default to Web, tolerate missing
   or blocked storage, and keep both paths available to indexing. Explain
   baseline, verdicts, metrics and applicability once. Link to focused Web
   and CLI articles instead of maintaining parallel manuals.
2. Keep the existing CLI quick start address. Link a browser walkthrough
   and shared concepts prominently from the entry and grouped sidebar.
   Capture the actual application using the loopback mock and synthetic
   data, labeling demo and simulated results. Provide captions, alternatives,
   visible actions, decision points and recovery in each language.
3. Map Web help to fixed same-origin localized articles and stable fragments.
   Open a separate browsing context without opener or referrer to preserve
   drafts and progress. Make contextual links to shared tasks reveal Web
   guidance even with a stored CLI preference. Keep offline exports standalone.
4. Build the site for the chosen base, including navigation, images, language
   controls, article links and local search. Compose the production package
   after the independent builds. Keep the root publication available separately.
   Do not patch arbitrary HTML URLs at request time or require Docs for
   the independent Web or CLI build.
5. Package only runtime output. Snapshot the optional docs subtree at startup
   with bounded size, count and depth, canonical routes, explicit MIME types,
   and regular-file and link checks. Fail closed on malformed bundles. Keep
   API-only and SPA-only operation. Scope any allowances for generated theme
   code, styles, local search workers and WebAssembly to docs responses.
   Test the combined package with a real loopback gpweb as well as the two
   independent frontends. No assessment or credentials are needed to read help.

## Trade-offs and rollout

Two site builds cost time but isolate standalone hosting from application
paths. An extra bounded snapshot costs memory but avoids request-time file
access. Deliver the full bundle through the standard Web packaging command,
document the two build modes and verify them separately. Restoring the prior
matched SPA and server reverts the integration without a data migration.
