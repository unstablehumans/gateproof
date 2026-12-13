# Tasks

For each behavior below, start with a failing test, implement the smallest
change that passes it and rerun the affected package tests. No real
credentials: synthetic secret-shaped strings only.

## 1. Capture without content analysis

- [ ] 1.1 Remove the suspected-secret content check from local and Git capture: a selected file with secret-shaped contents (an `apiKey = "sk-..."` constant) is captured like any other file, with no error and no partial-snapshot semantics. Regression-test the scenario from the spec delta (`internal/source`), covering a local tree and a Git source.
- [ ] 1.2 Delete the detector: the `sensitiveData` patterns, the `ErrSensitiveContent` error and its `failure` classification path. Remove the content-check cases from `local_test`, `policy_test`, `git_test` and the integration fixtures; every remaining capture test stays green.
- [ ] 1.3 Verify the recognized name-based exclusions still work unchanged: `.env` variants, private key files and credential files stay out of the snapshot while same-shaped source names (`internal/env/env.go`, `credentials.go`) remain eligible. Existing exclusion tests must pass untouched.

## 2. Documentation

- [ ] 2.1 Update the documented selection rules: the architecture notes lose the capture-abort paragraph and state instead that committed content is project material — configured secret-scanning gates (gitleaks, gosec) report secrets, and GateProof must not fail on them. Check the documented example against the shipped tests.
- [ ] 2.2 Note the behavior change in the scan usage documentation: a repository containing committed secrets is assessed as committed, and a configured secret-scanning gate is the recommended mechanism to surface them.

## 3. Cross-package verification

- [ ] 3.1 Run `go test -race ./...` and the integration-tagged suites; run `go tool golangci-lint run`, the pinned `gitleaks detect`, `git diff --check` and `openspec validate --all --strict`. Review the diff against the `project-sources` delta and report any deviation.
- [ ] 3.2 End-to-end proof: `gateproof scan` completes against a repository containing secret-shaped fixture content (previously `ErrSensitiveContent`), with the file present in the assessed workspace.
