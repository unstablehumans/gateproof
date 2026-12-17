# Tasks

## 1. Establish evidence before implementation

- [ ] 1.1 Record the unprivileged Linux parent baseline and calculated limits for each design matrix cell in the planning PR. Include reproducible inputs, cache conditions, phase timings and resource measurements. Resolve missing evidence before implementation.
- [ ] 1.2 Confirm planning approval and merge, record coordination with Core, language and Track D owners and identify the separate implementation branch. Verify the measured parent still represents its runtime code.

## 2. Protect the preparation boundary

- [ ] 2.1 Write failing tests for missing, extra, linked and byte-altered files. Implement the checked tree comparison against captured files and optional additions. Verify cancellation during reads.

- [ ] 2.2 Write failing engine tests for dependency and applicability writes, early release and clean baseline copies. Scope preparation to one private workspace and pass the tests with one dependency call under sequential and concurrent execution.
- [ ] 2.3 Exercise trusted Go fixtures with complete and missing go.sum, changed go.mod, vendor and local replacements. Assert actual before/after trees, explicit failure on drift, unchanged originals, offline gates and unchanged CLI and Web cache lifetimes.
- [ ] 2.4 Update EN/RU troubleshooting for preparation failure and recovery. Verify CLI and Web steps on a synthetic fixture and retain evidence for review.

## 3. Freeze and verify additions

- [ ] 3.1 Start with failing mutation tests for altered caller data and mismatched capture, target and scenario version. Freeze private ordered operations and prove identical multi-file and synthetic secret replay without regeneration.
- [ ] 3.2 Test nested targets, traversal, links, aliases, duplicates, ancestor conflicts and existing destinations before implementing preflight and exclusive writes. Assert no preflight writes, no overwrite and no escape on Linux and macOS.
- [ ] 3.3 Test missing, extra, substituted and byte-altered files including unchanged defect markers. Reuse the checked comparison for application and post-validation. Verify cancellation and partial write disposal with injected faults.
- [ ] 3.4 Split app generation and validation behind the engine port with test doubles. Prove the existing Go and test language contracts receive isolated paths and the frozen defect predicate. Check masked diagnostics and synthetic-only data.

## 4. Integrate the scenario lifecycle

- [ ] 4.1 Add failing ordering and call-count tests, then scope validation to its own workspace. Assert no generation on failed baseline or inapplicability, one full check per valid scenario and release before any scenario gate allocation.
- [ ] 4.2 Cover missing defect, language issues, validation writes and operational failures. Verify INVALID versus ERROR and no gate launch for rejected scenarios.
- [ ] 4.3 Replace copying of modified directories with independent snapshot creation and verified replay. Test replay failure followed by a successful gate, named progress, incomplete coverage, baseline subtraction and retained evidence.
- [ ] 4.4 Exercise editing, deleting and silent auto-fixing gates followed by a reader. Verify exact inputs, adapter report collection before release, existing verdicts and selection order under the race detector.
- [ ] 4.5 Inject cancellation, deadlines and cleanup faults during preparation, validation, replay and gate execution. Verify bounded cleanup after process termination, no new admissions, partial results and primary cause before terminal progress.
- [ ] 4.6 Update the developer architecture overview and EN/RU concepts and troubleshooting pages for replay and incomplete results. Exercise documented recovery in trusted CLI and Web runs, inspect evidence and run Docs checks including pnpm examples from docs/site.

## 5. Verify the integrated change

- [ ] 5.1 Run all 24 built-ins through the existing catalog reference, pinned scanner, native scan, flow, sensitive data and concurrency controls. Compare applicable results, evidence, verdicts and coverage to parent controls with one and multiple workers.
- [ ] 5.2 Verify Local and Remote Git capture isolation after original input changes, CLI and backend parity, and no credentials in workspaces or reports. Run repository Go CI including race, integration, pinned lint and security checks.
- [ ] 5.3 Repeat the Linux matrix, publish paired measurements and resolve threshold breaches. Attach comparison, test and bilingual guide evidence to the implementation PR and rerun strict OpenSpec validation.
