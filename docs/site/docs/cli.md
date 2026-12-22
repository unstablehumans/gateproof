---
id: cli
slug: /cli
title: CLI reference
description: Look up GateProof commands, arguments, options and defaults for running an assessment or reading a saved report.
---

Choose a command in the outline or jump to [scan](#scan). For help
choosing what to run, follow the [assessment guide](./assessment.md).

## Shared options {#global}

`gateproof [command]`

With no command, GateProof shows help. Square brackets mark optional
arguments. Replace placeholders such as `FILE` with your own values.
Every command and subcommand accepts these options.

- `-h` or `--help` displays help for the current command.
- `--locale en` or `--locale ru` sets the message language. This overrides
  the configuration language or the language in a saved report.
  The fallback is English. Command names, IDs and statuses stay the same.

## help {#help}

`gateproof help [command]`

Omit `[command]` for general help. Use `scan` to check the
[parallelism limit](#execution) and its default. You can also specify
a nested command such as `scenarios show`.

## init {#init}

`gateproof init`

Print a YAML template to standard output. Save it as `.gateproof.yaml`
in the project root and add a gate. The template contains no commands.
See the [quick start](./quick-start.md#project) for a working example.

## validate {#validate}

`gateproof validate`

Check the YAML and its references without running any gates. A valid
file can still refer to tools missing on the host.

- `--config FILE` selects a local file. The default is `.gateproof.yaml`
  in the current directory.

`validate` checks [source path syntax and conflicts](./configuration.md#source)
in the chosen document. Run `scan` to check whether the selected files,
declared targets and gate working directories are present.

## scenarios {#scenarios}

`gateproof scenarios [command]`

Browse the built-in catalog. Omit the command to see the available
subcommands.

## scenarios list {#scenarios-list}

`gateproof scenarios list`

List all scenarios with their IDs, versions, categories, severity,
optional status and descriptions. Use the exact IDs and categories
when filtering a scan.

## scenarios show {#scenarios-show}

`gateproof scenarios show ID`

Supply one scenario ID such as `QLT-001`. Review its applicability
requirements, expected evidence and recommendations before you run it.

## scan {#scan}

`gateproof scan [source]`

> Gates run natively with your permissions. Review the project and commands
> first. Use a trusted host without credentials or access to sensitive systems.

Omit `source` to assess the current directory. Otherwise supply one local
directory or the HTTPS URL of a public Git repository.

### Project and target {#project}

- `--trust-remote` confirms that you reviewed the remote workload.
  Required for Git URLs and invalid for local directories. Use HTTPS
  on port 443 without credentials, query parameters or a fragment.
- `--ref REF` selects a branch, tag or full commit SHA for Git only.
  The default is `HEAD`. If a branch and tag share a name, use
  `refs/heads/NAME` or `refs/tags/NAME`.
- `--config FILE` uses one local file instead of `.gateproof.yaml` from
  the root of the captured project. Relative paths start in your
  current directory.
- `--target-path PATH` chooses a directory relative to the captured root.
  Use `.` for the root or a path such as `service1/cmd` without a leading
  `./`. Use only one selector. Before execution, check the target, owner,
  manifest and gate directories on stderr. JSON stays on stdout.
- `--target ID` selects one eligible target. A single candidate is
  automatic. If there are several, retry with one of the IDs shown.

Use `source` in the [chosen YAML](./configuration.md#source) to limit the
files captured from the project. Choosing a target or scenario changes
what is assessed. The captured files still come from `source`. When a
required input is missing, `scan` exits with code `2` before commands run.
[Check the selection and retry](./troubleshooting.md#setup).

### Scenario selection {#selection}

Any profile or filter option replaces the entire YAML selection.
The YAML must still be valid. Filters alone start from `standard`.

- `--profile PROFILE` chooses `standard` (default, excludes optional
  scenarios), `extended` (all) or `custom` (requires at least one
  included ID or category and can select optional scenarios).
- `--include-id ID` and `--include-category CATEGORY` keep scenarios
  within the profile that match any included ID or category.
- `--exclude-id ID` and `--exclude-category CATEGORY` remove matches
  last. At least one scenario must remain.

Repeat a filter with one value each time. Categories are `CRYPTO`,
`TLS`, `SECRET`, `LEAK`, `INJ`, `REL`, `CONC` and `QLT`.

### Execution and output {#execution}

- `--parallel N` limits concurrent scenarios after the baseline to an
  integer from 1 to 32.
  The default is 1. Available [temporary storage](./safety.md#storage)
  can reduce effective concurrency. Start low if the host has limited
  resources.
- `--timeout DURATION` caps assessment time. Use a positive duration
  such as `10m`. A shorter YAML timeout still applies. The YAML default
  is `15m`. Without this flag, the CLI also caps repository-provided
  settings at `15m`.
- `--format FORMAT` overrides the configured report format. Choose
  `terminal` (default), `json` or `html`. Redirect standard output to
  save a report outside the project. Progress goes to standard error.
- `--min-prevention-rate PERCENT` sets a threshold from 0 to 100,
  for example `82.5` without a percent sign. A complete assessment with
  evaluated scenarios must reach that percentage of blocked scenarios
  to confirm the threshold. By default, misses alone do not fail the scan.

If temporary storage cannot be safely used or the scan exhausts its
storage budget, the CLI exits with code 4. Read the diagnostic on
`stderr`. An available report can describe completed work only.

[Look up scan exit codes](./ci.md#exit-codes) or
[recover from storage errors](./troubleshooting.md#storage).

## report {#report}

`gateproof report FILE`

Read one saved JSON report without running an assessment. Use a regular
local file of up to 64 MiB, schema 1 or 2. Symbolic links are rejected.

- `--format FORMAT` selects `terminal` (default) or `json`. For HTML,
  choose that format during [scan](#execution).

[Open a saved report](./reports.md#saved)

## update {#update}

`gateproof update`

For an [installed release](./quick-start.md#install), install the highest
newer SemVer tag on GitHub Releases. Preview builds consider both channels.
Stable outranks a preview of the same version. No eligible upgrade is a
successful no-op. There are no background checks or notifications.

- `--check` shows current and selected tags without downloading assets
  or writing files. Combine it with either selection option.
- `--prerelease` lets stable builds include previews for this invocation.
- `--version TAG` selects an exact published tag such as `v0.1.1-preview.1`,
  including rollback or a move to a preview.

After SHA-256 verification, the command atomically replaces only your
own file at `~/.local/bin/gateproof`. Avoid sudo and links. On failure,
check connectivity, release assets and permissions. The old file stays
in place. Rebuild local builds from source.

## version {#version}

`gateproof version`

Print the engine and catalog versions and, for release builds, the CLI tag.

[Back to assessments and reports](./index.md)
