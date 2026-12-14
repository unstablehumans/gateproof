## Why

A run launched 29 minutes after inspection can lose its owner, its
runner and its results one minute later, even with time left in the
assessment budget. The browser also rejects a snapshot whose deadline
differs from the initial session deadline. A reviewer needs time to
inspect and save each result without managing a browser session.

## What Changes

- Keep automatic cookie ownership on **Inspect project**. Hide session
  terminology and timers throughout setup, progress and recovery.
- Protect an authorized launch, queue wait and execution from setup expiry.
  Preserve the reviewed execution budget, cancellation and revocation.
- Keep each terminal result for 24 hours by default, measured from its
  own terminal transition. Display only **Available until** / **Доступен до**
  with a timestamp and time zone on the report. Reclaim expired data.
- Offer **Download HTML** alongside JSON for an authorized schema 2 online report.
  Reuse the offline viewer and preserve the full public document.
- **BREAKING** for clients tied to a fixed expiry. Coordinate session and
  snapshot semantics across the server, typed client, examples and mock.
  Deploy matching assets together.

## Scope and ownership

Phase 4C integration follow-up after archived 10, 11, 12,
`repair-loopback-web-setup` (#97) and `add-cli-html-report` (#94).
The approved Web HTML exception is limited to the owner downloading
an existing report. See [MVP requirements](/docs/product/gateproof-mvp-requirements.md)
§§8, 13, 16–19, 21, 23–25 and 28. This plan leaves the independent
dependency cache change and its engine contracts alone.

### Modified Capabilities

- Phase 4B owns `assessment-backend` and operator policy.
- Backend and Web jointly own `web-api-contracts` and the migration.
  Phase 4A owns `web-mock-api`, generated client and fixtures.
- Web Assessment owns `web-project-setup`, `web-configuration-editor`,
  `web-scenario-selection` and `web-assessment-execution`.
- Web Reporting owns `web-report-overview` and `web-evidence-details`.
  Coordinate viewer reuse with Phase 2, which owns public report data
  and the CLI viewer. Preserve schema, CLI behavior and independent builds.

## Non-goals

No accounts, sharing links, persistent history, storage across restarts,
new server export endpoint, demo downloads, execution policy changes,
automatic execution, PDF or SARIF export. This PR contains planning only.
