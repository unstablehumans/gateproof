# Tasks

Start implementation in a separate PR only after planning approval
and merge. For each behavior, write and observe a failing test before
the smallest implementation, then rerun the affected tests.

## 1. Output selection

- [x] 1.1 Test and implement capability detection on the original output handles with injected TTY, width and environment values. Cover mixed streams, probe failure, unset and dumb terminals, CI, NO_COLOR and closed stdin.
- [x] 1.2 Add localized `--plain` help to scan and report. Verify existing static snapshots, YAML initialization, explicit and configured JSON, offline replay, output errors and exit codes.

## 2. Scan activity

- [x] 2.1 Test progress with a controlled clock and writer. Cover pending locale, active phase, scenario ID, completed events, inapplicable scenarios, prolonged silence and narrow terminals. Add bounded single-line redraws without changing engine events.
- [x] 2.2 Verify ordering of the native warning, permanent progress and diagnostics. Test cancellation, baseline failure, timeout, early return and broken pipes. Stop redraws before final output and prove cleanup under the race detector.

## 3. Terminal reports

- [x] 3.1 Add EN/RU snapshots and put the outcome first in scans and saved reports. Exercise measured zero, N/A, severe misses, partial blocking, threshold reasons and historical v1 gaps. Compare all recorded values with plain output.
- [x] 3.2 Test wide and compact matrices at 40, 80 and 120 columns, long labels, mixed-width text and hostile controls. Check that three gates at 40 columns wrap between complete cells.
- [x] 3.3 Assert distinct foreground colors and resets for BLOCKED, DETECTED, MISSED and ERROR on a color terminal. Verify attribution and verdicts after stripping styling.

## 4. Verification

- [x] 4.1 Exercise a real or pseudo-terminal and redirected streams. Record a controlled two-scenario run with vet alone and with gosec, interrupt a run, save and replay JSON, and inspect EN/RU output. Update brief usage notes for automatic behavior and opt-out.
- [x] 4.2 Run strict OpenSpec validation for the change and all specs, `go test -race -timeout 30s ./...`, `go test -race -tags integration ./...`, `go tool golangci-lint run`, pinned `gitleaks detect --redact` and `git diff --check`. Record platform coverage and skips.
- [x] 4.3 Obtain independent implementation review, address findings, recheck fixes and confirm no engine, schema, Web, API, roadmap or product requirement changes. Archive only after merge and explicit permission.
