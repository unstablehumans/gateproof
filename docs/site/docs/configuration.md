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

## Select files for a monorepo assessment {#source}

Save this example as `.gateproof.yaml` in the repository root. It assumes
`services/api` contains a Go module, `libs/common` contains a sibling module
used through a local `replace`, and `.golangci.yml` contains tool settings.
The example runs only `go vet`. The root settings file is retained for
other configured tools that need it.

```yaml example=config-scoped
version: 1
source:
  include: [services/api, libs/common, .golangci.yml]
  exclude: [services/api/testdata/large]
targets:
  - id: api
    language: go
    path: services/api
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

`source.include` takes the union of listed files and directories. Each
entry must contribute at least one permitted regular file, even if another
entry includes its parent. `source.exclude` then removes listed files and
whole directories. An exclusion may name an absent path or a descendant
of an include. An exclusion equal to an include or naming one of its
ancestors fails validation.

Use unique, case-sensitive paths relative to the repository root, with
forward slashes. Use literal names without `.`, `..`, empty components or
wildcard or bracket patterns. Omit `source.include` to start with all
eligible files. `source.include: []` is invalid. Omitted or empty
`source.exclude` removes nothing. An omitted `source` or `source: {}` keeps
the usual capture rules. Safety filters and acquisition limits still apply.

When the root `.gateproof.yaml` supplies the settings, GateProof also
captures that file and rejects any exclusion covering it. An explicit CLI
file or Web replacement supplies the entire configuration. The repository
file then follows ordinary selection rules. The explicit document becomes
part of the source tree only if its repository copy is selected as data.

Keep module manifests, sibling dependencies, tool settings and the
working directories of all effective gates in the selection. GateProof
checks every declared target and effective gate directory before running
commands. Check your [scan or Web review](#validate), and use the
[recovery steps for missing inputs](./troubleshooting.md#setup) if needed.

## Targets and working directories {#targets}

Omit `targets` or leave it empty to choose from all detected modules.
To restrict the list, supply these three fields for each target.

- `id` — Unique name. Use `--target hello` to select the example in the CLI.
- `language` — Currently `go`.
- `path` — Existing directory relative to the repository root (`.`).
  Each language and path pair must be unique. Check all declarations,
  including those you plan to skip. Avoid links, hidden directories and
  `vendor`.

For a service with code in `service1/cmd/main.go` and a root `go.mod`,
change `id: hello` to `id: api` and `path: .` to `path: service1` in the
first example. Keep the file at the repository root. Selecting `api` runs
`go vet ./...` from `service1`. The report shows `service1` and the
module declared in the root manifest.

If you filter the source, include `go.mod`, all of `service1` and its
dependencies. Keep every possible nearer manifest in scope, even when
absent. For example, including just `go.mod` and `services/api` could hide
`services/go.mod`. Include `services` instead and exclude unwanted siblings
individually. If `services/api` has its own manifest, coverage stops there.

### Reuse a check across directories {#common}

For two services under a shared root module, save this complete file at
the root. Each service needs a package under its directory.

```yaml example=config-common
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
allow_custom_targets: true
targets: [{id: api, language: go, path: service1}]
target_gates:
  - name: vet
    executable: go
    args: [vet, ./...]
    adapter: text
    findings: stderr
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Run `gateproof scan --target api` and `gateproof scan --target-path service2`
separately. Check that vet runs in `service1` and then in `service2`. Both
use the same root manifest. In Web, [validate before entering a path](./web-start.md#review).

The table shows when `allow_custom_targets` permits **additional paths**.

| Value | Empty list | With IDs |
| --- | --- | --- |
| Unset | Yes | No |
| `true` | Yes | Yes |
| `false` | No | No |

An exact listed path always keeps its ID and checks. A new path leaves
the list unchanged. Replacing YAML replaces the permission too.

For the baseline and each validated scenario, GateProof runs `gates` from
the repository, then `target_gates` from the selected directory, then
`targets[].gates` from that directory only for the matching declaration.
Each list defaults to empty and retains its order. Use unique names within
the combined set and include at least one check for the chosen directory.
A child directory gets no extra checks from a named parent.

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
to the repository for a root gate or the selected directory for a target gate. Use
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

For the quick start example, choose **Validate configuration** without a target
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
