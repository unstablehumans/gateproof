# Design

## Context and scope

The W-P site packages [cases](https://github.com/unstablehumans/gateproof/blob/c95ba6c9e7acb3daa847e9641f0657c305652ed7/web/preview/cases.ts) and renders
the SPA with custom controls, read-only inputs and in-memory transports.
A [separate build](https://github.com/unstablehumans/gateproof/blob/c95ba6c9e7acb3daa847e9641f0657c305652ed7/web/preview.config.ts) and
[Pages workflow](https://github.com/unstablehumans/gateproof/blob/c95ba6c9e7acb3daa847e9641f0657c305652ed7/.github/workflows/pages.yml) publish and verify
it on every push to main. It shares presentation with the product but
pays for another set of states, builds, tests and deployments. The
maintainer has chosen to retire the whole site.

W06 and W07b are archived on `c95ba6c`. This is a single shared Phase 4A
change. The coordinator integrates one implementation PR before W07c.
Use the approved deltas in [web-ui-preview](specs/web-ui-preview/spec.md)
and [web-frontend](specs/web-frontend/spec.md). Keep all product, W03,
W04, Phase 2 and backend acceptance contracts intact.

## Decisions

### One application and the existing development server

Use the existing `pnpm dev:mock` and [W04 walkthrough](../../../../web/README.md#local-mock-api)
as the default manual path. Keep synthetic inputs, explicit opt-in,
same-origin requests, loopback binding, session ownership and expiry.
Keep the existing client walkthrough to obtain a mock assessment ID until
W08 implements launch. A replacement gallery, a special route for each
fixture or a browser-accessible test harness would recreate the cost and
introduce a second way to enter protected flows.

The ordinary Vite `pnpm preview` serves the production build on loopback.
It remains useful for browser verification and must never serve mock
responses. Keep normal development, W04 and the production build separate.
The product [Demo Report](../../../../web/src/home/demoReport.ts) is fixed
public content. Preserve its route, labels, supplied facts, shared views
and lack of session actions. Never infer metrics, verdicts or evidence.

### Remove the injection points with the site

- Track A removes the extra tools, alternate assessment element and
  report transport from [App](../../../../web/src/app/App.tsx) and
  [ReportRoute](../../../../web/src/report/ReportRoute.tsx). Use the existing
  same-origin client with request cancellation. Keep ID validation,
  session and deadline guards, current-route checks, early 401/404
  handling, unmount cleanup and download integrity.
- Track B removes synthetic sources, alternate setup transport, injected
  file actions and hints, read-only branches and forced form opening
  from [setup](../../../../web/src/setup/Assessment.tsx),
  [inspection](../../../../web/src/setup/useInspection.ts) and
  [configuration](../../../../web/src/setup/useConfiguration.ts).
  Retain ordinary editing, real local file selection, UTF-8 limits,
  target identity, diagnostic safety, 401 handling at headers and
  stale-operation checks. A file action without a file cannot silently
  request a template.
- Keep hash navigation, skip-to-main focus and draft lifetime consistent.
  Test that a skip does not accidentally change the route key and erase
  input. Unknown query values cannot select data. Real navigation,
  reinspection and lost access still discard private drafts.
- The coordinator owns shared build files, tests spanning tracks, CI and
  documentation. No new transport abstraction or mock behavior is needed.
  Keep the design system and technical identifiers independent of language.

### Preserve behavior before deleting tests

Map the assertions in the [browser suite](https://github.com/unstablehumans/gateproof/blob/c95ba6c9e7acb3daa847e9641f0657c305652ed7/web/e2e/preview.spec.ts)
and mixed product suites to retained or new coverage in the implementation
PR. Compare behaviors and failure paths. A raw test count includes site
inventory, deployment checks and duplicate executions against two builds.

Use the actual product via Playwright. Exercise W04 on port 4174 and
the built SPA on 4173. For rare states and race timing, extend the
[existing test-only request interception](../../../../web/e2e/report.spec.ts)
with minimal contract-checked replies. Match the precise API paths.
Never expose these fixtures to the running application outside tests.

| Area | Product coverage to retain or move |
| --- | --- |
| Home and demo | Both actions, direct links, history, static-only loading, labels in details, preference changes, no protected fallback. |
| Inspection | Ambiguous IDs, unsupported languages, long paths, keyboard selection, skip focus, pending and late responses, departure and reload. |
| Editor | Real file and template loading and errors, multiple diagnostics with partial positions, 422 and discovery of a new target, explicit selection and reset after an actual edit. |
| Reports | Partial, unavailable and baseline failure with and without a document, omitted vs empty summaries, no gates or scenarios, sparse and wide matrices, unresolved escapes and unattributed evidence. |
| Analysis and export | Combined filters, zero matches and keyboard reset, new ID and reload, literal markup, changed evidence, revoked access, manual retry, pending download interrupted by demo navigation and verified JSON. |

Keep browser coverage for interactions, focus, layout, downloads and
navigation. Use deterministic unit and integration checks for data
variants, time and error details. Retain axe, contrast and layout checks
and examine real 320/1280 px screenshots in both languages and themes.
Remove only obsolete site checks, duplicate runs and inputs specific to
the selector or deployment. Keep direct, dynamic, worker and copied-asset
contamination tests for the mock and API examples in the
[production guard](../../../../web/scripts/production.ts).

### Retire automation and the repository setting in order

Remove the dedicated entry, fixtures, styles, build scripts, port 4175,
test discovery, output exclusions and Pages-specific files. Simplify
[Web CI](../../../../.github/workflows/web-ci.yml) to the independent PR
gate for Web, API and its own workflow. Retain the frozen install, API
checks, Biome, typecheck, unit and integration tests, production build
and Chromium suite. Drop the unused workflow call, artifact checks,
deployment upload, permissions, public verifier and its tests. Avoid
a substitute hosting or main-branch publishing job.

Before removing `web/scripts/pages.test.mjs`, move its three independent
Web CI assertions into a retained script test run by `pnpm api:check`.
Require read-only repository contents permission, a mandatory
`pnpm test:e2e` step and no `continue-on-error`. Test those properties on
the product workflow without retaining the retired deployment fixtures.

At planning time the repository reports a workflow-backed Pages site.
Deleting YAML alone can leave published content available. After the
implementation merges, confirm main has no publishing workflow and no
earlier publication is still in flight. Use the authorized repository
administrator interface to disable Pages for `unstablehumans/gateproof`
only. Treat an already disabled site as success after checking the setting.
Confirm the authenticated repository metadata reports `has_pages: false`
and no configured site remains. An unauthenticated 404, access error or
cached public page is inconclusive. Record the revision and result on
the implementation PR. Keep the task open on failure. No credentials in
code, CI or logs. Leave other environments, repository history and
unrelated workflows alone.

### Documentation and retirement

Update AGENTS.md, the Phase 4A roadmap and bilingual contributor guidance
in the implementation PR. Keep W-P as historical work and record this
change before W07c. Remove live links, publishing instructions, case
maintenance and screenshots of retired controls. Keep or refresh product
screenshots. Preserve existing approval gates and historical archives.

Only after explicit archive approval, apply both deltas to canonical
OpenSpec. The change declares `retire_capabilities: true` so OpenSpec
can retire `web-ui-preview` when its last requirement is removed.
Verify that only that capability disappears, its nine removal records
remain in the archive and `web-frontend` retains all prior requirements
alongside the new ones. Keep historical references readable as history.

## Risks and rollback

Validate the product coverage map and visual evidence with an independent
agent before merge. Local mock checks leave real backend verification to
Phase 4C. A regression can be corrected or the affected product edits
reverted without reactivating publication. Restoring the retired site or
its workflow would require a new maintainer decision.
