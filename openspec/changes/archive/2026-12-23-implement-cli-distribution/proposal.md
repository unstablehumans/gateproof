# Proposal

## Why

Trying GateProof currently requires a source checkout and a Go build.
A GitHub Developer Preview lets users install a standalone CLI in one
command, verify its identity and update it on demand.

## What Changes

- Publish `v0.1.1-preview.1` as a GitHub prerelease for trusted projects.
  Provide Linux and macOS binaries for amd64 and arm64, SHA-256 checksums,
  a shell installer and release notes.
- Install into a user-owned directory without sudo. Show the release tag
  alongside the existing engine and catalog versions in release builds.
- Ship manual updates in the first preview. `gateproof update` installs a
  newer eligible GitHub release. `--check` only checks, `--version <tag>`
  selects an exact release including rollback, and `--prerelease` lets stable
  users opt into previews. Preview builds already consider both channels.
- Keep checks explicit. No background polling or update notifications.
- Document installation, updates, rollback and recovery in README.md and the
  English and Russian quick-start and CLI guides. Keep the source path.

## Capabilities

### New Capabilities

- `cli-distribution` — release identity, GitHub assets, installation and manual updates.

### Modified Capabilities

None. The existing CLI contract still requires both component versions.

## Impact

This is post-MVP release track P2 change 17 under requirements §§14, 18,
20–23. Changes 07 and 12 are archived. This proposal schedules CLI
distribution ahead of pending isolation (15) and TUI (16). Neither is
required to package the current CLI. Approval covers this ordering and
using checksums and release notes for GitHub now. Change 18 can reuse them
for website downloads. Native gates remain limited to trusted environments.

The release track owns packaging, publication, installation and updates.
Coordinate the update command and version output with CLI owners and
shared guides with Track D. No changes to assessment behavior, report schemas, Web, package managers, Windows,
code signing or notarization are included.
