# Tasks

Start implementation in a separate PR after approval and merge of this plan.
For each behavior, observe the failing check first, implement the smallest
change that satisfies it and rerun the check. Use disposable copies for
negative checks. Never commit intentional breakage.

## 1. Independent package and toolchain

- [ ] 1.1 Establish the Go-only baseline before Web setup. Run `go build ./cmd/gateproof` and `go test -race -count=1 ./...` with the existing Go prerequisites and no Web install. Record the results for comparison in 4.1.
- [ ] 1.2 Create the private package under `web/`, pin Node.js and pnpm, review dependencies and required install scripts, and commit the lockfile. Verify a fresh `pnpm install --frozen-lockfile` succeeds without changing tracked files.
- [ ] 1.3 In a disposable copy, change a direct dependency declaration without updating the lockfile. Verify frozen installation fails and leaves the lockfile intact. Document the pinned toolchain and clean installation in `web/README.md`.
- [ ] 1.4 Configure Biome and strict TypeScript for source, tests and tooling. In a disposable copy, verify `pnpm check` and `pnpm typecheck` reject sample files with formatting, lint and type violations, then pass on the corrected samples.

## 2. Entry page and static delivery

- [ ] 2.1 Write a failing Vitest component test using React Testing Library for the visible GateProof heading within the main landmark. Add the minimal React component and confirm `pnpm test` runs once and passes.
- [ ] 2.2 Mount the component and set the document title. Configure Vite and document development and build commands. With no backend or Go tools in the Web environment, verify `pnpm dev` serves the entry page on loopback and `pnpm build` produces `dist/index.html` with local assets.
- [ ] 2.3 Add Web-local ignore rules for installations, local environment files, output and test artifacts. Use `git check-ignore` and `git status` to verify these remain untracked while the package, tests and lockfile are tracked.

## 3. Browser and CI verification

- [ ] 3.1 Write a Playwright smoke test for title, main heading, reload, asset failures, uncaught errors and unexpected requests. Demonstrate failure with a missing bundle in a disposable build and with a blocked synthetic external request.
- [ ] 3.2 Configure loopback preview of a fresh production build with no server reuse. Document Chromium provisioning, preview and test commands. Run `pnpm test:e2e` against the intact build and verify success, server shutdown and failure on an occupied test port.
- [ ] 3.3 Add the separate read-only Web workflow with the triggers and checks in design D5. Verify the implementation PR runs both workflows, the Web job uses the recorded versions and passes all stages without Go setup, credentials or a backend, and the Go workflow diff is empty. Document the local equivalents of CI commands.

## 4. Cross-track acceptance

- [ ] 4.1 Repeat the Go build and race tests after installation and production build in the same checkout. Confirm the architecture tests pass, compare with 1.1 and verify no changes to Go code, module files, Core specs or existing CI.
- [ ] 4.2 Follow the Web README from a clean checkout using only the documented Web prerequisites. Verify frozen install, formatting, lint, type checking, component tests, production build and Chromium smoke test. Check the resulting worktree for unexpected files.
- [ ] 4.3 Run `git diff --check`, the repository-pinned Gitleaks and `openspec validate --all --strict`. Review the implementation diff against every scenario in `specs/web-frontend/spec.md` and record results and any deviations in the implementation PR.
