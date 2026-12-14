# web-frontend Specification

## Purpose

Allow contributors to build, run and verify the GateProof browser application independently of the assessment backend and CLI.

## Requirements

### Requirement: Independent Web development

The documented Web development, build and test commands SHALL work from a clean checkout with the declared Web prerequisites alone. The entry page SHALL identify GateProof in the browser title and a visible top-level heading inside the main landmark.

#### Scenario: Local development without the Go stack
- **WHEN** a contributor installs the declared Web dependencies and starts the development server without Go, a backend or assessment tools
- **THEN** the local root page displays the GateProof heading and title
- **AND** the contributor can run the Web checks and produce the static build

### Requirement: Reproducible dependency installation

The Web package SHALL record toolchain versions and a dependency lockfile. The installation used for verification SHALL reject dependency declarations that disagree with the lockfile without silently updating it.

#### Scenario: Clean installation
- **WHEN** a contributor installs dependencies using the documented verification command on a clean checkout
- **THEN** installation succeeds and leaves tracked dependency files unchanged

#### Scenario: Stale dependency lock
- **WHEN** the declared version of a direct dependency disagrees with the committed lockfile
- **THEN** the verification install exits unsuccessfully and leaves the lockfile unchanged

### Requirement: Self-contained static entry page

The production build SHALL provide an entry document and all runtime assets needed to render it from a single static origin. Loading the initial application shell SHALL require no assessment service, external resources, credentials or telemetry.

#### Scenario: Static host with no backend
- **WHEN** only the output directory is served at the origin root and a fresh browser opens and reloads the page
- **THEN** the application renders its heading each time with no missing assets or uncaught errors
- **AND** the browser requests only files from that static origin

### Requirement: Independent Web verification

Changes to the Web package or its CI workflow SHALL trigger a distinct Web check. It SHALL verify dependency consistency, formatting, lint, type safety, component behavior, production build and browser startup. Failure of any stage SHALL fail the check.

#### Scenario: Web change passes
- **WHEN** a pull request changes the Web package and all Web verification stages pass
- **THEN** the Web check reports success independently of the Go check

#### Scenario: Verification rejects a regression
- **WHEN** a Web change introduces a type error or the built page fails to mount
- **THEN** the affected verification stage fails and the Web check cannot report success

### Requirement: CLI independence

The Go build and tests SHALL work from a clean checkout without a Web
toolchain, installed Web dependencies, SPA build output or local asset
generation. The CLI MAY include a versioned standalone report viewer
from the same Web presentation sources. Web verification SHALL detect
a stale viewer. Local installation and build of the Web package SHALL
preserve the Go checks.

#### Scenario: Go-only checkout
- **WHEN** a contributor builds and tests the Go project with its existing prerequisites and no Web setup
- **THEN** the Go commands succeed without installing frontend dependencies or generating Web assets
- **AND** the resulting CLI supports HTML scan output without companion files

#### Scenario: Both tracks in one checkout
- **WHEN** a contributor repeats the Go checks after installing Web dependencies and building the SPA
- **THEN** the same Go checks pass without changes to the Go module files or test exclusions

#### Scenario: Viewer drift
- **WHEN** a change to the shared report changes the offline build without refreshing the packaged viewer or the packaged copy alone is edited
- **THEN** Web verification fails until the packaged viewer matches the reproducible build from the reviewed sources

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

### Requirement: Trusted production shell

The trusted Go service SHALL optionally serve the built SPA and versioned
API on a single loopback origin. It SHALL preserve independent CLI and
Web builds, restrict asset access and exclude mocks.

#### Scenario: Production startup
- **WHEN** an operator supplies the built SPA and the user opens Home or reloads a hash route
- **THEN** the browser loads local assets and can call the same-origin API without a separate frontend service

#### Scenario: Boundary violations
- **WHEN** assets are unsafe or missing, a host is untrusted or a request attempts to read unrelated files
- **THEN** the service fails startup or refuses the request without exposing files or substituting HTML for API errors
- **AND** omitting the assets option preserves API-only operation
