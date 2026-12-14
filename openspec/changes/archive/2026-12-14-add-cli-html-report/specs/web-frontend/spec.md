## MODIFIED Requirements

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
