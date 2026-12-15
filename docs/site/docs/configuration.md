---
id: configuration
slug: /configuration
title: Configuration reference
description: Create a GateProof v1 YAML file, bind checks to a Go module and verify the effective settings in the CLI or Web.
---

import TaskTabs from '@site/src/components/TaskTabs'

In the [quick start project](./quick-start.md#project), save this file as
`.gateproof.yaml` next to `go.mod`. It runs `go vet ./...` on the root
module and selects one scenario, `QLT-001` (unreachable code).

```yaml example=config-module
version: 1
targets:
  - id: hello
    language: go
    path: .
    gates:
      - name: vet
        executable: go
        args: [vet, ./...]
        adapter: text
        findings: stderr
        timeout: 2m
        success: {exit_codes: [0]}
        blocking: {exit_codes: [1]}
selection:
  profile: custom
  include:
    ids: [QLT-001]
```

Use one YAML document of at most 1 MiB. The only required root field is
`version`, the integer `1`. Unknown or duplicate keys, aliases and merges
are rejected. `gateproof init` prints a template with no active checks.

> Gates run natively. Review the project and every command before launching
> on a trusted host where gates cannot access credentials or production.

## Targets and working directories {#targets}

Omit `targets` or leave it empty to choose from all detected modules.
To restrict the list, supply these three fields for each target.

- `id` — Unique name. Use `--target hello` to select the example in the CLI.
- `language` — Currently `go`.
- `path` — Module directory relative to the repository root. Use `.` for
  the root or a path such as `services/api`. Each language and path pair
  must be unique and match a detected module.

GateProof runs the root `gates` first, then the selected target's `gates`.
Both lists default to empty. An assessment needs at least one gate across
the two lists. Gate names must be unique in the combined list.

## Gate fields {#gates}

Each gate needs the following fields. See [gate recipes](./gates.md) for
complete examples by tool.

- `name` identifies the check in the report.
- `executable` names the installed program. Optional `args` is a list of
  literal strings, empty by default. There is no implicit shell.
- `timeout` is a positive duration for one invocation, such as `30s` or `2m`.
  Web rejects gate timeouts above `9007199254740991ns`.
- `adapter` selects the output parser. Choose `text`, `go-test`,
  `golangci-lint`, `gitleaks`, `pattern` or `sarif`.
- `findings` selects `stdout`, `stderr`, `both` or a mapping such as
  `{file: findings.sarif}`. The tool must create a fresh regular file
  relative to its working directory. Select one source for SARIF.
- `success.exit_codes` and `blocking.exit_codes` are separate nonempty
  lists of integers in the range 0–255. All gates must succeed on the
  baseline. A blocking code counts as `BLOCKED` only with evidence
  matching the injected defect.

Optional `scope` sets the working directory. It defaults to `.` relative
to the repository for a root gate or the module for a target gate. Use
forward slashes for paths. Avoid absolute paths, links and `..`.

For `adapter: pattern` only, provide `pattern`, a Go regular expression
with named groups `file` and `message`. Optional groups are `rule` and
numeric `line`. A missing expression can pass validation but fails when
the adapter parses output.

## Scenario selection {#selection}

- `selection.profile` defaults to `standard` (core scenarios).
  `extended` includes optional scenarios. `custom` requires an inclusion
  from the full catalog.
- `selection.include` and `selection.exclude` each accept lists named
  `categories` and `ids`. All lists default to empty. Inclusions keep any
  matching category or ID within the profile. Exclusions apply last.
  At least one scenario must remain.

<TaskTabs section="selection">
<div data-interface="web">

Check the IDs in the [catalog](./catalog.md). Choosing a profile in Web replaces the file’s scenario selection.

</div>
<div data-interface="cli">

Check names with `gateproof scenarios list`. The CLI's `--profile` or
any scenario filter replaces the entire selection. Filters alone start
from `standard`.

</div>
</TaskTabs>

Both the original and the replacement must be valid.

## Limits and reporting {#limits}

- `limits.timeout` sets a positive duration for the whole assessment,
  including source acquisition. The default is `15m`.
- `limits.output_bytes` is a positive integer, default `1048576`.
  Each gate run shares this budget across both streams and any findings file.
- `locale` selects `en` (default) or `ru`.
- `report.format` accepts `terminal` (default) or `json`.

<TaskTabs section="limits">
<div data-interface="web">

Web caps both limits at their defaults, even for uploaded YAML. [Download reports](./reports.md#saved) separately.

</div>
<div data-interface="cli">

The options `--locale` and `--format` take priority. Use `--format html` for standalone HTML.

The CLI caps both limits at their defaults for the repository file unless `--timeout` changes the time ceiling. An explicit CLI file can request higher limits. When a time ceiling applies, the shorter duration wins.

</div>
</TaskTabs>

## Validate and correct errors {#validate}

<TaskTabs section="validate">
<div data-interface="web">

After inspecting the project, keep **Repository file** or choose
**Use my YAML**. Paste the document, choose **Load file** (UTF-8) or edit
the empty gate list from **Load template**. Validation sends the entire
replacement to the server. Leave out secrets.

For the example above, choose **Validate configuration** without a target
to discover the configured ID. Select `hello`, validate again and check
**Effective settings** for `vet` and `QLT-001`.

</div>
<div data-interface="cli">

Run `gateproof validate` in the project root. In the quick start
shell, substitute `"$lab/gateproof"` for `gateproof`. To replace the whole
repository document with a local file, add `--config FILE` to both
`validate` and `scan`. After a scan, check the target, gates and scenarios
in the report.

</div>
</TaskTabs>

- **Invalid configuration.** Follow the field path and position when
  available. For example, change `report.format` from `html` to `terminal`.
  For an unknown scenario, correct the ID even if it appears in an exclusion.
- **Target mismatch.** Check the path against `go.mod`. In Web choose
  **Clear target**, validate again and select an eligible target.
- **Server policy refusal.** The executable and exact arguments need
  approval. Use an approved command or consult the operator.

Validate again after editing. Validation runs no gates. Only a trusted
[assessment](./assessment.md) can confirm tool availability, a passing
baseline and matching evidence.

[Back to assessments and reports](./index.md)
