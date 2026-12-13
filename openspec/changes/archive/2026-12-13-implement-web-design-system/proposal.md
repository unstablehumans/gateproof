# Proposal

## Why

W01 delivers a working entry page. Before the report, configuration and
execution screens arrive, contributors need a consistent way to present dense
technical information and users need a readable interface in either language
and theme.

## What Changes

- Establish the responsive Web shell for the two MVP sections. Preserve
  the standalone entry page and keep both destinations usable without an API.
- Apply the selected **B — Analytical Workspace** direction with compact
  typography, graphite surfaces, restrained borders and a turquoise accent.
  Provide equivalent light and dark themes.
- Provide accessible shared controls, panels and status labels. Keep severity,
  outcome and incomplete coverage independently readable.
- Bundle English and Russian UI messages. Allow people to switch language and
  theme without losing their current location or keyboard focus.
- Add component and browser coverage to the existing Web verification path.

## Capabilities

### New Capabilities

- `web-design-system` — responsive shell, navigation, themes, accessible
  interaction and presentation of supplied status information.
- `web-localization` — browser language selection, local UI translations,
  fallback and preservation of technical values.

### Modified Capabilities

None. The Web foundation (`web-frontend`) and shared
localization rules (`localization`) continue to apply.

## Impact

- **Track.** [Phase 4A, W02](../../../../docs/product/implementation-roadmap.md)
  depends on archived W01 (`bootstrap-web-frontend`). It can proceed
  independently of Phase 2, W03, W04 and the backend.
- **Requirements.** [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md)
  §§2, 4, 8, 11, 16–18, 21 and 23 cover shared semantics, layout, status
  visibility, localization, privacy and verification.
- **Ownership.** Phase 4A owns the Web presentation and its translations.
  Phase 2 owns the shared report model. The engine supplies status and
  evaluation semantics. Web API contracts belong to W03. W02 changes none
  of those contracts.
- **Footprint.** Future implementation affects `web/`, its dependency
  lockfile and developer notes, and W02 task tracking. Use existing Web CI.
  Preserve Go code, dependencies, tests, CI and Core specifications.

## Non-Goals

No API client, mock service, server, session handling or repository access.
No product Home content, demo report, dashboard, matrix, evidence drawer,
assessment forms or execution flow. No additional product sections or
public component gallery. No calculation of applicability, verdicts,
completeness or metrics in the browser.
