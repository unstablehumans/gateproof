# Tasks

Start each behavior with a failing test. Use trusted environments and synthetic inputs throughout.

## 1. Configuration and selection

- [x] 1.1 Extend strict YAML v1 parsing and origin-aware validation. Cover omitted, empty, null, malformed, duplicate, contradictory and unsafe inputs with redacted diagnostic tests.
- [x] 1.2 Implement shared component matching and required-root tracking. Compare against a simple set oracle for overlap, order, exact case, excluded descendants and missing roots.
- [x] 1.3 Update EN/RU Configuration examples and verify parsing and expected static errors with the configuration suite.

## 2. Source sessions

- [x] 2.1 Thread scope through session capture and test zero-value compatibility, host restrictions, required default inclusion and checked presence or byte drift.
- [x] 2.2 Prune Local before opens. Verify with operation traces and inaccessible siblings, selected modified and untracked files, identity parity, link swaps, collisions and checkout removal.
- [x] 2.3 Restrict Git extraction. Verify staged paths, moving refs, shared delta bases, full-pack limits, malformed objects, destination controls and credential isolation with synthetic Git integration tests.
- [x] 2.4 Inject cancellation, partial writes and cleanup errors in both providers. Assert no publication, leaked resources or lost primary errors.
- [x] 2.5 Update EN/RU Safety and the architecture overview. Check selection and acquisition claims against both provider traces.

## 3. Engine and CLI

- [x] 3.1 Bind the frozen effective configuration before traversal. Test explicit versus default precedence, edits, time budgets and scenario overrides with recorded session calls.
- [x] 3.2 Exercise discovery and binding through modules including a synthetic language. Verify missing declared targets, empty selection results and absent effective directories stop before native work.
- [x] 3.3 Test sibling libraries, tool settings, gate scopes and disposable edits through preparation and replay. Verify same-SHA isolation, dependency and baseline failures, all 24 scenario controls and report order with one and multiple workers.
- [x] 3.4 Integrate static validate and Local/Git scan diagnostics. Check EN/RU, exit codes, clean JSON and absence of native calls on invalid inputs in CLI tests.
- [x] 3.5 Update EN/RU CLI and Troubleshooting guides. Run both configuration examples, reproduce missing inputs and verify recovery.

## 4. Web review and runner

- [x] 4.1 Keep inspection provisional and scope validation and scenario review. Test invalid default replacement, target rediscovery, policy rejection and safe diagnostics against the API.
- [x] 4.2 Bind reviewed document, scope and content through launch and runner verification. Test changed inputs with identical visible review, moved branches, concurrent submissions and rejection before commands.
- [x] 4.3 Exercise real supervised public and authorized private fixture runs. Verify exact scoped files, no reacquisition and cleanup after rejection, cancellation, expiry, handoff failure and completion.
- [x] 4.4 Update EN/RU Web start and cross-links. Verify editor upload, repository reference, changed scope and recovery against the backend. Run Web CI including production Playwright with mock API, inspect EN/RU screenshots in both themes at 320 and 1280 pixels, check keyboard, contrast and accessibility and resolve independent agent review findings.

## 5. Linux comparisons and integration

- [x] 5.1 Adapt the S02 harness for both disk-backed revisions and the scoped pair. Verify fixture hashes, subset identities, probe parity, native copy accounting and failure detection with controlled samples.
- [ ] 5.2 Run the design matrix and sweeps on unprivileged Linux. Publish raw pairs, revisions, environment, numeric limits and results in the implementation PR. Resolve breaches and verify reruns.
- [ ] 5.3 Run Go unit, race, integration, security and pinned lint checks. Verify Linux and macOS compatibility and reconcile every delta scenario with passing evidence.
- [x] 5.4 Exercise linked bilingual steps together, inspect screenshots and run all Docs checks including `pnpm examples` from `docs/site`. Include representative evidence and check results in the implementation PR.

## Workflow follow-up

- After verification, sync approved deltas, archive S03 and update the Track S roadmap in the implementation PR. Validate synced specifications strictly and check moved links. Leave #101 open.
