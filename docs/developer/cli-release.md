# Release the GateProof CLI

Use this checklist after the implementation PR merges. The packaging
command neither creates tags nor publishes files. For a rehearsal use
local directories and stop before creating the tag.

## Build and check

Use a clean checkout of the reviewed commit, the repository Go toolchain,
a POSIX shell, grep, sed, cmp and sha256sum or shasum. Keep publishing
credentials out of the build and smoke-test environments. Confirm the
commit passed Go CI. Run from the repository root with a fresh output path.

```sh
git rev-parse HEAD
git status --short
tag=v0.1.1-preview.1
out=$(mktemp -d)
sh scripts/distribution/install_test.sh
sh scripts/distribution/package_test.sh
sh scripts/distribution/package.sh build "$tag" "$out/assets"
sh scripts/distribution/package.sh verify "$tag" "$out/assets"
```

Check the four executables with `file` and `go version -m`. On Linux and
macOS run the matching executable with `version` and `scenarios list`.
Expect the exact CLI tag plus independent engine and catalog versions.
Never upload a failed or partial build. Start over in a fresh directory.

## Stage and publish

1. In a separate publishing session confirm the tag is unused. Tag the
   tested commit and create a draft GitHub prerelease for that tag in
   `unstablehumans/gateproof`. Use the notes below. Keep it off Latest.
2. Upload only `install.sh`, `SHA256SUMS` and the four executables.
   Download all six draft assets into a fresh directory. Compare every
   file byte for byte with the original build using `cmp`. Run the verify
   command above against the download directory. Do not execute anything
   with the publishing credentials present.
3. If any check fails, leave the draft unpublished. Investigate, fix the
   cause and repeat verification. Publish only a complete verified set.
4. In a clean, unprivileged user account on Linux and macOS, follow the
   README install command. Check `gateproof version`, `gateproof scenarios list`
   and `gateproof update --check`. Record the URL, source SHA, asset hashes,
   platforms and observed tags. Update pending availability text in README
   and both guides after publication.
5. For a broken release withdraw it, retain the tag history and issue a
   corrected release with a new tag. If an earlier working release exists,
   use `gateproof update --version TAG` to return to it. Otherwise remove
   the installed file and follow the source build instructions.

## Preview notes for GitHub

GateProof CLI v0.1.1-preview.1 is a developer preview for trusted projects
on Linux and macOS, for amd64 and arm64. **Gates run directly on your host
with your permissions.** Review the project and its commands and keep
credentials and sensitive systems out of reach. Supply your own gate tools.

### Install on Linux or macOS

```sh
curl -qfsSL --proto '=https' https://github.com/unstablehumans/gateproof/releases/download/v0.1.1-preview.1/install.sh | sh
```

The installer automatically selects the matching binary, checks its SHA-256
and installs it at `~/.local/bin/gateproof` without sudo. If your shell
cannot find `gateproof`, run `export PATH="$HOME/.local/bin:$PATH"`.
Checksums rely on trust in this release account.
The macOS binaries have no Developer ID signature or notarization. Follow
your organization's policies and keep platform protections enabled.

Use `gateproof update --check` to check manually. Previews consider both
preview and stable releases. Run `gateproof update` to apply the selected
upgrade. There are no background checks.
