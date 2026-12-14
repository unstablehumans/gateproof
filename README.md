# GateProof

GateProof injects known defects into disposable copies of a Go project
and checks which of your quality gates detect or block them. It keeps
the original project unchanged.

**Run only reviewed projects on a trusted host without sensitive access.**
Commands execute natively with your account's permissions. Internal Go
operations can fetch dependencies and toolchains. Use Linux or macOS with
Go 1.26 and the tools named by your gates installed.

## Build and inspect

```sh
go build -o /tmp/gateproof ./cmd/gateproof
/tmp/gateproof version
/tmp/gateproof scenarios list
/tmp/gateproof scenarios show LEAK-002 --locale ru
/tmp/gateproof init
```

`init` prints a YAML template with no commands. Set up a gate in
`.gateproof.yaml` in the project root. For example, for a single Go module
you can run `go vet` with this configuration.

```yaml
version: 1
gates:
  - name: vet
    executable: go
    args: [vet, ./...]
    adapter: text
    findings: stderr
    timeout: 2m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
```

## Run from the project root

```sh
/tmp/gateproof validate
/tmp/gateproof scan --profile custom --include-id QLT-001
/tmp/gateproof scan --format json > ../gateproof-report.json
/tmp/gateproof report ../gateproof-report.json --locale ru
```

`validate` checks configuration without running tools. `scan` defaults
to the current directory and starts with an unmodified baseline. Use
`--config FILE` to supply a separate configuration or `--target ID`
to select a module. Any profile or filter flag replaces the YAML selection.
The default profile is `standard`. Add `--min-prevention-rate 80` in CI to
require at least 80% prevention and complete results.

For a **trusted** public Git repository, substitute a reviewed HTTPS URL
and ref in this example. The report records the resolved commit.

```sh
/tmp/gateproof scan https://code.example/project.git --ref main --trust-remote
```

On an interactive terminal, `scan` shows live activity and the number of
finished scenarios. Both `scan` and `report` put the outcome and key rates
first and color the verdicts. Use `--plain` for static output. A nonempty
`NO_COLOR` or `CI`, a missing or dumb terminal type, or redirected stdout
also disables styling and animation. Redirecting stderr alone keeps the
progress log plain while the report can still use color.

Keep saved reports outside the assessed tree. Progress and the native
warning go to stderr. JSON uses schema 2 with a 64 MiB limit. The viewer
also reads schema 1. See [developer notes](docs/developer/architecture.md#scan-command)
for selection rules, exit codes and report compatibility.
