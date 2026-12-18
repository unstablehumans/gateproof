---
id: gates
slug: /gates
title: Connect a quality gate
description: Copy a complete GateProof configuration for go vet, go test, golangci-lint, Gitleaks, SARIF or a custom text format. Verify what the tool actually caught.
---

Choose a recipe for your tool. Each runs **one gate on one scenario**.
Start with [go vet](#vet) to see a defect caught, then try
[go test](#test) to see why passing tests can miss the same defect.

> **Commands run natively** with your account's permissions. Review them
> first. Use a trusted host without credentials or access to sensitive
> systems. In Web the server must allow the project and command.

## Try a recipe {#try}

1. Use the disposable `hello` module from the [quick start](./quick-start.md).
   Keep the original `hello.go` and `go.mod`. You need Go 1.26 and the
   selected tool on `PATH`. We used golangci-lint 2.16.0 and Gitleaks 8.30.1.
2. In that directory replace `.gateproof.yaml` with **one** complete
   example. Save any edits elsewhere first. For Web, follow the
   [configuration steps](./configuration.md) on an approved repository.
3. Run `gateproof validate`, then `gateproof scan`. In the quick start
   shell use `"$lab/gateproof"` in place of `gateproof`. Leave out profile
   and filter options to keep the selection in the file.
4. Check **Baseline** for exit `0` and zero findings. Then find the
   scenario row. Each command runs from the project root, with five
   minutes per invocation. Exit `1` is configured to block. Check **Evidence**
   for a match before crediting the gate.

To reuse vet for different services, follow the [common gate example](./configuration.md#common).
A `scope` of `cmd` under `target_gates` runs in `service1/cmd` for `service1`.
The same scope under root `gates` runs in `cmd`. Arguments stay unchanged.

## go vet {#vet}

Use `text` for diagnostics like `file:line:column: message` on standard
error. The recursive path covers the package that GateProof adds.

```yaml example=gate-vet
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: vet
    executable: go
    args: [vet, ./...]
    adapter: text
    findings: stderr
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Expect `QLT-001 BLOCKED`. Look for `unreachable.go:9` and
`unreachable code`. If you see `MISSED`, check the package path and
confirm that `findings` points to the stream with diagnostics.

## go test {#test}

Use `go-test` for the stream of JSON events from `go test -json`.
A failing test can supply a test name and a source location.

```yaml example=gate-test
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: test
    executable: go
    args: [test, -json, ./...]
    adapter: go-test
    findings: stdout
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

On this tiny module expect `QLT-001 MISSED`. The command exits `0`
even with the unreachable statement. No test exercises the added code.
Keep the [vet check](#vet) for this defect. Removing `-json` causes a
parse error even when the file passes validation.

## golangci-lint {#lint}

Use the v2 JSON output on standard output. The example ignores project
lint settings so you can reproduce the default checks.

```yaml example=gate-lint
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: lint
    executable: golangci-lint
    args: [run, --no-config, --output.json.path, stdout,
           --output.text.path, none]
    adapter: golangci-lint
    findings: stdout
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Expect `QLT-001 BLOCKED` with `unreachable code` on line 9. For a project
that uses `gosec`, review and enable that linter in the project's
golangci-lint configuration and remove `--no-config`. Keep the same
adapter and JSON output.

## Gitleaks {#leaks}

Scan files in the working copy without Git history. This example
selects a synthetic token. Never add a real credential to test a rule.

```yaml example=gate-leaks
version: 1
selection:
  profile: custom
  include: {ids: [SECRET-001]}
gates:
  - name: leaks
    executable: gitleaks
    args: [detect, --no-git, --source, ., --redact,
           --report-format, json,
           --report-path, leaks.json]
    adapter: gitleaks
    findings: {file: leaks.json}
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Expect `SECRET-001 BLOCKED` with rule `github-pat` at `defect.go:4`.
The adapter reads the JSON report and omits the matched secret from
findings. Keep raw tool output private.

## SARIF {#sarif}

Use `sarif` with a tool that produces SARIF 2.1.0. This recipe switches
golangci-lint to file output. The tool must create a fresh, regular file
at the declared path in the gate's working directory.

```yaml example=gate-sarif
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: sarif
    executable: golangci-lint
    args: [run, --no-config, --output.sarif.path,
           findings.sarif, --show-stats=false,
           --output.text.path, none]
    adapter: sarif
    findings: {file: findings.sarif}
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Expect `QLT-001 BLOCKED` at `unreachable.go:9`. If the adapter cannot
read findings, compare both file names. For a parse error, check the
SARIF version, driver name, results array and each active result's rule,
message and single local location with a positive line number.
GateProof does not fetch external references.

## Custom text output {#pattern}

Use `pattern` when your command emits one diagnostic per line. Try it
on the familiar `go vet` output before substituting a reviewed command.
Pass each argument separately. GateProof does not insert a shell.

```yaml example=gate-pattern
version: 1
selection:
  profile: custom
  include: {ids: [QLT-001]}
gates:
  - name: pattern
    executable: go
    args: [vet, ./...]
    adapter: pattern
    pattern: '^(?P<file>.+):(?P<line>[0-9]+):[0-9]+: (?P<message>.+)$'
    findings: stderr
    timeout: 5m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

Expect `QLT-001 BLOCKED` at `unreachable.go:9`. Match the Go regular
expression to your output. Keep named groups `file` and `message`.
You can also capture `line` as digits and `rule` as text. Unmatched lines
are ignored. Omitting the expression can pass `validate` and then fail
during the baseline with `cannot parse gate output`.

## If the result differs {#retry}

If the baseline fails, run the reviewed command on a **separate
disposable copy** of the module. Check its version, working directory and
output. Before retrying, make sure the gate's working directory contains
no previous `leaks.json` or `findings.sarif`. Save any existing report
outside the project or choose a new name in both the command arguments
and `findings`. GateProof accepts only a fresh report.

A crash, an unrelated finding or a missing report cannot establish
that the tool caught the defect.

[Check configuration fields](./configuration.md) · [Assessments and reports](./index.md)
