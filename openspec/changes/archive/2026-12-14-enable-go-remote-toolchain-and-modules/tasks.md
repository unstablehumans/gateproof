# Tasks

## 1. Internal Go environment and probe semantics

- [x] 1.1 Write failing `NativeTools` tests with a fake executor asserting the internal environment for both `Version` and `Check`: `GOTOOLCHAIN=auto`, the injected proxy URL, `GOSUMDB=sum.golang.org`, the injected `GOMODCACHE` and `GOCACHE` locations, `GOENV=off`, `GOWORK=off`. Verify with `go test ./internal/language/golang/`.
- [x] 1.2 Write failing probe tests: a resolved version below the declared requirement fails with an error naming both versions; an unavailable toolchain (nonzero exit or unrecognized output) fails naming the required version; raw tool output never appears in errors. Verify in the same package.
- [x] 1.3 Implement the environment construction and the probe post-condition guard with the new error messages; update `TestNativeToolsVersion` env assertions and inject offline proxies and temporary cache directories into existing local-executor tests so they never touch the network or the host caches. Verify with `go test ./internal/language/golang/`.

## 2. Diagnostic parsing for fetch progress

- [x] 2.1 Write failing `parseDiagnostics` tests: benign fetch progress lines (`go: downloading …`) on a successful or failed run do not fail classification or count as issues; unknown lines still fail the check. Verify in the same package.
- [x] 2.2 Extend the diagnostic skip list conservatively and keep unclassified output failing. Verify with `go test ./internal/language/golang/`.

## 3. Composition wiring

- [x] 3.1 Write failing app tests: `RunNative` resolves the host `GOMODCACHE`/`GOCACHE` locations (caller environment, then Go's standard defaults) and passes them plus the proxy to the Go module; `NativeOptions` overrides for proxy and cache locations are honored so tests never write to the real host caches. Verify with `go test ./internal/app/`.
- [x] 3.2 Implement the wiring in `internal/app/native.go` with the resolution order and the `NativeOptions` overrides defaulting to the pinned proxy and resolved host caches. Verify with `go test ./internal/app/ ./internal/language/...` (contract kit stays green).

## 4. Trust warning localization

- [x] 4.1 Update the native-execution warning message in every supported locale to mention possible toolchain and dependency fetches from the public Go module proxy, keeping the message bundle checks green. Verify with `go test ./cmd/gateproof/ ./internal/i18n/` and the progress-output tests.

## 5. Offline, online and quality verification

- [x] 5.1 Add an offline fail-closed integration test: with the injected proxy set to `off`, a repository importing an unavailable module still fails the mutation check explicitly with no raw dependency output. Verify with `go test ./internal/language/golang/`.
- [x] 5.2 Confirm the satisfied-and-vendored path stays fully offline: the existing vendor-tree test and the CLI end-to-end fixtures (manifests below the local version) pass without network access. Verify with `go test ./cmd/gateproof/ ./internal/language/golang/`.
- [x] 5.3 Add a network-gated end-to-end test (skipped unless `GATEPROOF_E2E_NETWORK=1`): scan a fixture requiring a Go version newer than the local toolchain with one non-vendored public dependency and a trivial gate, using injected temporary cache directories; assert the assessment completes with real verdicts (not ERROR), the version fact reports the effective toolchain, and a second scan of the same fixture performs no new downloads (the persistent cache is reused). Verify by running the gated test with the variable set.
- [x] 5.4 Run the full quality gates: `go test ./...`, `go tool golangci-lint run` and the pinned gitleaks scan; report any deviations. Verify by clean gate output.

## Workflow follow-up

- The planning pull request (#31) carries these artifacts; send it for review.
- Implement in a separate pull request after the planning PR is approved and merged.
- Archive the change only with explicit user approval after verification.
