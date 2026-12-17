# GateProof — Agent Instructions

## Project Context

GateProof is a language-agnostic Quality Gate Assurance platform.

Before making changes, read:

- `docs/product/gateproof-mvp-requirements.md`
- `docs/product/implementation-roadmap.md`
- `openspec/config.yaml`

Before planning or implementing Track S (S01–S04), also read the
[source and workspace roadmap](docs/product/source-workspace-roadmap.md)
and [target architecture](docs/developer/source-workspace-architecture.md).
Check the current milestone against the code and archived specifications.
The interface sketches illustrate responsibilities and leave exact signatures
to each change's design.

Before planning or implementing Track T (T01–T02), read the
[target selection roadmap](docs/product/target-selection-roadmap.md)
and [target selection architecture](docs/developer/target-selection-architecture.md).
Check the current milestone against the code and archived specifications.

## Development Workflow

All product functionality must be implemented through OpenSpec changes.

- Follow the development tracks and dependencies in the implementation roadmap. Independent tracks may proceed in parallel, with one active change per track.
- Phase 4A subtracks A and B may run in parallel with one active change per subtrack from planning through archive. Use separate worktrees and branches from current `origin/main`. Agree on shared file ownership with the coordinator before editing.
- Start each change with its OpenSpec planning artifacts (proposal, design, spec deltas, tasks). Identify the track, prerequisites and owners of shared contracts.
- Open a pull request containing only the planning artifacts and send it for review. Do not write implementation code for that change while its planning PR is open.
- Implement only after the planning PR is approved and merged, as a separate pull request for the same change. Keep new planning decisions in the planning PR.
- Exception — design amendments discovered during implementation: `design.md` may be updated inside the implementation PR when the specification deltas stay unchanged and every amendment is explicitly listed in the pull request description for review. Changes to the proposal, spec deltas or task scope still require a planning PR. Record task completion in the implementation PR.
- Read the active change artifacts before implementation.
- Start a dependent change only after the implementation PRs that archive its prerequisites have merged. Keep post-MVP work out of MVP changes.
- Coordinate with the owning track before modifying its code, specifications or shared contracts.
- Do not expand the approved scope.
- Do not modify approved product requirements without explicit permission.
- Ask for clarification when requirements conflict.

## Documentation language

- Write READMEs and new technical documentation in English. Use English in examples and sample output where the tool supports it.
- Keep each document in one language. Preserve the language of existing localized documents and product requirements when editing them.
- Put each translation in a separate file and link to it from the original.

## Product guides

Follow [Track D](docs/product/post-mvp-roadmap.md#documentation-in-feature-prs).
Track D owns the site, navigation, editorial conventions and coverage of
existing features. Each feature owner maintains the instructions for
the behavior they change. Guide updates in feature PRs do not occupy the
Track D slot. Coordinate shared pages and screenshots before editing.

- Identify user-visible changes and the affected guides in the proposal.
  Include writing and verifying both languages in the implementation tasks.
  Internal changes with no reader impact need no guide.
- Update the English and Russian pages in the same implementation PR.
  If the chapter is pending, add a focused page in both languages using
  the [task template](docs/developer/product-page-template.md). Reuse
  that material when the chapter is written.
- Organize by task. Put supported CLI and Web paths together. Give
  prerequisites, steps, the expected result and recovery advice. Describe
  only behavior available in the checkout under review. Use
  synthetic data and reproducible examples. Add annotated screenshots,
  diagrams or terminal output when they clarify a decision.
- Exercise changed steps against the feature in a trusted environment.
  Inspect the actual screenshots and run the [Docs checks](docs/site/README.md#verify-a-change),
  including `pnpm examples` from `docs/site/`. Include results and
  representative evidence in the implementation PR.

## Architecture

- Keep the Core Engine language-agnostic.
- Implement language-specific behavior through language modules.
- Keep quality gate adapters independent of language modules.
- Share business logic across CLI, TUI and Web.
- Prefer simple, maintainable solutions.
- Avoid speculative abstractions and premature optimization.

## Security

- Treat repository code and dependencies as potentially untrusted.
- Never execute untrusted code outside the approved execution environment.
- Never expose host credentials to assessment processes.
- Never modify the original assessed project.
- Use synthetic secrets only.
- Never classify unrelated execution failures as successful defect detection.

## Tooling

golangci-lint is pinned in `go.mod` with a `tool` directive. gitleaks is pinned in `internal/bootstrap` and installed with its own module resolution to avoid dependency conflicts with golangci-lint. Install all pinned tools with:

    go install tool
    go generate ./internal/bootstrap

Run tools via `go tool <name>` (for example, `go tool golangci-lint run`) or directly from `$(go env GOPATH)/bin`. Do not install tools with ad-hoc `go install <pkg>@latest` — versions must match the pins.

## Quality

- Follow test-driven development: write a failing test first, then implement until it passes.
- Implement automated tests alongside functionality.
- Run relevant quality gates before completing tasks.
- Do not disable checks to make tests pass.
- Do not mark incomplete tasks as completed.
- Report unresolved issues and deviations from specifications.

### Web verification

- For manual review, run `pnpm dev:mock` from `web/` with synthetic inputs on loopback. Follow the [Web walkthrough](web/README.md#local-mock-api). Keep the mock out of production.
- Test new states and recovery paths in the product suites. Run the [Web CI checks](web/README.md#verification), including Playwright against the production build and the mock API.
- Verify EN/RU, both themes, layouts from 320 CSS pixels, keyboard focus, contrast and accessibility. Open the actual screenshots and include representative evidence in the implementation PR.
- Obtain independent review from an agent who did not implement the change. Fix findings and recheck them before completion. Web review requires no deployment.

## Completion

A change is complete only when:

- All approved requirements are implemented.
- Acceptance scenarios are verified.
- Relevant automated tests pass.
- Security requirements are satisfied.
- Documentation is updated.
- No out-of-scope functionality has been introduced.

Once these checks pass, sync the approved deltas into the main OpenSpec
specifications, archive the change and update the roadmap in the same
implementation PR. Validate the synced specifications and check links
after moving the artifacts. No separate archive approval or PR is required.
