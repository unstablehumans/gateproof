# Design

## Context

The repository has a Go module, a Go CI workflow and no Web package.
[W01](proposal.md) establishes the first executable boundary of Phase 4A.
The first consumer is a contributor who needs to verify the client before
any assessment endpoints exist.

## Goals and non-goals

A clean checkout should support two independent workflows. A Web contributor
can build and test a browser application using only the Web prerequisites.
A CLI contributor can run the existing Go commands without a Web install.
Only a neutral entry page is needed to exercise these boundaries.

The chosen visual direction is **B — Analytical Workspace**. W02 will address
the dark-first design, light theme, compact typography and accessible status
styles. The matrix and scenario detail panel belong to W05b and W05c.
W01 does not turn the exploratory HTML mockup into production code.

## Decisions

### D1. One package and one static artifact

Use React, strict TypeScript and Vite in a single private package rooted at
`web/`, with pnpm. Run all Web commands from that directory. A root workspace
and task orchestrator would add coordination overhead for one package.
Server-side rendering would add a runtime service to a self-hosted application
whose initial page can be served entirely from static files.

- `web/index.html` sets the title and supplies the mount point.
- `web/src/main.tsx` mounts the application. `web/src/app/` owns composition,
  starting with a main landmark and a single visible `GateProof` heading.
  Keep the heading in React so a failed bundle cannot pass the smoke test.
- Colocate component tests with their subjects. Keep browser tests in
  `web/e2e/`. Create further directories only with their first consumer.
- Produce `web/dist/index.html` and local assets under `web/dist/` for an
  origin-root deployment. Ignore dependencies, output, local environment
  files, test reports and caches inside `web/`. Commit the lockfile.
  A future Go server can serve this directory's contents without Node.js.
  Asset embedding, fallback routes and deployment prefixes are decisions for 11.

### D2. Keep the application boundary small

As the client grows, `app` composes pages, pages compose features, and reusable
UI and infrastructure live in `shared`. Keep dependencies directed toward
shared code. Use named modules, explicit props and local state. Avoid empty
layers, a global store and generic API abstractions during bootstrap.

Introduce other libraries when their behavior is in scope. W02 can bring in
Tailwind CSS, shadcn/ui, i18next and routing. W03 owns typed API access,
W04 owns MSW, and later consumers can add TanStack Query, TanStack Table
and CodeMirror. Charting remains a W05 decision. The browser will consume
language capabilities, verdicts, evidence and metrics from the shared engine
through the API. Client-side TypeScript adds no assessed language.

### D3. Reproducible checks

Choose mutually compatible, supported releases in the implementation PR.
Record the exact Node.js LTS patch in `web/.node-version`, the exact pnpm
release in `web/package.json` via `packageManager`, and the resolved dependency
graph in `web/pnpm-lock.yaml`. Use the same pins locally and in CI. Review
dependencies and explicitly authorize only required install scripts.

Provide the following interface in `web/README.md`, including prerequisites,
browser provisioning, commands and output locations.

| Command from `web/` | Contract |
| --- | --- |
| `pnpm install --frozen-lockfile` | Install the recorded dependency graph or fail on drift. |
| `pnpm dev` | Start local development on loopback. |
| `pnpm check` | Run Biome formatting and lint checks without rewriting files. |
| `pnpm typecheck` | Check application, tests and tooling with TypeScript, without emitting runtime files. |
| `pnpm test` | Run Vitest once with React Testing Library and a DOM environment. |
| `pnpm build` | Produce a fresh production artifact in `dist/`. |
| `pnpm preview` | Serve that artifact locally for verification. |
| `pnpm test:e2e` | Start a dedicated preview of the preceding build and run Playwright in Chromium. |

Use `strict`, `noUncheckedIndexedAccess` and `exactOptionalPropertyTypes`.
Keep type checking explicit so a successful asset build cannot mask type
errors. Biome owns formatting and linting. Check production and test code
while excluding generated output and dependencies.

### D4. Verify the built page independently of the component

The component test finds the heading by role within the main landmark.
Playwright loads and reloads the built root with a fresh browser context,
checks the title and rendered heading, and fails on uncaught page errors,
failed asset requests, error responses or unexpected network destinations.
Observe requests before navigation and block external traffic while recording
attempts. Do not rely on a screenshot or a development server to prove the
production bundle works. Start with one browser for a short bootstrap check.

Keep both local servers on loopback. Give the preview a fixed test port,
fail on port conflicts and prohibit reuse of an existing server. Shut it down
after the run. Development and preview servers are local tools only.
Keep secrets, credentials, assessment data and external embeds out of the
client. Use only shipped assets and synthetic test data.

### D5. Separate CI and Go compatibility

Add `.github/workflows/web-ci.yml` for pull requests and pushes to `main`
that touch `web/**` or the workflow itself. Run on a clean Linux runner with
read-only repository contents, no persisted checkout credentials, no secrets
and no privileged pull request context. Read the Web tool versions from D3,
install with the frozen lockfile, run the checks in table order excluding
interactive commands, and provision the matching Chromium browser and system
dependencies before the browser test. No backend, Go setup or assessment
process belongs in this job. Preserve the exit status of every stage.

Keep the existing Go workflow, which also runs on Web PRs. In particular,
`internal/architecture` walks the repository for Go sources, including
untracked dependency trees. During implementation verify Go compatibility
both before and after the Web install and build. If a dependency introduces
Go sources that break discovery, investigate the dependency or installation
layout first. Coordinate any necessary Go changes with Phase 2 separately.
Do not weaken the existing tests.

## Risks and trade-offs

- A passing component test can hide a broken asset path. The browser check
  exercises the actual production build.
- Path-filtered CI can skip unrelated changes. Include the workflow itself
  in its trigger and revisit paths when W03 adds `api/`.
- Fresh installs may need registry and browser downloads. Once provisioned,
  the entry page and tests use local resources. Disconnected installation
  from an empty cache is outside this change.
- A single Chromium run verifies startup only. Cross-browser product flows,
  accessibility of interactive controls and real assessments need later tests.

## Delivery and rollback

After the planning PR is approved and merged, deliver W01 in a separate
implementation PR. Verify the [acceptance scenarios](specs/web-frontend/spec.md)
and [tasks](tasks.md). There is no data migration or server rollout. Before
dependent work begins, reverting the implementation removes the standalone
package and workflow without affecting Go consumers.
