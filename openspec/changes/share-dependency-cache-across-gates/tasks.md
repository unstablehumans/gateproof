# Tasks

## 1. Language module contract

- [x] 1.1 Write failing contract test kit tests in `internal/language/contract`: the kit exercises dependency preparation, and a module whose preparation fails or changes a workspace file violates the contract. Verify the new cases fail before task 1.2.
- [x] 1.2 Add `PrepareDependencies(ctx, workspace, target) error` to `language.Module`, implement it without work in the synthetic test language and in every test double the compiler reports (`internal/language/registry_test.go`, `internal/architecture/extensibility_test.go`, `internal/engine/project_test.go`, the contract kit doubles), and extend the kit's `Check` to call it and compare the workspace files before and after. Verify with `go test ./internal/language/... ./internal/architecture/... ./internal/engine/...`.

## 2. Executor gate environment policy

- [x] 2.1 Write failing executor tests in `internal/execution/native`: with `GateEnvironment` configured, a gate command receives exactly its private home and temporary directories plus the configured values and no other parent variable; a reserved key (`PATH`, `HOME`, `TMPDIR`, `XDG_CACHE_HOME`, `LANG`, `LC_ALL`), an empty name or a name containing `=` is denied before a process starts and the returned error is only the `ErrDenied` sentinel; an internal request never receives the gate environment and keeps its request environment. Verify the new cases fail before task 2.2.
- [x] 2.2 Add a characterization test that a non-internal request carrying `Env` is denied before a process starts, then implement `Executor.GateEnvironment` in `command()` for non-internal commands only, validated like the internal environment. Verify with `go test -race ./internal/execution/...`.

## 3. Go module preparation and gate environment

- [ ] 3.1 Write failing `NativeTools` tests with the fake executor: preparation issues exactly one internal `go mod download` request in the target scope carrying the internal environment (`GOTOOLCHAIN=auto`, the pinned proxy, `GOSUMDB`, `GOENV=off`, `GOWORK=off`, `GOMODCACHE`, `GOCACHE`); a vendored module issues no request; a nonzero exit fails with an explicit error that carries no raw output; interruption propagates as the context error; a missing executor fails as unavailable. Verify the tests fail before task 3.2.
- [ ] 3.2 Implement `DownloadArgs()` and the Go module's `PrepareDependencies`, reusing the mutation check's vendor detection and internal environment. Verify with `go test ./internal/language/golang/`.
- [ ] 3.3 Write failing tests for the Go gate environment accessor: with both cache locations configured it returns exactly `GOMODCACHE`, `GOCACHE`, `GOPROXY=off`, `GOTOOLCHAIN=auto`, `GOENV=off` and `GOWORK=off` and no other key; with either cache location unset it returns no values. Implement the accessor. Verify with `go test ./internal/language/golang/`.
- [ ] 3.4 Extend the offline integration tests behind the `integration` build tag: preparation fails explicitly without raw output when a dependency is missing and the proxy is off, and a vendored module completes without invoking the go command. Verify with `go test -tags integration ./internal/language/golang/`.

## 4. Engine preparation step

- [ ] 4.1 Write failing engine tests with a recording language module and a recording gate runner: dependency preparation is requested exactly once, after toolchain preparation and before the first baseline gate, with five scenarios and a concurrency limit of three, and no scenario triggers preparation. Verify the test fails before task 4.3.
- [ ] 4.2 Write failing engine tests for failure and interruption: a module whose preparation fails ends the assessment in FAILED with an error that wraps the preparation error, with zero gate runner calls, no baseline result and no scenario run; cancellation during preparation ends in CANCELLED. Verify the tests fail before task 4.3.
- [ ] 4.3 Implement the preparation call in `Assessment.prepare` directly after `PrepareToolchain`, wrapping its error as `engine: prepare dependencies: …`. Verify the engine, project and state suites pass unchanged and the new tests pass under `go test -race ./internal/engine/...`.

## 5. Composition wiring

- [ ] 5.1 Write a failing app integration test behind the `integration` build tag: `RunNative` on a fixture whose gate prints the Go module cache, build cache and proxy settings records the injected cache locations and `off` in the baseline gate output, a scenario gate reports the same values, and the assessment completes with the offline proxy. Verify the test fails before task 5.2.
- [ ] 5.2 Implement the wiring in `internal/app/native.go`: authorize `golang.DownloadArgs()` as an internal command next to the existing fixed vectors, and set the executor's gate environment from the Go tools after the cache containment checks. Verify with `go test -race ./internal/app/...` and `go test -tags integration ./internal/app/...`.
- [ ] 5.3 Write security validation tests: a cache directory that overlaps the assessed source still fails the assessment before any command runs, and a gate definition that carries an environment key is rejected by configuration validation. Add the missing cases next to the existing containment and strict-parser tests. Verify with `go test ./internal/config/... ./internal/app/...`.

## 6. End-to-end verification

- [ ] 6.1 Add a network-gated end-to-end scan test next to `TestScanFetchesToolchainAndModulesOnce`: a fixture with one public dependency and a real `go test ./...` gate completes with a successful baseline and real verdicts, and a second scan adds no entries to the module cache. Verify with `GATEPROOF_E2E_NETWORK=1 go test ./cmd/gateproof/ -run TestScanGatesReusePreparedDependencies -v`, and record the wall-clock time of both scans on this branch and of the same scan on `main` in the implementation PR, because the archived native execution design asked to measure before sharing caches.
- [ ] 6.2 Run the whole suite and confirm that no existing test depends on gate-time downloads. Fixtures that relied on them get module cache fixtures, not re-enabled gate fetches. Verify `go test -race ./...` and `go test -race -tags integration ./...` pass.

## 7. Documentation

- [ ] 7.1 Update `docs/developer/architecture.md`: the language module guide lists dependency preparation; "Assessment preparation" states the order toolchain, dependencies, applicability, baseline; "Native gate inputs" and "Trusted native execution" describe the composition-supplied gate environment and offline gates; "Go toolchain checks" covers the download step. Verify each statement matches the implementation and no section still describes gates as using only scratch caches.
- [ ] 7.2 Update the README trust notes: gates run offline against the caller's Go module and build caches, the first assessment of a project needs network access for dependency resolution, and gates that download tools during their run, such as `go run pkg@version`, are unsupported. Verify the notes match the implemented behavior.

## 8. Final verification

- [ ] 8.1 Run the full quality gates (`go tool golangci-lint run`, `go test -race ./...`, `go test -race -tags integration ./...`, the network-gated end-to-end test) and obtain independent review from an agent who did not implement the change, fixing and rechecking findings. Verify all gates pass and the review evidence is recorded in the implementation PR.

## Workflow follow-up

- Send this planning PR for review; implementation starts only after it is approved and merged, in a separate PR.
- Archive the change with explicit user approval after all tasks and verification are complete.
