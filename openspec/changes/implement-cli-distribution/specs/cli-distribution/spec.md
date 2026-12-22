# CLI distribution

## Purpose

Let users install a specific GateProof CLI build from GitHub and check its
identity without building GateProof or running an assessment.

## ADDED Requirements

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

#### Scenario: Failed update

- **WHEN** a download fails, a checksum is missing, duplicated, malformed or mismatched, or the destination cannot be written
- **THEN** installation exits nonzero, explains the failure, cleans up staged files and preserves the previous executable
