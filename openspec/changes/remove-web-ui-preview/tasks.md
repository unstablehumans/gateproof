# Tasks

Start implementation only after this planning PR is approved and merged.
Reread the approved artifacts and confirm ownership. For each behavior,
record a failing test, the smallest passing change and the rerun.
Use synthetic inputs only.

## 1. Preserve product coverage

- [ ] 1.1 Inventory current product assertions in Preview and mixed suites against the design table. Record surviving test locations, missing cases and checks specific to the retired site in the implementation PR.
- [ ] 1.2 Cover the production Home actions, demo identification, static assets, filters and details. Test old case inputs and valid report IDs without a session bypass or fallback.
- [ ] 1.3 Exercise report states, wide and sparse matrices, incomplete and unattributed evidence, keyboard filter recovery, preference changes, new IDs, navigation and reload directly on product routes.
- [ ] 1.4 Exercise authorized JSON downloads, changed results, denial, broken bodies, recoverable failure and manual retry. Check departure to the demo while a protected read or download is pending.
- [ ] 1.5 Test keyboard target choice with duplicate IDs, unsupported languages and long paths. Verify skip focus, unchanged draft, access loss, navigation and delayed inspection.
- [ ] 1.6 Test real editor and upload interactions, pending and loaded messages, template, multiple safe diagnostics, target rejection, discovery, edit and reset. Verify session expiry, stale work and privacy.
- [ ] 1.7 Prove coverage in product suites independent of the site before deleting the old cases. Check test-only API responses against W03 and confirm W04 session, HTTP and event-stream tests still run.

## 2. Simplify the application and tooling

- [ ] 2.1 Remove review-only shell slots, routing branches and report transport injection. Retain the product demo, shared report views, authorization, deadlines and request cancellation.
- [ ] 2.2 Remove alternate setup inputs, injected file behavior and simulated transport. Confirm normal form opening, editable controls, validation and 401 handling at headers.
- [ ] 2.3 Remove the dedicated site, styles, data, build configuration, commands, port and output references. Remove site-only suites and duplicate matrix branches after completing section 1.
- [ ] 2.4 Run Playwright against the production static server and W04. Test ordinary dev and production isolation, including direct, lazy, worker and copied mock inputs. Remove obsolete site-specific markers only.
- [ ] 2.5 Move the Web CI assertions from `web/scripts/pages.test.mjs` to an independent script test. Verify read-only contents permission, mandatory `pnpm test:e2e` and absence of `continue-on-error`.
- [ ] 2.6 Remove the Pages workflow, upload and deployment checks, public verifier and dedicated tests. Verify the independent Web PR gate retains all product checks, fails on regressions and needs no deployment privileges.

## 3. Guidance and verification before implementation merge

- [ ] 3.1 Update AGENTS.md and the Phase 4A roadmap to use local manual review, retain Playwright screenshot inspection and independent review, and place this change before W07c. Leave Phase 2 and approved requirements untouched.
- [ ] 3.2 Update EN/RU Web instructions, links and screenshots. Reproduce Home, demo, setup, YAML correction, session-bound reports and download with `pnpm dev:mock` from a clean Web install.
- [ ] 3.3 Run frozen install, `pnpm api:check`, `pnpm check`, `pnpm typecheck`, `pnpm test`, `pnpm build` and `pnpm test:e2e`. Inspect the production output and check the package, tests, workflows and current docs for orphaned references or replacement tooling.
- [ ] 3.4 Verify keyboard operation, visible focus, status announcements, axe, contrast and layout in EN/RU, both themes, 320 and 1280 CSS pixels. Open actual Playwright screenshots of the affected flows, fix defects, reinspect and attach representative evidence.
- [ ] 3.5 Obtain independent review from an agent uninvolved in implementation. Review coverage migration, behavior, security boundaries, documentation, build and CI. Fix findings, rerun affected checks and record the follow-up review.
- [ ] 3.6 Verify strict OpenSpec, whitespace, pinned Gitleaks, clean scope and Web CI. Record any design amendments, remaining limitations and the pending repository operation in the implementation PR.

## 4. After implementation merge

- [ ] 4.1 Verify the merged revision removed all publication paths. Check for older in-flight deployments and ensure none can republish the site.
- [ ] 4.2 Disable GitHub Pages for this repository. Verify the authenticated disabled setting and absence of a configured site. Record the result on the PR, reporting any failure without marking the task complete.

Request explicit archive approval after verification. At archive, retire
the empty capability, verify the remaining canonical specs and mark the
roadmap entry complete. Start W07c only after the archive merges.
