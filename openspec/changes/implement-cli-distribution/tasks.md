# Tasks

## 1. Build the release assets

- [ ] 1.1 Coordinate CLI and guide edits with their owners. Add failing tests for tagged EN/RU version output and unchanged source output.
- [ ] 1.2 Inject and display the CLI tag while preserving component versions. Run CLI and report tests.
- [ ] 1.3 Add failing packaging tests for the four targets, embedded tag, asset names, digests and refusal to publish incomplete sets.
- [ ] 1.4 Implement the local build and verification command. Check binary formats and Go build metadata for all targets.

## 2. Install and verify

- [ ] 2.1 Write failing shell integration tests with isolated HOME and simulated downloads for every platform alias, both checksum tools, paths with spaces, missing PATH entry and reinstall.
- [ ] 2.2 Cover unsupported hosts, missing tools, unsafe paths, HTTP failures, truncated downloads, invalid and duplicate checksums, interruptions and write failures. Assert cleanup and preservation of the old executable.
- [ ] 2.3 Implement and package the pinned installer. Run the tests on Linux and macOS and smoke-test native builds with version and scenarios list.
- [ ] 2.4 Run Go CI checks and distribution tests without Web or Docs dependencies. Confirm no release credentials reach builds or test processes.

## 3. Document and prepare publication

- [ ] 3.1 Add the one-command install, PATH help, verification, removal, source fallback and native execution warning to README.md. Update quick-start and CLI guides in English and Russian.
- [ ] 3.2 Exercise both languages against staged assets, inspect any screenshots and run Docs checks including pnpm examples from docs/site. Attach evidence to the implementation PR.
- [ ] 3.3 Prepare preview notes and rehearse the release checklist with fixtures. Include draft verification, failure recovery and public installation checks.
- [ ] 3.4 After acceptance, sync specs, archive the change, update the post-MVP roadmap, validate specs and check moved links in the implementation PR.

## Post-merge release checklist

After the implementation merges, build and verify the merged commit, tag
`v0.1.1-preview.1`, upload and recheck all six assets in a GitHub draft,
publish the prerelease and run the README command with a fresh HOME on
Linux and macOS. Record the release URL and observed versions.
