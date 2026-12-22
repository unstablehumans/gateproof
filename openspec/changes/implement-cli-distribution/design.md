# Design

## Context

`make cli` builds `./cmd/gateproof`. The current version command reads
engine and catalog constants also used in reports. Go CI runs independently
of Web and Docs. Distribution introduces a trust boundary between the
reviewed commit, GitHub Releases and a user's executable search path.

## Goals / Non-Goals

Provide a repeatable, testable preview release and a single install command.
Preserve local builds and existing report semantics. Leave automatic updates,
system-wide writes, gate tool provisioning and website delivery out of scope.

## Decisions

1. Build from a clean checkout of the reviewed, merged commit with the
   repository Go toolchain, CGO disabled and trimmed paths. Supply the tag
   via a linker string in the CLI only. Keep source output unchanged and
   localize the additional release label. Changing the engine constant would
   relabel reports and confuse independently versioned components.
2. Use a local packaging command with no publishing credentials. Emit raw
   files named `gateproof_<os>_<arch>` using Go names (darwin for macOS),
   `SHA256SUMS` and `install.sh`. Raw files avoid archive extraction.
   Test the release procedure using local fixtures before merge. After
   merge, tag the exact tested commit, stage all assets in a draft on
   unstablehumans/gateproof, download and verify them, then publish as
   a prerelease. Keep publication separate from PR builds. Never move a
   published tag or silently replace its assets.
3. Pin the installer URL and embedded asset base to the same explicit tag
   under GitHub Releases. A moving latest URL may skip previews. Use a
   single shell command that downloads the complete script successfully
   before invoking sh. Require HTTPS through redirects and fail on HTTP
   errors. Offer a download-and-inspect path. Use uname for detection,
   sha256sum or shasum -a 256 for verification and exact filename matching.
4. Require a nonempty absolute HOME. Stage in a private temporary directory
   inside the destination directory, trap cleanup on exit and interruption,
   reject directory and symlink targets, set executable permissions after
   verification and rename on the same filesystem. Never invoke sudo,
   change startup files or run a scan. Show how to verify by absolute path.

## Risks / Trade-offs

- A manifest from the same origin detects corruption but cannot authenticate
  a compromised publisher or installer. Document trust in GitHub and the
  release account. Do not advise disabling macOS protections.
- Gate commands retain host permissions. Keep the warning visible beside
  installation and explain which tools the sample assessment needs.
- Until publication, exercise the documented command against staged assets
  and label the pending release clearly. Verify public URLs after publication.
  For a broken preview, withdraw it and issue a new tag. Provide removal
  and prior-version installation instructions where applicable.
