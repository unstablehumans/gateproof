# GateProof Post-MVP Implementation Roadmap

## Source of Truth

Product requirements: `docs/product/gateproof-mvp-requirements.md`

MVP roadmap: `docs/product/implementation-roadmap.md`

Target: completing the deferred MVP capabilities after v0.1.0, before the language expansion (v0.2.0).

The release track (P1–P3) and Product Documentation (D) cover work deferred
from v0.1.0. Both can start after the MVP changes are archived. They may
run in parallel with each other and with independent product tracks.

[Track T — Target selection](target-selection-roadmap.md) builds on completed
Track S and covers shared Go modules, common target gates and directory
selection in CLI and Web.

[Track O — Assessment progress and resource usage](assessment-progress-roadmap.md)
adds live scenario and gate details to Web, then shows memory and disk
usage during execution and records observed peaks in reports.

## Track D — Product Documentation

Help users run an assessment, interpret the evidence and improve their
quality gates. Organize pages by user task, with CLI and Web steps together
where both support the task. Keep contributor material in `docs/developer/`
and operator guidance in the self-hosted documentation owned by change 19.
See [product requirements §§21–23](gateproof-mvp-requirements.md).

Start D01 after archived change 12 and MVP acceptance fixes. Track D can
proceed independently of binary distribution and the downloads site.
Work in order, starting each change after its predecessor is archived.
Use a separate OpenSpec planning PR and implementation PR for each change.

- [x] D01. `bootstrap-product-docs` — independent static Docusaurus site, accessible navigation, local search, EN/RU, light and dark themes, and Docs CI for builds, links and translation parity.
- [x] D02. `integrate-product-docs-workflow` — record the feature documentation workflow below in `AGENTS.md` and `openspec/config.yaml`. Provide a page template and checks for reproducible examples.
- [x] D03. `write-product-quick-start` — introduction, installation from source and one guided assessment on a trusted synthetic project. Show the baseline, a missed defect, a gate improvement and the result of running again.
- [x] D04. `document-assessment-workflows` — local and Git sources, target selection, profiles, scenario filters, parallel execution, progress and cancellation. Include a CLI reference checked against available commands and options.
- [x] D05. `document-configuration-and-gates` — configuration reference, working gate integrations and reusable YAML examples checked by GateProof.
- [x] D05a. `add-product-docs-navigation` — grouped guide links, a persistent desktop sidebar and an accessible mobile drawer in EN/RU.
- [x] D06. `document-scenario-catalog` — generate scenario facts from the built-in catalog. Explain applicability, the defect, expected evidence and remediation with reviewed examples.
- [x] D07. `document-report-interpretation` — annotated reports, verdicts, worked metric examples, incomplete results, filters, findings and saved files. Explain what the results can establish and where uncertainty remains.
- [x] D08. `document-ci-and-troubleshooting` — CI setup, thresholds, exit codes, safe execution, privacy, common failures, recovery steps, FAQ and glossary.
- [x] D09. `integrate-product-help` — synchronized Web and CLI task tabs, an illustrated browser walkthrough, shared concepts, localized contextual help and packaged guides at `/docs/` alongside standalone publication.

### Documentation in feature PRs

Track D owns the site, navigation, editorial conventions and coverage of
existing features. Each product track owns the instructions for the behavior
it changes. Updating a guide in a feature PR does not occupy the Track D
slot. Coordinate shared pages and screenshots before editing.

- Identify user-visible changes and affected guides in the proposal. Include
  documentation and verification in the implementation tasks.
- Update the instructions in the same implementation PR as the feature.
  Until D01 is available, use the relevant README. Once the site exists,
  add a focused page if the broader chapter is still pending. Reuse that
  material when writing the chapter. Internal changes with no effect on
  users need no new guide.
- Give readers the prerequisites, steps, expected result and a way to
  recover from common errors. Use separate linked English and Russian
  pages. Add annotated screenshots, diagrams or terminal output where they
  explain a decision. Use synthetic data and keep examples reproducible.
- Verify changed steps against the feature, inspect screenshots, run the
  available Docs CI checks and include the results in implementation review.
  Describe only functionality available in the corresponding product version.

## Phase P1 — Isolated Execution

- [ ] 15. `implement-isolated-execution` (container runner; was the scope of MVP change 03)
  Container-isolated runner with least privilege: no privileged mode, no Docker socket, no sensitive mounts, no host secret inheritance; CPU/RAM/PID/disk limits; network restriction. Restores the container-by-default posture with explicit native opt-in for trusted projects and no native Web mode (product requirements §18).

## Phase P2 — Developer Experience

- [ ] 16. `implement-interactive-tui` (was MVP change 08)
- [x] 17. [`implement-cli-distribution`](../../openspec/changes/archive/2026-12-23-implement-cli-distribution/proposal.md) — Linux and macOS CLI packaging, shell installation and manual updates from GitHub Releases. See the [release checklist](../developer/cli-release.md).

## Phase P3 — Release Completion

- [ ] 18. `implement-downloads-and-documentation` (was MVP change 13) — website downloads, multi-platform binaries with SHA-256, release notes, contributor guides and links to the user documentation. Track D owns the user site. The TUI and distribution changes own their respective usage and installation guides.
- [ ] 19. `finalize-self-hosted-mvp` (was MVP change 14): deployment instructions, hardening, proxy/trusted CA configuration, corporate authorization and the external security review.

## Milestones

- Change 15: container security posture restored; Web deployments may drop the trusted-environment-only restriction.
- Change 17: Developer Preview.
- D02 establishes the workflow for documenting new features as they ship.
- D08 completes the initial user guides. Feature teams continue maintaining them.
- Change 19 and D08 complete the self-hosted release and documentation milestones.

## Development Constraints

- The MVP roadmap constraints apply, including one active change per track from planning through archive, language-agnostic architecture and automated tests for every change.
- Keep Docs CI independent. Building and testing the CLI or Web application must not require the documentation toolchain.
- Security requirements deferred by requirements v1.1 apply from change 15 onward; until then the trusted-environment assumptions of the MVP hold.
