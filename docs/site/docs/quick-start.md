---
id: quick-start
slug: /quick-start
title: Quick start
description: Build GateProof from source and see why go vet misses unreachable code in a small Go project. Change one argument and compare the results.
---

GateProof adds a known defect to a copy of your project to see whether
your checks catch it. Assess a small Go project twice. Change only which
packages `go vet` checks and see the result go from `MISSED` to `BLOCKED`.

## Before you start {#before}

- Use macOS or Linux with Go 1.26 and `go vet`. Go needs network access
  to download any build dependencies missing from its cache.
- Get and review the [GateProof source on `main`](https://github.com/unstablehumans/gateproof/tree/main).
  Open a terminal in the repository root. Keep the same shell session
  throughout so `$lab` stays set.
- Use a temporary directory outside the checkout. Run the assessment only
  on the new project you create below.

> **Gate commands run natively** with your account's permissions. Use a
> trusted host without credentials or access to sensitive systems. Review
> the commands before running them.

## Install a prebuilt CLI {#install}

Once the [preview](https://github.com/unstablehumans/gateproof/releases)
is published, use a POSIX shell, curl and `sha256sum` or `shasum` on
Linux or macOS (amd64 or arm64). Until then, build from source below.
The installer replaces `~/.local/bin/gateproof` without sudo. Move any
local build there aside first. Only proceed if you trust the publisher.
You can download and inspect `install.sh` before running `sh install.sh`.
The checksum comes from the same release.

```sh example=distribution
(f=$(mktemp) && trap 'rm -f "$f"' EXIT && curl -q -fsSL --proto '=https' --proto-redir '=https' -o "$f" https://github.com/unstablehumans/gateproof/releases/download/v0.1.1-preview.1/install.sh && sh "$f")
export PATH="$HOME/.local/bin:$PATH"
gateproof version
```

Check for `v0.1.1-preview.1`. Save the export line in your shell profile.
Remove the installed file with `rm "$HOME/.local/bin/gateproof"`.
Use `gateproof update --check` to see the selection and `gateproof update`
to install it. Previews see both channels. Stable builds include previews
with `--prerelease`. For rollback, pin a tag with the
[version option](./cli.md#update). If verification fails, check connectivity
and release assets. The exercise below uses a separate build from source.

## 1. Build the CLI {#build}

Create a private temporary directory and build GateProof there.

```sh example=quick-build
lab=$(mktemp -d) || exit 1
go build -o "$lab/gateproof" ./cmd/gateproof
"$lab/gateproof" version
```

Check that `version` prints the engine and catalog versions.

## 2. Create the project {#project}

Make a Go module with a single file and no dependencies.

```sh example=quick-project
mkdir "$lab/hello" && cd "$lab/hello" || exit 1
go mod init example.com/hello
printf 'package hello\n' > hello.go
```

In `$lab/hello`, save the following as `.gateproof.yaml`. This defines one
quality gate, `go vet .`, which checks only the root package.

```yaml example=quick-vet
version: 1
gates:
  - name: vet
    executable: go
    args: [vet, .]
    adapter: text
    findings: stderr
    timeout: 2m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Check the configuration from the same directory.

```sh example=quick-validate
"$lab/gateproof" validate
```

Look for `Configuration is valid.` If validation fails, check the filename
and YAML indentation, then retry.

## 3. Run one scenario {#run}

Select `QLT-001` (unreachable code). The command requests an English report
so you can compare it with the excerpts below.

```sh example=quick-scan
"$lab/gateproof" scan --profile custom --include-id QLT-001 --locale en
```

Under **Baseline**, look for `exit 0` and `success yes`. The gate passed
on an unchanged copy of the project. If it failed,
[check the baseline](#recovery) before continuing.

GateProof then adds a new package with a statement after `return` in a
temporary copy. Your `hello.go` stays untouched. In **Scenario × Gate**,
look for this line.

```text example=quick-miss
QLT-001  MISSED
```

The new package is outside the scope of `go vet .`.

## 4. Include subpackages and compare {#compare}

In `.gateproof.yaml`, change only `args: [vet, .]` to `args: [vet, ./...]`.
Save the file and repeat the same command.

```sh example=quick-scan
"$lab/gateproof" scan --profile custom --include-id QLT-001 --locale en
```

The baseline passes again. This time `go vet ./...` checks the new package
too, and the result changes.

```text example=quick-block
QLT-001  BLOCKED
```

Under **Evidence**, find `unreachable.go:9` and `unreachable code`. The
diagnostic matches the injected defect. The gate also returned exit code
`1`, which the configuration marks as blocking. An exit code alone cannot
identify the defect.

This result applies only to this gate and scenario. It cannot tell you
whether your repository would prevent a merge.

## If the baseline fails {#recovery}

`BASELINE_FAILED` means the gate failed before GateProof added a defect.
The scenario has no verdict. In `$lab/hello`, run the configured command
directly (`go vet .` or `go vet ./...`). Fix the reported error, check that
the command succeeds, then repeat `scan`.

---

**Clean up.** Leave the project directory. You can delete the temporary
directory named by `$lab` after checking its path and contents.

[Choose a project and scenarios for your next assessment](./assessment.md)

[Back to assessments and reports](./index.md)
