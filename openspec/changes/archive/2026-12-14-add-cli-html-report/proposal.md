## Why

A developer running GateProof locally or in CI can save JSON but cannot
open the same interactive report that a Web user sees. A single offline
HTML file lets a reviewer inspect that scan without running a service,
uploading project data or repeating the assessment.

## What Changes

- Add `html` to the existing `scan --format` choices. Keep terminal as
  the default and preserve JSON, YAML v1, stderr progress and CI exit codes.
- Use the Web Report layout, styles, EN/RU strings, themes, filters,
  matrix and evidence details. Replace session expiry with local file
  context and let the JSON button save the full embedded report.
- Ship the viewer in the standalone binary. Verify that a clean Go build
  works offline with its Go dependencies and that the viewer matches Web.

From a trusted project, choose one output per invocation and keep the
destination outside the source tree.

```sh
gateproof scan --format json > ../gateproof-report.json
gateproof scan --format html > ../gateproof-report.html
```

## Capabilities

### Modified Capabilities

- `cli` adds an explicit HTML output option to scan.
- `reporting` defines offline presentation, safe embedding and recovery
  of the public schema 2 document.
- `web-frontend` clarifies how the CLI can carry the shared viewer
  while keeping Go and Web builds independent.

## Impact

This is an independent, user-requested post-MVP reporting change.
[MVP v1.2](/docs/product/gateproof-mvp-requirements.md) §§13 and 24
exclude standalone HTML from v0.1.0. Preserve §§2, 8, 11–14, 16–18,
21 and 23 for shared evaluation, CLI behavior, Web parity and safety.
No product requirements, release commitments or roadmaps change.
[Roadmap](/docs/product/implementation-roadmap.md) prerequisites 07,
W05a–c and 12 are archived.

Phase 2 owns scan, the public model and saved reader. Phase 4A Reporting
owns the shared views, localization, styles and Web checks. Coordinate
these boundaries in planning review. Keep the new scan requirement
additive alongside `parallelize-scenario-execution` (scheduling and
`--parallel`) and `polish-cli-experience` (terminal presentation).
Leave `repair-loopback-web-setup`, API v1 and backend sessions alone.

## Non-goals

No HTML input, conversion command, changes to `report FILE` output
options, YAML format extension, automatic file writes, browser launch,
Web HTML export, deployment, PDF, SARIF or changes to assessment logic.
