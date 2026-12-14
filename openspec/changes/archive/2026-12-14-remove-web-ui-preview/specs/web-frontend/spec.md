## ADDED Requirements

### Requirement: Local review of the product application

The primary documented manual review workflow SHALL use `pnpm dev:mock`
from the Web package with synthetic inputs on loopback. Contributors
SHALL be able to exercise the implemented screens through the application
and its existing mock API without a public site. The application SHALL
have no separate review UI, sample selector or alternate synthetic transport.

#### Scenario: Exercise assessment setup locally
- **WHEN** a contributor follows the English or Russian instructions from a clean Web install
- **THEN** they can open Home, enter Online Assessment, inspect a synthetic source, select a target and validate repository or explicit configuration
- **AND** they can exercise file input, editing, a template and safe diagnostics without contacting a repository or running project commands

#### Scenario: Explore both kinds of report
- **WHEN** a contributor follows the local walkthrough
- **THEN** the clearly labeled Demo Report works independently of any session, with filters and evidence but no access deadline or JSON action
- **AND** the existing mock API walkthrough provides a session-bound report with authorized JSON download

#### Scenario: Ordinary application has no synthetic bypass
- **WHEN** someone opens an old case link, sets browser flags or uses a known sample ID in ordinary development or the production build
- **THEN** only normal application routing and access rules apply
- **AND** no review controls, prefilled synthetic input, fake API responses or fallback to demo data appear

### Requirement: Product verification without publication

Web verification SHALL exercise the product directly and preserve
automated coverage of its supported behavior, failure cases and access
boundaries. Web UI changes SHALL include Playwright checks, visual
inspection of actual screenshots and independent review by someone who
did not implement the change. These checks SHALL require no public URL
or deployment credentials.

#### Scenario: Review a screen change
- **WHEN** a contributor changes a screen or its visible states
- **THEN** product tests cover those states, including failure and recovery, with isolated synthetic inputs where needed
- **AND** reviewers receive results for keyboard use, EN/RU, both themes, layouts from 320 CSS pixels and inspected screenshots
- **AND** review findings are corrected and rechecked before completion

#### Scenario: A product regression fails verification
- **WHEN** a Web PR breaks a protected read, editor interaction or report filter covered by a browser test
- **THEN** the independent Web check fails without publishing assets or requiring a deployed environment

### Requirement: No hosted review deployment

The Web package SHALL produce a single product application. The repository
SHALL have GitHub Pages disabled. Its automation SHALL NOT build, upload,
publish or probe a separate review site or request deployment privileges
for one.

#### Scenario: Merge with the review site retired
- **WHEN** a Web or documentation change reaches main after retirement
- **THEN** no review site is produced or deployed and no public smoke test runs
- **AND** the repository has no configured Pages site

#### Scenario: Retirement is incomplete
- **WHEN** a publication path remains, the repository still reports an enabled site or its setting cannot be verified
- **THEN** retirement cannot be recorded as complete
- **AND** a local build or an unreachable URL alone is insufficient evidence of shutdown
