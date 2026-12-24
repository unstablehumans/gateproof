# GateProof MVP Implementation Roadmap

## Source of Truth

Product requirements: `docs/product/gateproof-mvp-requirements.md`

The [post-MVP roadmap](post-mvp-roadmap.md) includes an independent
[Product Documentation track](post-mvp-roadmap.md#track-d--product-documentation)
for user guides and ongoing documentation in feature PRs.

Target release: v0.1.0

Implement changes incrementally. Each change must be specified, implemented, tested, reviewed, and archived before dependent changes begin.

Scope note (requirements v1.1): container-isolated execution, the entire Developer Experience phase (TUI, CLI distribution) and the entire MVP Release phase (downloads and documentation, self-hosted finalization) moved to the post-MVP roadmap. Gates execute natively on the host in MVP. Change and phase numbering is preserved; gaps mark moved changes.

## Phase 1 — Core Foundation

- [x] 01. `bootstrap-core-architecture`
- [x] 02. `implement-project-and-configuration`
- [x] 03. `implement-native-execution` (rescoped from `implement-isolated-execution`; container isolation moved to the post-MVP roadmap)

## Phase 2 — Working CLI

- [x] 04. `implement-first-assessment`
- [x] 05. `expand-quality-gate-adapters`
- [x] 06. `complete-scenario-catalog`
- [x] 07. `complete-cli-and-reporting`
- [x] [`match-scanner-diagnostics`](../../openspec/changes/archive/2026-12-24-match-scanner-diagnostics/proposal.md) — require defect-specific scanner diagnostics for detection and blocking credit (#174).

## Phase 4 — Web Platform

### Development tracks

Phase 2 and Phase 4A can start independently after 03. Phase 2 keeps its
existing sequence and has no Web prerequisites. Independent tracks may run
in parallel with one active change per track. Each change needs its own
planning PR, approval and merge before a separate implementation PR.
Sync the specifications and archive each completed change in its
implementation PR. Start dependent changes after that PR merges.
An open planning PR in one track does not block another track.

Phase 2 owns the shared versioned report model introduced in 04 and extended
in 07. Phase 4A uses the available reporting specification and synthetic
fixtures. Mark unresolved fields as provisional. The Web track adapts its
client and fixtures to the shared model as it evolves. The engine remains
responsible for evidence evaluation, verdicts and metrics.

### Phase 4A — Web Frontend

Develop the SPA in `web/` against a mock API. Phase 4A owns `api/` until
Phase 4B starts. From then on Frontend and Backend coordinate contract changes.
Use separate Web CI and `web-*` OpenSpec capabilities. Keep Go code,
dependencies, Core specifications and Go CI unchanged. Building and testing
the CLI must remain independent of Node.js, pnpm and built Web assets.

W01 starts after 03. W02 and W03 each depend on W01. W04 follows W03.
W05a follows W02 and W04. W05b follows W05a.
The remaining work runs in two independent subtracks. Each allows one
active change from planning through archive. A pending review or approval
in one subtrack does not block the other.

Before work begins, the coordinator assigns owners for shared changes to
routing, localization, UI components, the API and its client.
The coordinator checks compatibility across both subtracks.

#### Archived foundation and reporting

- [x] W01. `bootstrap-web-frontend` — SPA build, tests and independent Web CI.
- [x] W02. `implement-web-design-system` — responsive layout, accessible components, light and dark themes, EN/RU.
- [x] W03. `define-web-api-contracts` — OpenAPI, REST and SSE schemas, session and error semantics, typed client and contract examples.
- [x] W04. `implement-web-mock-api` — deterministic fixtures checked against the contracts, simulated progress, failures, cancellation and expiry. Exclude mocks from production.
- [x] W05a. `implement-web-report-overview` — revision, target, baseline, metrics, categories, completeness and high/critical escapes.
- [x] W05b. `implement-web-report-analysis` — Scenario × Gate matrix, scenario table and filters.

#### Track A — Reporting & Home

Start W05c after W05b is archived and W06 after W05c is archived.

- [x] W05c. `implement-web-evidence-details` — gate results, evidence, recommendations and JSON download.
- [x] W06. `implement-web-home` — purpose, methodology, clearly labeled demo using the report views and entry to Online Assessment.

#### Track B — Assessment Setup

Start W07a after W02 and W04 are archived. W07b follows archived W07a.
Start W07c after both W07b and `remove-web-ui-preview` are archived.

- [x] W07a. `implement-web-project-setup` — Git URL, ref, resolved revision and single target selection.
- [x] W07b. `implement-web-configuration-editor` — repository YAML, upload, template, editing and validation diagnostics.
- [x] W07c. `implement-web-scenario-selection` — catalog, profiles, categories, scenario selection and configuration review.

#### Integration

Start W08 only after both W05c and W07c are archived. W08 can run
alongside W06. Phase 4A requires both W06 and W08.

- [x] W08. `implement-web-assessment-execution` — native execution warning, launch, baseline, progress, masked logs, cancellation, reconnect, refresh, session expiry and transition to Report.

#### Frontend review tooling

- [x] W-P. `implement-web-ui-preview` — historical review site introduced between W05a and W05b.
- [x] `remove-web-ui-preview` — retire W-P and disable GitHub Pages after the W06 and W07b archives, before W07c.

Use [`pnpm dev:mock`](../../web/README.md#local-mock-api) for manual review.
The Demo Report remains part of the application. Test changed screens
and states directly in the product suites within the implementation PR.
Inspect Playwright screenshots in both languages and themes at 320 and
1280 CSS pixels. Verify keyboard interaction, focus, contrast and layout.
Obtain independent review from an agent who did not implement the change,
then fix and recheck findings. No separate site or deployment is required.

### Phase 4B — Assessment Backend

Start after 07 and W03. Backend work can proceed alongside the remaining
Phase 4A changes. Reconcile the Web contracts with the shared report model.

- [x] 10. `implement-secure-assessment-backend` — versioned API, authorized Git sources, command policy, queue, separate native runner, session isolation and cleanup.

### Phase 4C — Web Integration

Start 11 after Phase 4A (W06 and W08) and 10. Start 12 after 11.
Verify both changes against the real backend in a trusted environment.
Mock results alone cannot satisfy the Web acceptance criteria in MVP
§§16–19, 23 and 25.

- [x] 11. `implement-web-assessment` — integrate the SPA with the Go server, verify real assessments of public and approved private repositories, progress, cancellation, session recovery and cleanup.
- [x] 12. `implement-web-reporting` — verify the shared report, evidence, JSON export, session-bound access and expiry end to end in both locales and themes.
- [x] [`isolate-web-mock-session-cookie`](../../openspec/changes/archive/2026-12-23-isolate-web-mock-session-cookie/proposal.md) — isolate local mock access from gpweb and guide users through repeated inspection failures (#168).

## Milestones

- Change 04: First working end-to-end assessment.
- Change 07: Fully functional CLI.
- W01 and W02 establish the Web build and design system respectively.
- W04 enables independent development against the mock API.
- W05c completes report analysis, evidence and download.
- W06 makes Home and the demo report available for review.
- W07c completes the assessment setup flow.
- W08 completes the frontend flow against the mock API.
- Change 12: MVP scope complete — CLI and Web with native execution, delivered from source.

## Development Constraints

- Respect track dependencies and coordinate cross-track changes with their owners.
- Do not implement post-MVP roadmap items within MVP changes.
- Preserve the language-agnostic architecture.
- Go is the only assessed language in MVP. JavaScript and TypeScript assessment follows MVP. This restriction does not apply to Web UI development.
- Security requirements apply from the beginning; gates execute natively on the host in MVP, so MVP deployments are trusted-only.
- Every change must include automated tests.
- Product requirements must not be modified without explicit approval.
