# Tasks

Start after planning approval and merge. For each behavior below, add the failing
test first, record the failure and rerun it after the smallest implementation.
Use trusted synthetic fixtures in the approved environment.

## 1. Configuration

- [ ] 1.1 Confirm shared ownership with Core, CLI, Track S, reporting, Backend, Web and Track D. Record agreed files and screenshot scope in the implementation PR.
- [ ] 1.2 Implement presence-aware permission and effective-document replacement. Pass table tests for all six cells, absent and empty targets, invalid types, nulls, duplicate and misplaced keys.
- [ ] 1.3 Parse common gates and validate all groups. Pass config and validate-command tests for unknown adapters, malformed criteria, cross-group duplicates including unselected declarations and legal name reuse.
- [ ] 1.4 Update EN/RU configuration examples and policy tables. Validate both versions with the built binary.

## 2. Shared selection and execution

- [ ] 2.1 Factor shared declaration and path binding. Pass resolver tests for exact matches under both policies, restricted descendants, unchanged implicit selection and invalid unrelated declarations.
- [ ] 2.2 Provide language-owned manifest context and explicit no-claim handling. Test nested Go owners, second-language exact-only and overlapping claims, malformed and filtered boundaries, cancellation and I/O failure.
- [ ] 2.3 Implement custom identities and provenance. Verify stable IDs across revisions, unlisted discovered roots, deliberate collisions, multiple exact matches, unchanged list membership and replay rejection across siblings.
- [ ] 2.4 Reject unsafe path and scope inputs. Verify dot, traversal, absolute and nonportable paths, spelling, missing directories, files, links, excluded trees and narrow includes with no extra capture or native work on failure.
- [ ] 2.5 Bind repository, common and matched gates and build the preview. Assert original arguments, relative scopes, declaration order, adapter handling, output ceilings, empty-set failure and authorization of bound commands only.
- [ ] 2.6 Run engine integration tests for independent baseline and scenario inputs, baseline stop, owner-relative evidence, unrelated errors, saved reports and private metadata exclusion. Update and verify EN/RU concepts and gates examples.

## 3. CLI

- [ ] 3.1 Thread path selection through scan and app. Test explicit empties, conflicting flags, exit 2, trust refusal, ID compatibility and the difference between source and target paths.
- [ ] 3.2 Render EN/RU help, diagnostics and pre-toolchain preview. Verify stderr ordering, escaping and clean JSON stdout for terminal and CI workflows.
- [ ] 3.3 Exercise local and pinned Git scans on two services sharing one common gate in separate runs plus a nested tool. Compare preview, recorded working directories, reports, original source integrity and cleanup.
- [ ] 3.4 Update EN/RU assessment, CLI, CI and troubleshooting guides. Run both languages' commands and recovery steps against the built CLI.

## 4. API and backend

- [ ] 4.1 Add frozen legacy and extended contract fixtures. Update OpenAPI validation and launch schemas, diagnostics and examples. Run pnpm api:generate and pnpm api:check in web and verify old strict clients still accept legacy responses.
- [ ] 4.2 Implement shared resolution and negotiated preview in backend review. Test neutral inspection, both document origins, six policy combinations, discovery without identity, exact and unlisted paths and direct malformed or forged requests.
- [ ] 4.3 Bind private execution details at validation and admission. Test stale selector kind, changed document, owner, settings, scope or arguments under identical names, policy denial, duplicate requests and reservation timeout.
- [ ] 4.4 Carry selector and binding into gpweb. Test runner agreement and tampered handoff rejection before native work, retained snapshot reuse, source restrictions, credentials isolation, cancellation, storage ceilings and cleanup.

## 5. Web setup and launch

- [ ] 5.1 Add deterministic mock fixtures for permission changes, custom and exact previews, denial and stale launch. Verify contract tests and production mock exclusion.
- [ ] 5.2 Implement accessible localized path and list selection. Test repository, upload, template and editor changes, clearing choices, permission reset, stale responses and recovery without draft loss.
- [ ] 5.3 Show verified context and directories. Test unsupported or conflicting identities, inconsistent preview, profile edits, catalog changes and acknowledgment reset.
- [ ] 5.4 Launch with original reviewed Setup. Exercise exact path, custom path and ID requests, rejected launch and revalidation in component and Playwright suites.
- [ ] 5.5 Update EN/RU web-start, relevant web-filters steps and Web mock walkthrough. Exercise both languages on loopback with pnpm dev:mock. Inspect screenshots at 320 and 1280 CSS pixels in both themes and verify keyboard, focus, contrast and accessibility.

## 6. Integrated verification

- [ ] 6.1 Run trusted real CLI and Web through backend and runner on the same pinned fixture. Compare IDs, manifest, ordered directories, baseline and scenario outcomes, session isolation and retained report compatibility.
- [ ] 6.2 Run Go CI tests, race checks, pinned lint and security checks plus the complete web/README.md verification suite including Playwright against production build and mock API. Record results.
- [ ] 6.3 Run Docs checks from docs/site including pnpm test, pnpm examples, pnpm build, pnpm links, pnpm test:e2e and applicable CLI and configuration comparisons. Inspect actual bilingual output and screenshots.
- [ ] 6.4 Obtain independent Web review from a non-implementing agent. Fix and recheck findings. Attach representative evidence, test results and any design amendments to the implementation PR.

## Workflow follow-up

- After acceptance, sync deltas, archive T02 and mark it complete in the target selection roadmap in the same implementation PR.
- Validate synced specifications strictly and check moved links and final scope.
