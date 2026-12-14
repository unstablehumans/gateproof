# Tasks

## 1. Generate and check facts

- [x] 1.1 Write failing tests for list and detail parsing, locale mismatches, ordering, unsafe markup, incomplete data and drift.
- [x] 1.2 Implement and document local regeneration and read-only comparison using fixed CLI calls. Add offline verification to the static suite.
- [x] 1.3 Test Docs CI trigger coverage for every fingerprint input on pull requests and pushes to `main`. Extend the shared workflow filters accordingly.
- [x] 1.4 Generate the current catalog, compare both locales to the CLI, verify repeatability and exercise the failure paths.

## 2. Guide the reader

- [x] 2.1 Test finding an ID, following links, retaining the ID on language change and reading entries on mobile screens.
- [x] 2.2 Connect both articles to navigation, the task index, selection and gates. Explain the fields, CLI and Web paths, prerequisites and remediation.
- [x] 2.3 Verify worked examples for a positive match, insufficient evidence and an unmet dependency on synthetic inputs.

## 3. Verification

- [x] 3.1 Check the documented paths and recovery against the current feature with synthetic data. Record evidence and any limits.
- [x] 3.2 Run the Docs suite, inspect both languages and themes at 320 and 1280 CSS pixels and include representative evidence in the PR.
- [x] 3.3 Obtain independent reader and engineering reviews. Correct findings and rerun affected checks.
