# Spec Delta

## REMOVED Requirements

### Requirement: File selection and containment

**Reason**: The suspected-secret content check is withdrawn by maintainer
decision (December 2026): committed content is project material, and a
heuristic tripwire must not abort assessments. The requirement's remaining
boundaries are re-added unchanged under a reshaped requirement; only the
capture-abort scenario is gone.

**Migration**: No migration for callers — capture keeps its documented
name-based exclusions and budgets. Repositories containing committed
secrets are now assessed as committed; a configured secret-scanning gate
(gitleaks, gosec rulesets) is the recommended mechanism to surface them.
The selection rules stay documented in the architecture notes.

## ADDED Requirements

### Requirement: Documented selection boundaries

The system SHALL document its selection rules, exclude repository
administration data and recognized secret and credential files, and prevent
links, special files, traversal or conflicting paths from introducing
unintended content. Project input SHALL NOT override these boundaries. File
contents SHALL NOT be analyzed for secret-like patterns: committed content
is project material and never aborts capture.

#### Scenario: Sensitive inputs excluded

- **WHEN** a local tree includes source files, Git metadata, environment files, private keys and host credential stores
- **THEN** only permitted files enter the snapshot and excluded contents do not appear in diagnostics

#### Scenario: Source names resemble credential files

- **WHEN** selected local or Git sources include `internal/env/env.go`, `credentials.go` and `secrets.go` alongside `.env.local` and `credentials.json`
- **THEN** the source files remain eligible and the two sensitive files are excluded

#### Scenario: Secret-shaped content is captured as project material

- **WHEN** a selected file's contents contain strings that resemble API keys, passwords or private key material
- **THEN** the file is captured like any other selected file and no capture error names its contents

#### Scenario: Unsafe entries

- **WHEN** a local link points outside the source or a Git tree contains an escaping path
- **THEN** no outside content is read or written and no unsafe entry is made available
