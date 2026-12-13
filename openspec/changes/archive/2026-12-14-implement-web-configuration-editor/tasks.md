# Tasks

Start only in a separate implementation PR after planning approval and
merge. Reread W07a, W02–W04, Preview and configuration requirements.
Coordinate shared files and Playwright ports with the lead. For each
behavior run a failing test first, implement the smallest passing change,
then rerun affected checks. Use only synthetic data.

## 1. Source and editor

- [x] 1.1 Test and add configuration controls after successful inspection, including discovery without any target. Preserve empty entry, inspection and target selection without configuration requests.
- [x] 1.2 Cover the available and absent repository source, private reference, explicit replacement, source switching, restoration of text and absence of merge, implicit template or fallback.
- [x] 1.3 Add and test the multiline editor with W02 styling, EN/RU labels, secret guidance, literal pasted text, keyboard navigation, correction feedback and no native submission.
- [x] 1.4 Test and implement single local file loading, explicit replacement, cancellation, failure, same-file retry and clearing the picker. Verify no file request, filename disclosure or automatic validation.
- [x] 1.5 Test strict UTF-8, BOM, blank input, multi-byte limits below, at and above 1 MiB, CRLF, final newline and whitespace before and after edits. Use controlled transport to distinguish document size from W04 request limits.
- [x] 1.6 Test and connect explicit template retrieval through W03. Cover confirmation before replacing text, editable success, held loading, duplicate suppression, invalid responses and preservation of the draft on recoverable failure.

## 2. Validation, targets and session

- [x] 2.1 Test and send exact W03 Setup bodies using the inspected URL and SHA with one source and optional chosen target. Verify omission of ref and selection, session reuse, pending feedback, duplicate suppression and no automatic requests.
- [x] 2.2 Cover valid discovery and validation with and without a prospective ID. Verify a command-free template, no readiness claim, no exposed ID and no catalog, run or execution calls.
- [x] 2.3 Test and reconcile returned candidates with explicit target selection. Cover new language IDs, empty and narrowed sets, duplicate IDs across languages, unsupported candidates and mismatched or missing resolved identities. Test clearing a choice and discovery after rejection.
- [x] 2.4 Test safe localized feedback for each W03 template and validation failure, missing or multiple diagnostics, partial or absent coordinates, malformed bodies, unknown codes and transport errors. Verify manual recovery and STALE_SETUP requiring reinspection.
- [x] 2.5 Verify immediate invalidation on document, source or target changes, Git URL/ref edits and reinspection. Exercise delayed or competing reads, template and validation responses, including superseded HTTP 401 and edits reverted to earlier values.
- [x] 2.6 Verify the fixed deadline, hidden tabs, same-tick navigation, Home, Demo Report when available, skip link, history, reload, page hide and restoration. Test current HTTP 401 for both operations with valid errors, malformed JSON, unexpected Content-Type and invalid structure. Verify complete clearing without bootstrap or replay.
- [x] 2.7 Exercise the built UI against W04 using repository, absent configuration, exact `mock/explicit.yaml`, template and edited one-hour example. Test target mismatch, policy denial, JSON body rejection and `version: synthetic-private-value` without trailing LF for location diagnostics.
- [x] 2.8 Check hostile input and sensitive markers in the DOM, requests, errors, history, storage, console and logs. Verify no markup interpretation, credentials, command execution or input disclosure outside the active document and intended validation body.

## 3. Preview and documentation in the same PR

- [x] 3.1 Add failing inventory and browser checks for every distinct editor state. Cover both source options, empty and populated documents, simulated file and edit transitions, template, loading, validation, discovery, conflicting targets, diagnostics, recoverable failures, stale setup and expiry.
- [x] 3.2 Extend existing bilingual cases and the local setup transport with contract-checked synthetic examples. Reuse product components. Test fixed input only, no real file selection or user text collection, rejection of unexpected requests and no network fallback.
- [x] 3.3 Test built Preview under `/gateproof/` with direct links, reload, history, case replacement and existing reports. Check static requests without interception, no cookies and preference-only storage. Verify both build orders and production exclusion of mock and Preview material.
- [x] 3.4 Update `web/README.md` with tested EN/RU walkthroughs, file and mock limits and synthetic examples. Extend deployed-site browser checks to cover configuration validation while preserving setup, report and Home checks.

## 4. Before implementation completion

- [x] 4.1 Run Playwright in the application and Preview across EN/RU × dark/light × 320/1280 CSS pixels. Verify keyboard operation, focus, accessible names, axe, contrast, long lines, wrapped errors, overlap and overflow.
- [x] 4.2 Open actual Playwright screenshots throughout the matrix including editing, file and template states, pending, valid, diagnostic, stale and expired views. Resolve defects, repeat affected inspections and attach representative evidence to the implementation PR.
- [x] 4.3 Obtain independent review by an agent who did not implement W07b. Check scope, privacy, file handling, session races, target identity, Preview isolation and compatibility with Track A. Address findings, rerun affected checks and record review outcomes.
- [x] 4.4 Run frozen install, `pnpm api:check`, `pnpm check`, `pnpm typecheck`, `pnpm test`, both builds and `pnpm test:e2e`. Verify the Preview artifact, strict OpenSpec validation, Gitleaks, whitespace, CI and unchanged Phase 2 and API contracts.

## 5. After implementation merge

- [ ] 5.1 Confirm automatic Pages publication of the merged revision. Check the live URL in fresh Playwright, including synthetic configuration, validation, diagnostics, direct reload, report navigation and static-only requests. Inspect screenshots and record the URL, revision and outcome before requesting explicit archive approval.

The user explicitly waived live GitHub Pages verification for W07b and authorized archival without it. Task 5.1 was skipped and remains unchecked.
