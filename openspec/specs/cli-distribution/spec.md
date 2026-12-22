# cli-distribution Specification

## Purpose

Let users install and update a GateProof CLI build from GitHub and check its
identity without building GateProof or running an assessment.

## Requirements

### Requirement: Complete CLI prerelease

A GitHub CLI preview SHALL identify its source tag, include one standalone
executable for each Linux and macOS pairing with amd64 and arm64, a POSIX
shell installer and SHA-256 digests for every executable. Release notes
SHALL warn that gates run natively and require trusted projects and tools.

#### Scenario: Release identity

- **WHEN** a user runs `gateproof version` on any distributed build
- **THEN** it prints the exact release tag and the engine and catalog versions without requiring Go, Web assets or network access

#### Scenario: Incomplete release

- **WHEN** a target fails to build or a required asset fails verification
- **THEN** publication fails and no partial preview becomes public

### Requirement: Single-command installation

The documented shell command SHALL install the pinned preview as
`$HOME/.local/bin/gateproof` without privileges, profile changes or
execution of downloaded binaries. It SHALL verify the selected binary
against exactly one valid SHA-256 entry for that filename before replacement.

#### Scenario: Supported host

- **WHEN** a user follows the README on Linux or macOS with x86_64, amd64, aarch64 or arm64 and the required utilities
- **THEN** the matching verified executable is installed and the user sees its path, any necessary PATH adjustment and a version check command

#### Scenario: Unsupported or unprepared host

- **WHEN** the OS or CPU is unsupported or a required utility is unavailable
- **THEN** installation exits nonzero with actionable diagnostics and leaves any installed CLI intact

#### Scenario: Failed shell installation

- **WHEN** a download fails, a checksum is missing, duplicated, malformed or mismatched, or the destination cannot be written
- **THEN** installation exits nonzero, explains the failure, cleans up staged files and preserves the previous executable

### Requirement: Explicit release selection

Only an explicit `gateproof update` SHALL check GitHub Releases for CLI
updates. GateProof SHALL perform no background checks or unsolicited
notifications. Default selection SHALL choose the highest strictly newer
eligible v-prefixed SemVer 2.0.0 tag across all published pages. Drafts,
invalid tags and inconsistent prerelease flags SHALL be excluded.

#### Scenario: Preview progression

- **WHEN** a preview.2 build sees preview.10 and preview.3 of the same version
- **THEN** preview.10 wins regardless of publication order
- **AND** a stable release of that same version outranks both previews

#### Scenario: Stable channel and opt-in

- **WHEN** v0.1.1 is installed and the only newer candidate is v0.1.2-preview.1
- **THEN** the default command succeeds without changing the installation
- **AND** `gateproof update --prerelease` selects that preview

#### Scenario: Check without installation

- **WHEN** a release build runs `gateproof update --check` with any valid selection options
- **THEN** it reports the current and selected tags or that no update is available, exits successfully and neither downloads assets nor writes files

#### Scenario: Explicit rollback

- **WHEN** a stable user requests a published older preview with `gateproof update --version <tag>`
- **THEN** the exact tag is selected without requiring `--prerelease`
- **AND** requesting the already installed tag succeeds without replacement

#### Scenario: No implicit downgrade

- **WHEN** every eligible version has equal or lower precedence, including differences only in build metadata
- **THEN** an unpinned update succeeds without downloading assets or replacing files

#### Scenario: Selection failure

- **WHEN** the requested tag is invalid or unavailable, newer highest tags tie in precedence or a required release page fails
- **THEN** the command exits nonzero with actionable diagnostics and leaves the installation unchanged

#### Scenario: Ordinary CLI use

- **WHEN** users run version, help, scan or any command other than update
- **THEN** no update lookup or notification occurs

### Requirement: Verified self-update

An applying update SHALL replace only the running user's own installed
release at `$HOME/.local/bin/gateproof`, without sudo. It SHALL preserve
the previous executable on failure and SHALL never execute the download.

#### Scenario: Successful replacement

- **WHEN** the selected platform binary matches the sole valid SHA-256 entry for its filename in the same tag's SHA256SUMS
- **THEN** the CLI atomically replaces its installed executable, reports both tags and the next version invocation shows the selected tag

#### Scenario: Protected installation

- **WHEN** a local development build, elevated process, foreign path, linked file, unsafe directory or changed target would be updated
- **THEN** the command refuses replacement even for an explicit tag and explains how to recover

#### Scenario: Failed replacement

- **WHEN** an asset is missing, a download fails, a digest is missing, malformed, duplicated or mismatched, or staging or rename fails
- **THEN** the command exits nonzero, explains the failure, removes staged files and leaves the previous executable usable
