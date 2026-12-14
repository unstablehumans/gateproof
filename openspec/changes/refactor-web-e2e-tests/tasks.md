# Implementation tasks

## 1. Establish the comparison

- [ ] 1.1 After planning approval and merge, branch from current main. Read the change, check Web ownership and record any drift from the [audit](audit.md) on the implementation base.
- [ ] 1.2 Inventory collected titles, projects, matrix states, assertions and screenshot paths. Reproduce the mock exhaustion case before changing teardown. Repeat the timed baseline on the comparison host.
- [ ] 1.3 Add failing tests for resource release after interrupted work, explicit revocation and foreign context ownership. Exercise teardown failures without committing an intentionally failing suite.

## 2. Isolate resources and inputs

- [ ] 2.1 Implement test-scoped mock ownership, checked cleanup and disposal of extra contexts, pending routes and listeners. Cover navigation, failure and repeat runs with one server.
- [ ] 2.2 Test fresh scenario variants, valid contract replies and rejection of accidental malformed data. Keep deliberate error bodies and exact file inputs distinct. Run unit and integration checks for shared support.
- [ ] 2.3 Centralize mock addresses, synthetic source data, contract replies and download capture. Verify strict production guards and offline request restrictions independently.

## 3. Migrate the journeys

- [ ] 3.1 Share preference controls and matrix enumeration. Migrate entry and Home while retaining strict asset, privacy, history, keyboard and demo checks.
- [ ] 3.2 Migrate project setup, editor and selection. Test declined and malformed replacements, valid recovery, stale setup, reinspection and consent reset.
- [ ] 3.3 Migrate execution and mock client journeys. Test the exact reviewed upload with overrides, queue refusal and explicit retry, uncertain delivery across reload and interrupted cancellation followed by completion. Preserve real SSE, replay cursors and isolation.
- [ ] 3.4 Migrate report, standalone viewer and import. Test HTML failure, authorized retry, malformed 401 and 404 denials, duplicate-key and encoding failures and offline recovery. Retain exact bytes, precision, file names and image parity.
- [ ] 3.5 Reuse neutral UI components in live only where equivalent. Preserve revision checks, session boundaries, native outcomes, expiry, CLI replay and cleanup.
- [ ] 3.6 In both live browsers check the pinned GitHub page flow for HTTP 403 policy denial, revalidation, zero launches through acknowledgment, one explicit launch and fresh authorized JSON and HTML downloads.
- [ ] 3.7 For each migration, demonstrate failure detection with a controlled negative case before accepting the passing path. Check the affected spec alone and with neighbors. Map each previous assertion group and screenshot to its successor.

## 4. Measure and verify

- [ ] 4.1 Compare file and case scheduling at bounded worker counts using the audit protocol. Repeat the original and expanded workloads. Reject unstable changes and report raw timings, medians, dispersion, slow cases, worker utilization and failure counts.
- [ ] 4.2 Run the full standalone suite with one worker and in parallel, then repeat it twice against one server pair. Confirm resource cleanup and no coverage loss. Recheck screenshot stability and document the visual regression decision.
- [ ] 4.3 Update contributor instructions in English with isolation rules, commands, reproduction steps and evidence locations. Run locked installation and every Web CI step including Playwright against the production build and mock. Run trusted TestLiveWeb separately per the Web README.
- [ ] 4.4 Walk the synthetic loopback mock. Inspect actual screenshots for EN/RU, dark/light and 320/1280 CSS pixels. Verify keyboard order, visible focus, layout, contrast and axe. Include representative evidence, the coverage map and measurements in the implementation PR.
- [ ] 4.5 Validate OpenSpec, check the diff and scan for secrets. Obtain independent implementation review, fix and recheck findings and repeat affected gates. Keep implementation and archive separate.
