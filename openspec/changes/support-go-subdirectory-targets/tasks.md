# Tasks

## 1. Bind configured directories safely

- [ ] 1.1 Add failing tests in source and engine packages for whole-service includes, uncovered intermediate manifests, exclusions, excluded ancestors above an exact owner and unchanged unscoped selection. Confirm the new cases expose missing coverage checks.
- [ ] 1.2 Share the capture file-selection predicate with binding. Verify local and Git coverage tests pass without reading pruned paths or changing required include semantics.
- [ ] 1.3 Add failing registry and engine tests for optional directory resolution, exact-only synthetic languages, duplicate paths, ambiguous selection and invalid unselected declarations. Confirm existing exact targets still pass.
- [ ] 1.4 Implement the shared binder and Go owner lookup. Verify nearest module, child-only sources, sibling prefixes, cloned facts, cancellation, hidden and vendor directories, missing or malformed manifests, traversal and links with unit tests. Assert no native call on rejected input.
- [ ] 1.5 Update EN/RU concepts and configuration pages with an ID-based service example and safe scope recovery. Check translation parity and run `pnpm examples` in docs/site.

## 2. Prepare and validate the selected service

- [ ] 2.1 Write failing Go tool tests with different root and nested module facts. Use owner paths for version, vendor, download, replacement containment and applicability. Verify offline vendor behavior and reject escaping replacements before dereferencing them.
- [ ] 2.2 Add a failing trusted compile fixture with a shared import, test sources and a broken unrelated sibling. Compile from the target and verify no project test executes, the sibling is skipped and a broken required import still fails.
- [ ] 2.3 Test then correct owner-relative ignores, intervening manifests, existing package conflicts and absolute and command-relative compiler locations. Verify INVALID and interrupted checks contribute no evidence.
- [ ] 2.4 Verify clean replay under one workspace slot, sibling isolation and rejection of a plan bound to another target or owner using mutation and engine tests. Confirm the original project remains unchanged.
- [ ] 2.5 Update EN/RU troubleshooting guidance for missing inputs, dependency failures and module-wide gates. Reproduce each failure and recovery on the synthetic fixture.

## 3. Preserve scope and evidence in CLI assessments

- [ ] 3.1 Add failing engine and go-test adapter cases for root and nested owners, trimmed frames, package basenames, deeper command scopes and unrelated packages. Supply the owner to gate copies and verify exact locations without duplicate prefixes or sibling credit.
- [ ] 3.2 Exercise trusted local and Git CLI scans selecting a service and a nested tool by ID. Verify gate order and working directories, baseline failure before mutation, original arguments, reported paths, owner facts and saved report round trips without private metadata.
- [ ] 3.3 Update both assessment guide locales with the CLI steps. Verify explicit and implicit selection, failure on an unknown ID and unchanged module-only discovery without declarations.

## 4. Reconcile Web validation and launch

- [ ] 4.1 Add failing backend review tests for repository and replacement YAML, discovery without a choice, stale IDs and hidden boundaries. Use shared binding and verify eligible IDs, safe errors and denial of invalid launches.
- [ ] 4.2 Run a trusted real backend assessment through review, launch and report. Verify pinned revision, service scope, effective gates, rejection of changed inputs, runner isolation and storage release on rejection and completion.
- [ ] 4.3 Complete EN/RU assessment instructions for clearing a preliminary choice, validating YAML and selecting the service. Exercise both locales and inspect any affected screenshots. Follow AGENTS.md Web checks and independent review for UI changes.

## 5. Verify the integrated change

- [ ] 5.1 Run the repository Go unit, integration and architecture suites in the trusted environment and `go tool golangci-lint run`. Record results and representative CLI and Web evidence for review.
- [ ] 5.2 Run the full Docs checks in docs/site including `pnpm test`, `pnpm examples`, `pnpm build` and `pnpm links`. Attach results and verified bilingual examples to the implementation PR.

## Workflow follow-up

- After verification, sync approved deltas, archive T01 and update the Track T roadmap in the implementation PR. Validate all specs strictly and check moved links.
- Start T02 planning only after the T01 implementation and archive merge.
