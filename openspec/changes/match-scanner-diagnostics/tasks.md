# Tasks

## 1. Scanner evidence

- [ ] 1.1 Reproduce #174 in a failing TextAdapter → GateRun.Evaluate test with the embedded CRYPTO-002 entry. Assert no matches or detection credit for configuration errors, quoted or negated codes, conflicting rules and bare codes on exits 0 and 1.
- [ ] 1.2 Add table tests for every affected diagnostic, covering genuine short and extended forms, tool prefixes, lookalikes, wrong files, baseline duplicates, overrides and both G402 defects. Confirm false positives fail before changing the matcher.
- [ ] 1.3 Add and validate catalog diagnostic alternatives, migrate the scanner entries and verify nested anchoring with catalog tests.
- [ ] 1.4 Share identity selection between evidence filtering and public labels. Pass the regressions and verify raw findings stay intact, synthetic message suffixes stay private and generic substring, exact rule and incomplete-run tests still pass.
- [ ] 1.5 Exercise text, golangci-lint and split SARIF findings through integration tests. Confirm genuine BLOCKED and DETECTED results and verify the sole incidental mention cannot increase Prevention Rate or satisfy a positive CLI threshold.

## 2. CLI and guides

- [ ] 2.1 Coordinate generated pages with Track D. Add failing localized CLI and catalog reader tests distinguishing diagnostic prefixes from ordinary substrings, then update both renderers and verify the tests pass.
- [ ] 2.2 Regenerate EN/RU Scenario Catalog pages and document the genuine and incidental CRYPTO-002 examples. Exercise both in a trusted synthetic project and compare the results with both guides.
- [ ] 2.3 Run the Docs checks in docs/site/README.md including pnpm examples, inspect screenshots and include representative evidence in the implementation PR.

## 3. Integration checks

- [ ] 3.1 Run go test ./... and go tool golangci-lint run, then verify the strict OpenSpec change check passes and record results.

## Workflow follow-up

- Sync the approved delta, archive the change and update the Phase 2 roadmap in the implementation PR. Validate synced specs and check links after the move.
