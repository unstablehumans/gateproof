# Tasks

Start only in a separate implementation PR after planning approval and
merge. Reread W07a, W02–W04 and the existing Preview requirements.
Coordinate shared edits and Playwright ports with the lead. For each
behavior run a failing test first, implement the smallest passing change
and rerun affected checks. Use synthetic data only.

## 1. Entry and source validation

- [x] 1.1 Test and add the setup action to the existing empty Online Assessment entry. Verify both primary destinations, direct navigation, focus, static reload and no calls on opening or editing.
- [x] 1.2 Test URL validation and source construction. Cover missing, malformed, non-HTTPS, local, credential-bearing, query and fragment inputs, omitted ref, branch, tag and SHA. Confirm invalid input prevents all requests and native submission.
- [x] 1.3 Add labeled fields, source guidance and correction messages with W02 tokens and matching EN/RU keys. Test field associations, keyboard focus, literal values and preference changes.

## 2. Inspection and target selection

- [x] 2.1 Test and connect explicit bootstrap, session reuse, capabilities and inspection through W03. Verify call order, exact submitted body, pending feedback, duplicate suppression and no calls beyond inspection.
- [x] 2.2 Verify failure handling at each step. Cover bad requests, denial, unsupported language, unavailable service, malformed responses, transport errors and explicit retry without leaking input or error payloads.
- [x] 2.3 Render and test full resolved revisions, both configuration indicators and target identities. Verify exact language matching, new capability IDs, empty results, duplicate IDs across languages, unsupported and mixed candidates.
- [x] 2.4 Test and implement one explicit selection, replacement and invalidation on either field edit or reinspection. Verify selection and preference changes issue no requests.
- [x] 2.5 Exercise expiry during and after inspection, invalid deadlines, hidden tabs, navigation, reload and browser page restoration. Test capabilities and inspection HTTP 401 with valid errors, malformed JSON, unexpected Content-Type and invalid error structures. Verify current 401 responses clear the draft and abort without automatic bootstrap, while superseded responses including 401 leave newer drafts untouched.
- [x] 2.6 Run browser integration against W04 with public, pre-approved private and missing-configuration examples, supported refs, denial and unsupported language. Check synthetic sensitive markers, hostile labels, requests, history, storage and logs.

## 3. Preview and documentation in the same PR

- [x] 3.1 Add failing inventory and browser checks. Register stable EN/RU setup examples covering entry, form, invalid input, held loading, success with and without configuration, selection, empty, unsupported and ambiguous targets, access loss and each distinct failure.
- [x] 3.2 Connect controlled synthetic sources and in-memory setup responses to the product UI. Verify valid examples against W03, rejection of unexpected operations, no real input collection or network fallback and unchanged report transport.
- [x] 3.3 Test the built Preview under `/gateproof/` without API interception. Verify each example and interactive state, direct links, reload, history, case replacement, published report links, static requests only, no cookies and preference-only storage.
- [x] 3.4 Verify both build orders and production exclusion of mock and Preview material. Confirm a Preview link cannot activate synthetic responses in production and W04 remains loopback-only.
- [x] 3.5 Update `web/README.md` with bilingual setup and Preview walkthroughs. Exercise the documented cases and extend the deployed-site browser check with a synthetic inspection while preserving existing checks.

## 4. Before implementation completion

- [x] 4.1 Run Playwright on the application and Preview across EN/RU × dark/light × 320/1280 CSS pixels. Verify keyboard interaction, focus, accessible names, axe, contrast, long labels, full SHA wrapping, overlap and overflow.
- [x] 4.2 Open and visually inspect actual screenshots across that matrix including editing, errors, loading, target selection, empty and expired states. Fix defects, repeat affected inspections and attach representative evidence to the implementation PR.
- [x] 4.3 Obtain independent review from another agent who did not implement W07a. Check scope, session lifecycle, security, selection, Preview isolation and compatibility with Track A. Address findings, rerun affected checks and inspections, and record review outcomes.
- [ ] 4.4 Run frozen install, `pnpm api:check`, `pnpm check`, `pnpm typecheck`, `pnpm test`, both builds and `pnpm test:e2e`. Verify the Preview artifact, strict OpenSpec validation, Gitleaks, whitespace, CI and unchanged Phase 2 and API contracts.

## 5. After implementation merge

- [ ] 5.1 Confirm automatic Pages publication of the merged revision. Check the live URL in a fresh Playwright browser, including setup, target selection, direct reload, report navigation and static-only requests. Record the URL, revision and outcome before requesting archive approval.
