# Proposal

## Why

Phase 4A needs a way to build and verify the Web client while Phase 2 develops
the CLI. A small, independently runnable application lets both tracks make
progress without a running backend or a dependency on each other's toolchains.

## What Changes

- Establish one frontend package in `web/` with a local development server,
  a minimal accessible GateProof entry page and a self-contained static build.
- Record the toolchain and dependencies needed to reproduce the build. Document
  the commands for development, quality checks and preview from a clean checkout.
- Verify the entry page at component level and in a browser against the built
  assets. Run the Web checks in a separate CI workflow.
- Preserve the existing Go build, tests and workflow on a clean checkout and
  when Web dependencies and build outputs are present.

## Capabilities

### New Capabilities

- `web-frontend` — independent development, static delivery and verification
  of the browser application.

### Modified Capabilities

None.

## Impact

- **Track and prerequisite.** [Phase 4A, W01](../../../../docs/product/implementation-roadmap.md)
  depends on archived change 03 (`implement-native-execution`). It has no
  dependency on changes 04–07 or 10. W02 and W03 can follow the W01 archive.
- **Requirements.** [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md)
  §§2, 4, 16, 18–20 and 23 cover the shared engine, Web interface, trusted
  operation, self-hosting, source builds and testing. W01 establishes the
  foundation for the Web acceptance criteria in §25.
- **Ownership.** Phase 4A owns `web/` and the separate Web workflow. Phase 2
  owns the shared versioned report. Phase 4A will define the Web contracts in
  W03 and coordinate them with Phase 4B when it starts. W01 consumes and
  changes no shared contracts.
- **Implementation footprint.** Limit the future implementation to `web/`
  (including its developer notes and ignore rules), `.github/workflows/web-ci.yml`
  and W01 task tracking. Preserve Go sources, modules, CI and Core specifications.

## Non-Goals

- Design tokens, themes, EN/RU controls and navigation belong to W02.
- API schemas, generated clients, SSE and mocks belong to W03–W04.
- Report, Home, project setup and execution screens belong to W05–W08.
- No assessment logic, repository access, command execution, server,
  session management, Go embedding or production deployment.
- No change to approved MVP requirements or supported assessment languages.
