# Tasks

## 1. Engine scheduling core

- [x] 1.1 Write failing engine tests for bounded parallel scheduling: with a concurrency limit of N and more than N applicable scenarios, at most N scenarios are in flight at once and recorded runs follow selection order; with the limit unset, behavior matches the sequential engine tests exactly. Verify the new tests fail against the current engine and pass after task 1.2.
- [x] 1.2 Implement the dispatcher and worker set in `engine.Run`: scenarios offered in selection order, runs stored in pre-sized selection slots and compacted to `Result.Scenarios` in selection order, non-positive limits normalized to sequential. Verify the engine, project and state test suites pass unchanged alongside the new tests.
- [x] 1.3 Write failing engine tests for interruption with several scenarios in flight: cancellation or deadline gives each in-flight scenario its own CANCELLED/TIMEOUT verdict with partial results, records no run for unstarted scenarios, and a scenario cleanup failure halts scheduling while in-flight scenarios complete and retain their results. Verify the tests fail against the current engine and pass after task 1.4.
- [x] 1.4 Implement the interruption and cleanup-failure scheduling semantics from design D5. Verify the existing interruption tests pass unchanged and the new tests pass under `go test -race ./internal/engine/...`.

## 2. Progress serialization

- [x] 2.1 Write a failing engine test with a reentrancy-detecting subscriber asserting that events are never delivered concurrently while several scenarios run. Verify the test fails before task 2.2 and passes after it under the race detector.
- [x] 2.2 Serialize engine progress emission with a mutex-guarded emitter wrapping `ports.Progress`. Verify progress and engine suites pass unchanged and the new test passes under `go test -race ./internal/engine/...`.

## 3. Report run mapping

- [x] 3.1 Write a failing report test where started runs are not a prefix of the selection (holes from unstarted scenarios) and completion order differs from selection order: rows must carry the verdict of their own scenario. Verify the test fails against the current index-based mapping.
- [x] 3.2 Map inventory entries to recorded runs by scenario ID in `internal/report` and remove the prefix assumption. Verify the new test and the full report test suite pass, including saved-report replay.

## 4. CLI parallel option

- [x] 4.1 Write failing CLI tests: `scan --parallel 5` plumbs the limit into the engine (observed via the app layer), and `--parallel 0`, `--parallel 33` or a non-integer exits 2 before capture with a localized diagnostic in EN and RU. Verify the tests fail before task 4.2.
- [x] 4.2 Implement the `--parallel` flag with 1–32 validation and plumbing through `app.Scan`/`RunNative` to the engine, with EN/RU help and diagnostics. Verify CLI unit tests, the scan e2e suite run with `--parallel` on a small fixture, and `go test -race ./cmd/... ./internal/app/...`.

## 5. Web contract, backend and UI

- [x] 5.1 Update the API contract schemas, typed client and mock fixtures: replace `current_scenario` with the ordered `active_scenarios` list, with contract examples covering several active scenarios. Verify the contract and mock validation suites pass.
- [x] 5.2 Write failing backend tests: the operator policy validates the scenario concurrency field (1–8, default 1), the runner child plumbs it to the engine, and status reports the active scenario set in selection order derived from scenario start/completion events. Implement the policy field, plumbing and run-state tracking. Verify the backend suites pass under `go test -race ./internal/backend/... ./cmd/gpweb/...`.
- [x] 5.3 Render the active scenario set in the execution UI with completed and total counts, preserving the supplied order without inferring outcomes, in EN and RU and both themes. Verify the product suites and Playwright checks against the mock API at 320 and 1280 CSS pixels, and open the screenshots for review.

## 6. Documentation and integration verification

- [x] 6.1 Update the developer documentation for the parallel execution flow and the `--parallel` flag, keeping EN/RU product-facing text consistent. Verify the documented commands and limits match the implementation.
- [x] 6.2 Run the full quality gates (`go tool golangci-lint run`, relevant `go test -race` suites, Web CI including Playwright against the production build and the mock API) and obtain independent review from an agent who did not implement the change, fixing and rechecking findings. Verify all gates pass and the review evidence is recorded in the implementation PR.

## Workflow follow-up

- Send the planning PR (this change's artifacts plus the §8 product-requirements amendment) for review; implementation starts only after it is approved and merged.
- Archive the change with explicit user approval after all tasks and verification are complete.
