# Tasks

For each behavior below, start with a failing test, implement the smallest
change that passes it and rerun the affected package tests. Use only
controlled fixtures and synthetic credentials.

## 1. Diagnostic text adapter

- [ ] 1.1 Implement the text adapter's line parsing behind the `gates.Adapter` contract. Table-test diagnostic shapes with and without a trailing rule marker, malformed location-like lines (explicit error, no findings), chatter lines ignored, and zero findings from clean output. Register nothing yet.
- [ ] 1.2 Resolve finding paths against the gate's scope. Test that a scope-relative path joins to a workspace-relative path and that a root-scope path stays unchanged.
- [ ] 1.3 Relativize absolute finding paths in the gate runner after normalization. Test that an absolute path inside the workspace becomes workspace-relative and one outside the workspace is preserved.

## 2. Target-relative scenario paths

- [ ] 2.1 Extend catalog load-time validation to evidence file predicates (including per-gate overrides) with the same relative-path rules as implementation paths. Test invalid predicates fail naming the scenario and field.
- [ ] 2.2 Anchor rendered mutation paths at the selected target root in the composition mutator. Test a nested target places the file inside the module, a root target is unchanged, and workspace containment still rejects escapes.
- [ ] 2.3 Add the evidence anchoring helper in the catalog package and call it from the engine before verdict determination. Test nested-target evidence matches findings on the injected file and that a root-target assessment behaves exactly as before (existing engine tests stay green).

## 3. First scenarios

- [ ] 3.1 Add CRYPTO-001 with its Go implementation, bilingual description and recommendations, applicability, evidence specification and `Tests` references. Golden-test rendered determinism, add-only application, unconditional applicability, and evidence matching against recorded golangci-lint text output.
- [ ] 3.2 Add TLS-001 the same way. Verify the injected file compiles against a real local Go toolchain, produces no unrelated diagnostics, and matches evidence via rule and message predicates.
- [ ] 3.3 Add INJ-002 the same way. Verify evidence matching and that a `go vet`-only configuration yields an honest MISS.
- [ ] 3.4 Add REL-001 the same way. Verify evidence matching on the `errcheck` rule with a message-only fallback and no unrelated diagnostics.
- [ ] 3.5 Add QLT-001 the same way. Verify the statement-after-return defect compiles, is reported by `go vet` output as `unreachable code`, and matches the message predicate.
- [ ] 3.6 Add the embedded catalog loading of all five scenarios and verify the whole set validates, queries deterministically, and the architecture import-boundary tests still pass without core package changes.

## 4. Report model

- [ ] 4.1 Implement `Report` building from an engine result with a UUID v4 assessment identifier, schema version 1, engine and catalog versions, revision, target facts, effective settings without gate arguments, baseline and scenario gate runs, evidence findings, localized descriptions and recommendations, metrics, completeness and duration. Test field population and that a synthetic secret in gate arguments never appears.
- [ ] 4.2 Implement JSON serialization. Test round-trip equality, locale-independent contract values, and that incomplete scenarios serialize with their distinct outcomes.
- [ ] 4.3 Implement the terminal renderer with i18n labels. Snapshot-test EN and RU renderings, verdict and identifier stability across locales, distinctly surfaced unblocked high/critical scenarios, and N/A rates with absolute counts.

## 5. Localization and progress

- [ ] 5.1 Add the `cli.scan.*`, `progress.*`, `report.*` and `scan.*` message keys to both locale bundles. Test EN/RU parity and that the localization contract values stay stable.
- [ ] 5.2 Implement the stderr progress subscriber over the engine publisher. Test one localized line per state change, scenario start and completion with verdict, and gate completion.

## 6. Composition for scan

- [ ] 6.1 Add the executable resolver to the native package. Test it resolves a program on PATH and fails explicitly for a missing one, keeping the os/exec import boundary green.
- [ ] 6.2 Implement gate authorization from a validated configuration in the composition root: resolve every repository and declared-target gate, deduplicate identical commands, and reject unresolvable executables naming the gate. Test approval covers later target selection and denies undeclared commands.
- [ ] 6.3 Wire the scan entry in the composition root: configuration pre-reading (explicit file and local default), all-files source selection with the default sensitive-exclusion policy, fresh temp parent with cleanup, the localized warning sink, and the Go toolchain lookup. Test the captured selection excludes sensitive stores and that the parent directory is removed after a run.

## 7. Scan command

- [ ] 7.1 Implement the cobra command with the positional path, `--config`, `--target`, `--locale`, `--format`, `--timeout` and `--min-prevention-rate` flags, non-interactive execution, and report rendering to stdout. Test default and specified directories, explicit configuration precedence, locale precedence, and failure before capture for a missing path.
- [ ] 7.2 Implement signal handling: SIGINT and SIGTERM cancel the assessment with an explicit cause. Test the assessment ends CANCELLED with cleanup and the command exits 130.
- [ ] 7.3 Implement the exit-code classification as a pure function over the report. Table-test all mappings: completed 0, invalid configuration 2, baseline failed 3, execution failure and timeout 4, no credible results 4, cancellation 130, threshold not reached 1, misses without a threshold 0.
- [ ] 7.4 Implement threshold confirmation. Test that a complete assessment confirms at or above the minimum, that any incomplete scenario blocks confirmation (exit 1), and that zero evaluated scenarios cannot confirm.

## 8. End-to-end verification

- [ ] 8.1 Add the engine integration test with the text adapter and a real `go vet` gate on a fixture module: clean baseline, QLT-001 BLOCKED with evidence, CRYPTO-001 MISSED, and independent per-gate copies.
- [ ] 8.2 Add the command-level end-to-end test running scan against a fixture directory with `.gateproof.yaml`: stdout report in both formats, progress only on stderr, exit codes 0 and 1 (threshold), and the original project untouched.
- [ ] 8.3 Add the optional golangci-lint integration test resolving the pinned binary, skipping when absent: a gosec-enabled fixture detects CRYPTO-001 with evidence, and a default-configuration fixture reports an honest MISS.

## 9. Cross-package verification

- [ ] 9.1 Run `go test -race ./...` and the integration-tagged suites. Verify child and pipe cleanup on Linux and record any unverified platform.
- [ ] 9.2 Run `go tool golangci-lint run`, the pinned `gitleaks detect`, `git diff --check` and `openspec validate --all --strict`. Review the diff against the four specification deltas and report deviations.
- [ ] 9.3 Update the architecture notes: package map entries for `internal/report` and the scan command, the text adapter recipe example, and the scan source-selection rules. Verify the documented examples against the shipped tests.
