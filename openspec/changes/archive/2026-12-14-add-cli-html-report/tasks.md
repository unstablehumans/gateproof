## 1. Scan and report contracts

- [x] 1.1 Confirm shared file ownership with CLI and Web Reporting maintainers. Check the current scan flags and preserve concurrent work on scheduling and terminal presentation.
- [x] 1.2 Write failing CLI tests for format precedence, strict YAML, invalid flags, EN/RU command help, stream separation and unchanged JSON and terminal output.
- [x] 1.3 Write failing saved-reader tests for schema 2 html format, exact decimals, unknown formats and schema 1 rejection. Extend only the schema 2 allowlist and verify round trips.

## 2. Shared offline viewer

- [x] 2.1 Add failing component tests for parity, locale fallback, thresholds, failed baseline, partial results, inaccessible storage and corrupt payloads. Cover local download after filtering and online access loss.
- [x] 2.2 Share the product report components, styles and preference controls. Implement the offline entry and local JSON download. Preserve hosted expiry, authorization and demo behavior.
- [x] 2.3 Add a reproducible viewer build, explicit refresh and Web CI comparison. Verify drift fails for source and packaged changes, preserve notices and record the binary size change.
- [x] 2.4 Add failing Go tests for output bounds, short writes, hostile text, synthetic private markers and exact public JSON recovery. Package the viewer and implement bounded, inert embedding with a restrictive content security policy.

## 3. CLI integration

- [x] 3.1 Wire scan format selection, localized help and rendering after threshold evaluation. Verify original exit codes and stream behavior including early failures and cancellation.
- [x] 3.2 Exercise a real standalone binary on trusted synthetic fixtures. Check local and permitted Git paths, baseline failure, timeout, partial coverage, precise thresholds and output errors. Read downloaded JSON using the CLI.
- [x] 3.3 Document both redirections outside the project, offline use, browser requirements, file privacy, older reader compatibility and viewer refresh in EN/RU.

## 4. Verification

- [x] 4.1 Add Playwright coverage comparing identical data in the production Web Report with mock API and local HTML. Test reload, combined filters, details, JSON fidelity, malformed data, hostile strings and zero external requests. Verify an actual CLI-generated file in integration.
- [x] 4.2 Run Go-only build and race tests, relevant integration and lint checks, pinned Gitleaks, strict OpenSpec validation and the full Web CI suite including viewer drift.
- [x] 4.3 Follow the loopback mock walkthrough and compare the file offline. Inspect actual screenshots at 320 and 1280 CSS pixels in EN/RU and both themes. Check focus, keyboard, contrast and accessibility. Include representative evidence in the implementation PR.
- [x] 4.4 Obtain independent agent review of the implementation, fix findings and repeat affected checks before completion.
