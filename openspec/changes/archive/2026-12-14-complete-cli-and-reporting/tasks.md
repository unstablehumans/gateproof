# Tasks

Start only after approval and merge of the planning PR. Read the merged
artifacts and work in a separate implementation PR. For each behavior
write a failing test first, see it fail, implement the minimum to pass
and rerun affected tests. Use only controlled fixtures and synthetic data.

## 1. Command and configuration boundaries

- [x] 1.1 Test root help, usage, unknown flags, closed stdin, version and locale precedence in EN/RU. Centralize safe diagnostics and exit handling, including writer failures and locale bundle parity.
- [x] 1.2 Add read-only init and static validate. Test template round-trip, unchanged files, explicit precedence, bounded input, YAML errors, language, locale, adapter and catalog failures without commands or network.
- [x] 1.3 Add catalog list and show. Assert stable order, versions, all 24 IDs, optionality, localized details, evidence, recommendations and unknown ID errors outside a project.
- [x] 1.4 Test and implement whole-selection replacement using the shared resolver. Check inheritance, profile boundaries, repeated options, union, exclusions, unknown references in either source, custom and empty results.

## 2. Scan preparation

- [x] 2.1 Prove explicit validation precedes capture and a changing source or file is read once. Remove scan pre-reads and verify settings, progress locale, limits and reported revision agree.
- [x] 2.2 Authorize only bound gates in application composition. Test unused targets, missing executables, denied or changed arguments, separate internal permissions and one warning before the first probe. Retest preauthorized callers.
- [x] 2.3 Add remote routing and caller trust acknowledgement. Exercise default, branch, tag and SHA with a controlled Git fixture, verifying actual revision and no ref fallback. Reject local/ref combinations, credentials, unsafe destinations and redirects without disclosing inputs.
- [x] 2.4 Verify target errors, nested targets, unsupported language, repository ceilings, acquisition cancellation, timeout, capture budgets, original isolation and cleanup on both source paths.
- [x] 2.5 Retain ordered selection and evaluate applicability once before baseline. Assert known, negative, failed and interrupted decisions, zero mutations on failed baseline and no events for unstarted work.

## 3. Evaluation and CI

- [x] 3.1 Produce gate decisions and matched evidence once. Table-test same-adapter gates, per-gate overrides, baseline subtraction, unrelated blocking exits, invalid output, overflow, error, gate timeout versus assessment expiry, cancellation and secondary cleanup failure.
- [x] 3.2 Preserve scenario aggregation and add independent completeness flags. Verify partial detection and blocking, homogeneous and mixed failures, interrupted scenarios, validation failures and missing gates.
- [x] 3.3 Test global and category counts and ratios against hand-calculated cases, including interrupted inventory, mixed known and unknown applicability, zero denominators and high/critical escapes.
- [x] 3.4 Share threshold outcome between report and CLI. Exercise decimal equality, rounding, out-of-range and nonfinite values, partial success, all-inapplicable, all-unknown and no credible cases and exit codes 0, 1, 2, 3, 4 and 130.

## 4. Shared reporting and viewer

- [x] 4.1 Add schema 2 public projection and golden JSON round-trips for local, Git, failed preparation, failed baseline, completed and interrupted results. Assert ordered inventory, effective settings, version facts, timing units, errors, limitations and all six provisional Web field shapes in Phase 2 tests.
- [x] 4.2 Inject synthetic markers in arguments, patterns, validation, arbitrary finding rules on message matches, absolute sources, metadata, environment and diagnostics. Verify redaction across JSON, terminal, progress and errors while preserving gate attribution and matched identity.
- [x] 4.3 Render EN/RU snapshots including sparse matrices, gate outcomes, evidence, recommendations, grouped counts, N/A, severe misses, limitations and CI reasons. Exercise control sequences in untrusted values.
- [x] 4.4 Add bounded typed readers and JSON output. Test schema 1 fixtures with missing fields and unsafe metadata or messages in both formats, schema 2 replay and rejection of private fields, invalid versions and enums, duplicate keys, missing data, extra documents, invalid associations, nonregular files and exact size boundaries.
- [x] 4.5 Wire report FILE and save via redirection. Verify locale override, preserved historical results, safe legacy rendering, success on viewing failed runs and no execution, project, network or backend dependency.

## 5. Acceptance and review

- [x] 5.1 Exercise the full CLI with disposable local and controlled HTTPS Git inputs through production composition, real supervised gates, signals, baseline failure, nested targets, threshold decisions, JSON separation, save and offline replay. Record fixture boundaries and any skips.
- [x] 5.2 Verify synthetic language and import-boundary tests, no hidden checks or inherited credentials, original tree integrity, resource release and absence of Node, Web or backend build dependencies.
- [x] 5.3 Add a minimal README with purpose, build, trusted native use, configuration, local and remote examples, selection and saved reporting. Check examples against the CLI and update developer notes for authorization, v2 compatibility, limits and CI behavior.
- [x] 5.4 Run `openspec validate complete-cli-and-reporting --strict`, `go test -race -timeout 30s ./...`, `go test -race -tags integration ./...`, `go tool golangci-lint run`, pinned `gitleaks detect --redact` and `git diff --check`. Record results and platform coverage.
- [x] 5.5 Obtain independent implementation review from a separate subagent, address findings, recheck fixes and repeat relevant gates. Verify scope against the approved plan and list any permitted design amendments in the implementation PR.

## Workflow follow-up

- Keep implementation separate from this planning PR. Leave Phase 4A, API contracts and approved requirements untouched.
- Archive only after implementation merge, verified completion and explicit user permission. Backend change 10 waits for the required archives.
