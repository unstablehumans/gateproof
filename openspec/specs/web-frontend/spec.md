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

The existing Go build and tests SHALL continue to work without a Web toolchain, installed Web dependencies or generated assets. Local installation and build of the Web package SHALL preserve the Go checks.

#### Scenario: Go-only checkout
- **WHEN** a contributor builds and tests the Go project with its existing prerequisites and no Web setup
- **THEN** the Go commands succeed without installing frontend dependencies or generating Web assets

#### Scenario: Both tracks in one checkout
- **WHEN** a contributor repeats the Go checks after installing Web dependencies and building the SPA
- **THEN** the same Go checks pass without changes to the Go module files or test exclusions
