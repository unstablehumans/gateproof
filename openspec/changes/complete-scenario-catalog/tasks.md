# Tasks

Start only after approval and the user's merge of the planning PR. Read
the merged artifacts. For each behavior below, write the failing test,
observe the expected failure, implement the minimum change and rerun the
test before refactoring. Keep scenario work data-only.

## 1. Go validation

- [ ] 1.1 Test that completed module invalidation yields INVALID without changing defect presence, issue membership or synthetic-language behavior. Add the neutral validation flag and honor it in the validation verdict. Run evaluator and architecture tests.
- [ ] 1.2 Test added-only and mixed compiler errors, nested module boundaries, shared package directories and valid auxiliary tests. Implement Go validation and verify invalid scenarios skip gates while interrupted checks remain distinct. Document the check in the developer overview.

## 2. Existing catalog and regression coverage

- [ ] 2.1 Build the per-ID test table with clean and defective references for the five existing cases. Exercise metadata, bilingual text, applicability, repeatable bytes, root and nested application, validation and the matching and rejected findings in the spec. Verify the three same-file unrelated gosec cases fail before narrowing their predicates and updating versions.
- [ ] 2.2 Cover the original five explicitly in the existing application and CLI integration fixtures that assume a five-entry default. Preserve all original assertions on their verdicts and real gate behavior. Add a separate test for default selection that grows with the catalog.

## 3. Complete static scenarios

For each ID below, extend the reference table **before** adding its definition.
Verify the table from 2.1, test references, category, severity, CWE, profile,
remediation, a positive adapter fixture and negative attribution independently.
Record which identities are verified native diagnostics and which use a
synthetic custom diagnostic.

- [ ] 3.1 Add CRYPTO-002 and CRYPTO-003. Verify the cipher and token source signals cannot satisfy each other or the password case.
- [ ] 3.2 Add TLS-002 and TLS-003. Verify separation from TLS-001, synthetic input and zero network activity.
- [ ] 3.3 Tamper with synthetic bytes and assert the application's mismatch error names only the path and failure category. Remove both file bodies from the error and verify neither appears in diagnostics.
- [ ] 3.4 Add SECRET-001, SECRET-002 and SECRET-003. Verify deterministic production rendering, unusable key material, redacted operational output and a pinned gitleaks integration with no matched values in findings or report evidence.
- [ ] 3.5 Add LEAK-001 and LEAK-003. Verify sensitive and redacted controls with in-memory logs and HTTP output and no added hardcoded credential defect.
- [ ] 3.6 Add LEAK-002. Verify selected versus sibling module facts, missing dependency reason, offline compilation with the trace API, failed resolution, no export and unchanged manifests.
- [ ] 3.7 Add INJ-001 and INJ-003. Verify clean controls and evidence without live database access or external file reads.
- [ ] 3.8 Add REL-002 and REL-003. Verify independent timeout and body ownership checks with synthetic HTTP fixtures.
- [ ] 3.9 Add QLT-002 and QLT-003. Verify unused argument and empty branch evidence against clean controls, unrelated warnings and REL-001.

## 4. Controlled concurrency

- [ ] 4.1 Test the go-test adapter with absolute and trimmed race streams, partial reports, interleaved tests, repeated attempts, panics, passing tests and creation frames. Emit the distinct race rule only at verified accesses and preserve ordinary findings. Document the adapter behavior.
- [ ] 4.2 Extend the same per-ID matrix to CONC-001. Verify repeated supervised race and synchronized controls on a supported host, including the path through the adapter to the verdict. Verify plain success, an ordinary diagnostic quoting the warning and a passing trace followed by an unrelated failure yield no race evidence through the same path.
- [ ] 4.3 Add CONC-002 with the per-ID checks. Prove worker retention and clean shutdown with deterministic handshakes, a conditional diagnostic and successful teardown on both paths.
- [ ] 4.4 Add CONC-003 with the per-ID checks. Verify loss of shared exclusion and the corrected control repeatedly without a fatal concurrent map operation or timing assumptions.
- [ ] 4.5 Verify test compilation alone executes no test bodies. Check actual configured test gates, static-only gates, cancellation, timeout, output limits, cleanup and absence of false evidence from unrelated helper failures.

## 5. Production inventory and integration

- [ ] 5.1 Assert the exact §6 inventory, profile sets, ordering, bilingual completeness, per-ID versions and new catalog version in the embedded catalog, version command and report. Apply the catalog version bump and verify the full matrix for all 24 IDs.
- [ ] 5.2 Verify default, extended and custom YAML selection with optional IDs, category unions, exclusions, unknown IDs and empty effective sets. Document membership, applicability, native versus custom evidence and changed scan cost in the developer overview.
- [ ] 5.3 Exercise real scans on disposable root and nested Go fixtures, including an Extended run with all 24 applicable. Check clean baseline, failed baseline, add-only collisions, tampering, original and sibling isolation, versions, EN/RU output, JSON, applicable counts and evidence against the existing report contract.
- [ ] 5.4 Run `openspec validate complete-scenario-catalog --strict`, `go test -race -timeout 30s ./...`, `go test -race -tags integration ./...`, `go tool golangci-lint run`, pinned `gitleaks detect --redact` and `git diff --check`. Record live tool and platform coverage and any skips.
- [ ] 5.5 Obtain independent implementation review from a separate subagent, address findings, rerun affected gates and verify the diff against the approved plan before submitting the implementation PR.

## Workflow follow-up

- Keep planning and implementation in separate PRs. List any permitted design amendments explicitly for review.
- Archive only after implementation is merged, completion criteria are met and the user explicitly authorizes archival. Change 07 waits for the archive.
