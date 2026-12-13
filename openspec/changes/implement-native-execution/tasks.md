# Tasks

For each behavior below, start with a failing test, implement the smallest change that passes it and rerun the affected package tests. Use only controlled fixtures and synthetic credentials for execution tests.

## 1. Working copies

- [ ] 1.1 Implement the workspace manager against the engine port. Verify private permissions, identical file bytes, source independence, separate roots and rejection of overlap with the original project.
- [ ] 1.2 Enforce rooted exclusive creation and safe copying. Test traversal, alias collisions, file-directory conflicts, links and special files without modifying external sentinels.
- [ ] 1.3 Add ownership tracking, partial creation rollback and idempotent release. Test cancellation during copying, foreign handles, links left by gates and injected removal failures.
- [ ] 1.4 Document the copy and release lifecycle in `docs/developer/architecture.md` and check it against the engine's baseline, scenario and per-gate isolation tests.

## 2. Native command supervision

- [x] 2.1 Define the neutral invocation contract and narrow the import checks. Exercise allowed and forbidden direct and transitive dependencies with `go test ./internal/architecture`.
- [x] 2.2 Enforce caller authorization and required startup warning delivery. Test missing authorization, forbidden arguments, unavailable warning sink and exactly one warning per run in EN and RU.
- [x] 2.3 Implement direct launch with validated scopes, approved tool paths and private scratch directories. Use a helper process to verify literal argv, closed stdin, environment filtering, handle isolation and workspace shadowing protection.
- [ ] 2.4 Add Linux and macOS process group supervision and an unsupported-platform path. Test cancellation before launch, deadlines, child shutdown and leader exit with inherited pipes using bounded waits.
- [ ] 2.5 Implement concurrent stream capture with a shared byte budget. Test exact limits, simultaneous overflow, byte preservation and termination under the race detector.
- [ ] 2.6 Surface bounded shutdown failures and safe diagnostics. Verify synthetic values in arguments, environment, tool output and errors stay out of operational logs.
- [ ] 2.7 Document the trusted-host assumptions, process boundary and platform limitations in the architecture notes. Check that the warning and notes describe the same guarantees.

## 3. Native gate runner

- [ ] 3.1 Connect the gate runner to the executor. Test prepared repository and nested scopes, timing, verified and unknown versions, nonzero exits and declared criteria with a controlled helper.
- [ ] 3.2 Route stdout, stderr and both to a recording adapter. Verify unselected content is excluded and both original streams are retained.
- [ ] 3.3 Add scope-relative file selection with safe preflight and bounded reading. Test a new valid report, stale and missing files, links, special files and combined stream and report overflow.
- [ ] 3.4 Map execution and adapter errors to incomplete results. Verify matching text before interruption, a start failure, an abnormal exit and parse errors cannot produce evidence or a clean miss.
- [ ] 3.5 Update the architecture notes for adapter input, version provenance and output accounting. Verify the documented examples against the recording adapter tests.

## 4. Go toolchain provider

- [x] 4.1 Add the local version probe behind the Go tools port. Test compatible and insufficient versions, malformed responses, missing tools and timeouts with an injected executor.
- [ ] 4.2 Implement offline compilation of the selected target in a disposable copy. Use real local Go fixtures to verify test files compile, test bodies never run and no artifacts reach gate inputs.
- [ ] 4.3 Enforce local dependency and toolchain settings. Test vendored inputs, missing dependencies and escaping replacements without network requests or ambient cache writes.
- [ ] 4.4 Resolve compiler diagnostics to workspace-relative files. Test nested modules, mixed mutation and unrelated errors, unrecognized failures, incomplete output and cancellation against the Go validation contract.
- [ ] 4.5 Document the supported offline inputs and failure modes in the architecture notes. Rerun the Go and synthetic language contract tests to verify module independence.

## 5. Assessment integration

- [ ] 5.1 Stop scheduling on assessment interruption and retain partial results. Test cancellation in baseline, expiry during a scenario, finalization interruption and absence of events for unstarted gates.
- [ ] 5.2 Propagate release and supervision failures through one terminal transition. Test cleanup of remaining resources, combined cancellation and cleanup errors and failure after successful gates.
- [ ] 5.3 Wire native composition per assessment with one registry, effective settings and localized warning delivery. Verify separate runs have separate state and non-executing consumers launch no commands.
- [ ] 5.4 Exercise the real manager and runner with a test catalog, recording adapter and controlled processes under the integration tag. Verify independent writes, baseline failure, gate-local timeout, partial detection and cleanup on every terminal path.
- [ ] 5.5 Update the composition and lifecycle sections of the architecture notes. Verify the documented integration command runs the new fixtures without adding production gates, scenarios or CLI commands.

## 6. Cross-package verification

- [ ] 6.1 Run `go test -race ./...` and `go test -race -tags integration ./...`. Check child and pipe cleanup on Linux and macOS and record any unverified platform.
- [ ] 6.2 Run `go tool golangci-lint run`, the pinned `gitleaks detect`, `git diff --check` and `openspec validate --all --strict`. Review the diff against the five specification deltas and report any remaining deviations.
