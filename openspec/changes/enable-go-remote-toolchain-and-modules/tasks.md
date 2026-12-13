# Tasks

## 1. Per-assessment service allocations

- [ ] 1.1 Write failing workspace-manager tests for service allocations: an allocated directory persists across multiple command invocations and workspace create/release cycles within one assessment; is removed at close even after cancellation; removal failures surface as cleanup errors; repeated release is safe. Verify with `go test ./internal/workspace/`.
- [ ] 1.2 Implement the manager service-allocation API with identity-tracked removal ordered after workspace release and before assessment-parent removal. Verify the new and existing `internal/workspace` tests pass unchanged.

## 2. Internal Go environment and probe semantics

- [ ] 2.1 Write failing `NativeTools` tests with a fake executor asserting the internal environment for both `Version` and `Check`: `GOTOOLCHAIN=auto`, the injected proxy URL, `GOSUMDB=sum.golang.org`, `GOMODCACHE` and `GOCACHE` under the injected cache directory, `GOENV=off`, `GOWORK=off`. Verify with `go test ./internal/language/golang/`.
- [ ] 2.2 Write failing probe tests: a resolved version below the declared requirement fails with an error naming both versions; an unavailable toolchain (nonzero exit or unrecognized output) fails naming the required version; raw tool output never appears in errors. Verify in the same package.
- [ ] 2.3 Implement the environment construction and the probe post-condition guard with the new error messages; update `TestNativeToolsVersion` env assertions and inject an offline proxy into existing local-executor tests so they never touch the network. Verify with `go test ./internal/language/golang/`.

## 3. Diagnostic parsing for fetch progress

- [ ] 3.1 Write failing `parseDiagnostics` tests: benign fetch progress lines (`go: downloading …`) on a successful or failed run do not fail classification or count as issues; unknown lines still fail the check. Verify in the same package.
- [ ] 3.2 Extend the diagnostic skip list conservatively and keep unclassified output failing. Verify with `go test ./internal/language/golang/`.

## 4. Composition wiring

- [ ] 4.1 Write failing app tests: `RunNative` allocates one service directory per assessment and passes it plus the proxy to the Go module; a `NativeOptions` proxy override is honored; the allocation is removed after the run (the temp parent ends empty). Verify with `go test ./internal/app/`.
- [ ] 4.2 Implement the wiring in `internal/app/native.go` and the `NativeOptions` proxy override defaulting to the pinned proxy constant. Verify with `go test ./internal/app/ ./internal/language/...` (contract kit stays green).

## 5. Trust warning localization

- [ ] 5.1 Update the native-execution warning message in every supported locale to mention possible toolchain and dependency fetches from the public Go module proxy, keeping the message bundle checks green. Verify with `go test ./cmd/gateproof/ ./internal/i18n/` and the progress-output tests.

## 6. Offline, online and quality verification

- [ ] 6.1 Add an offline fail-closed integration test: with the injected proxy set to `off`, a repository importing an unavailable module still fails the mutation check explicitly with no raw dependency output. Verify with `go test ./internal/language/golang/`.
- [ ] 6.2 Confirm the satisfied-and-vendored path stays fully offline: the existing vendor-tree test and the CLI end-to-end fixtures (manifests below the local version) pass without network access. Verify with `go test ./cmd/gateproof/ ./internal/language/golang/`.
- [ ] 6.3 Add a network-gated end-to-end test (skipped unless `GATEPROOF_E2E_NETWORK=1`): scan a fixture requiring a Go version newer than the local toolchain with one non-vendored public dependency and a trivial gate; assert the assessment completes with real verdicts (not ERROR), the version fact reports the effective toolchain, and no cache directories remain afterward. Verify by running the gated test with the variable set.
- [ ] 6.4 Run the full quality gates: `go test ./...`, `go tool golangci-lint run` and the pinned gitleaks scan; report any deviations. Verify by clean gate output.

## Workflow follow-up

- Open the planning pull request containing only these artifacts and send it for review.
- Implement in a separate pull request after the planning PR is approved and merged.
- Archive the change only with explicit user approval after verification.
