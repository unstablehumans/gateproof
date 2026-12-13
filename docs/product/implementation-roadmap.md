# GateProof MVP Implementation Roadmap

## Source of Truth

Product requirements: `docs/product/gateproof-mvp-requirements.md`

Post-MVP roadmap: `docs/product/post-mvp-roadmap.md`

Target release: v0.1.0

Implement changes incrementally. Each change must be specified, implemented, tested, reviewed, and archived before dependent changes begin.

Scope note (requirements v1.1): container-isolated execution, the entire Developer Experience phase (TUI, CLI distribution) and the entire MVP Release phase (downloads and documentation, self-hosted finalization) moved to the post-MVP roadmap. Gates execute natively on the host in MVP. Change and phase numbering is preserved; gaps mark moved changes.

## Phase 1 — Core Foundation

- [x] 01. `bootstrap-core-architecture`
- [x] 02. `implement-project-and-configuration`
- [ ] 03. `implement-native-execution` (rescoped from `implement-isolated-execution`; container isolation moved to the post-MVP roadmap)

## Phase 2 — Working CLI

- [ ] 04. `implement-first-assessment`
- [ ] 05. `expand-quality-gate-adapters`
- [ ] 06. `complete-scenario-catalog`
- [ ] 07. `complete-cli-and-reporting`

## Phase 4 — Web Platform

- [ ] 10. `implement-secure-assessment-backend`
- [ ] 11. `implement-web-assessment`
- [ ] 12. `implement-web-reporting`

## Milestones

- Change 04: First working end-to-end assessment.
- Change 07: Fully functional CLI.
- Change 12: MVP scope complete — CLI and Web with native execution, delivered from source.

## Development Constraints

- Do not implement future changes prematurely.
- Do not implement post-MVP roadmap items within MVP changes.
- Preserve the language-agnostic architecture.
- Go is the only supported language in MVP.
- JavaScript and TypeScript are the next supported languages.
- Security requirements apply from the beginning; gates execute natively on the host in MVP, so MVP deployments are trusted-only.
- Every change must include automated tests.
- Product requirements must not be modified without explicit approval.
