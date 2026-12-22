# Design

## Context

`make cli` builds `./cmd/gateproof`. The current version command reads
engine and catalog constants also used in reports. Go CI runs independently
of Web and Docs. Distribution introduces a trust boundary between the
reviewed commit, GitHub Releases and a user's executable search path.

## Goals / Non-Goals

Provide a repeatable, testable preview release with a shell installer
and a manual update command.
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

### Manual release selection

Only an explicit `gateproof update` invocation may contact GitHub for
updates. Keep the command in the CLI with localized output. Register no
startup hooks, timers or notification state. Use the embedded distribution
tag independently of the engine and catalog versions. Refuse untagged
source builds with guidance to rebuild or install the preview separately.

1. Read published releases from the fixed unstablehumans/gateproof GitHub
   Releases API over HTTPS. Follow pagination within this repository.
   The latest endpoint alone misses previews. Use bounded requests with
   cancellation, no host credentials and no fallback on partial results.
2. Ignore drafts, invalid tags and releases whose GitHub prerelease flag
   conflicts with the tag. Require a leading v and a complete SemVer 2.0.0
   version. Compare numeric components and prerelease identifiers by SemVer
   precedence, ignoring build metadata. Publication dates cannot determine
   upgrade order. If top candidates tie above the current version, require
   an exact tag to avoid an arbitrary choice.
3. For a stable build, admit only stable candidates unless `--prerelease`
   is set. For a preview build admit both by default. Choose the highest
   strictly newer candidate across eligible channels. With none, report
   no update and exit successfully. Channel choice follows the installed
   tag on the next invocation.
4. `--version <tag>` requests an exact published tag, including an older
   release or preview regardless of channel. Validate the tag before use.
   Reject unavailable tags. The identical tag is a successful no-op.
   `--check` reports the installed tag and selection without fetching assets
   or writing files, including when paired with an explicit target.

### Replacing the running installation

Keep first installation in the shell script. For updates, use Go file and
HTTP operations without executing a remote installer or searching PATH.
Require an unprivileged user, the running release at the installer path
and a writable, user-owned regular file and parent directory. Reject links,
other installation paths and unsafe ownership or permissions. Verify file
identity against the running executable before staging and recheck before
commit. Serialize competing replacements in the destination directory.

Fetch only the selected tag's `SHA256SUMS` and matching OS/architecture
asset over HTTPS. Use the installer's exact digest rules. Stream to a
private file on the same filesystem, verify, set executable permissions
and close successfully before one atomic rename. Never delete the old
file first or run the replacement. On failure return a diagnostic, clean
up temporary files and leave the installed executable intact. On success
report the old and new tags. The next invocation runs the new version.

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
