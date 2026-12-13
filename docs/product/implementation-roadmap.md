# GateProof MVP Implementation Roadmap

## Source of Truth

Product requirements: `docs/product/gateproof-mvp-requirements.md`

Target release: v0.1.0

Implement changes incrementally. Each change must be specified, implemented, tested, reviewed, and archived before dependent changes begin.

## Phase 1 — Core Foundation

- [x] 01. `bootstrap-core-architecture`
- [ ] 02. `implement-project-and-configuration`
- [ ] 03. `implement-isolated-execution`

## Phase 2 — Working CLI

- [ ] 04. `implement-first-assessment`
- [ ] 05. `expand-quality-gate-adapters`
- [ ] 06. `complete-scenario-catalog`
- [ ] 07. `complete-cli-and-reporting`

## Phase 3 — Developer Experience

- [ ] 08. `implement-interactive-tui`
- [ ] 09. `implement-cli-distribution`

## Phase 4 — Web Platform

- [ ] 10. `implement-secure-assessment-backend`
- [ ] 11. `implement-web-assessment`
- [ ] 12. `implement-web-reporting`

## Phase 5 — MVP Release

- [ ] 13. `implement-downloads-and-documentation`
- [ ] 14. `finalize-self-hosted-mvp`

## Milestones

- Change 04: First working end-to-end assessment.
- Change 07: Fully functional CLI.
- Change 09: Developer Preview.
- Change 12: Fully functional Web assessment.
- Change 14: MVP release.

## Development Constraints

- Do not implement future changes prematurely.
- Preserve the language-agnostic architecture.
- Go is the only supported language in MVP.
- JavaScript and TypeScript are the next supported languages.
- Security requirements apply from the beginning.
- Every change must include automated tests.
- Product requirements must not be modified without explicit approval.
