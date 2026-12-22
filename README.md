# GateProof

Would your linter or tests catch a defect if someone introduced it today?
GateProof runs your checks on an unchanged copy of a Go project, then
injects one known defect at a time into fresh copies. The report shows
which checks caught each defect, which would block it and which missed it.
Your original files stay untouched.

[Install the CLI](#install-the-cli) · [Try the CLI](#try-the-cli) · [Explore the Web demo](#explore-the-web-demo) ·
[Assess a Git repository](#trusted-web-assessment) ·
[English guides](docs/site/docs/index.md) ·
[Русская документация](docs/site/i18n/ru/docusaurus-plugin-content-docs/current/index.md)

**Demo report.** The linter detected an ignored error while the tests timed
out. Both checks missed the unreachable code.

![Demo matrix comparing lint and test results for two injected defects](web/docs/readme-analysis.png)

> **Run only reviewed projects and commands on a trusted Linux or macOS host.**
> Gates run directly with your account's permissions, without container
> isolation. Keep credentials and production systems out of reach.
> [Review the execution model](docs/site/docs/safety.md) before scanning.

## Install the CLI

The **v0.1.1-preview.1** installer will be available when the
[GitHub prerelease](https://github.com/unstablehumans/gateproof/releases) is
published. Until then, [build from source](#try-the-cli).

On Linux or macOS (amd64 or arm64), use a POSIX shell, curl and
`sha256sum` or `shasum`. This runs code from the release account. To
review it first, download `install.sh` from the release and inspect it
before running `sh install.sh`. SHA-256 checks the binary against the
same release and cannot protect against a compromised publisher.

```sh
(f=$(mktemp) && trap 'rm -f "$f"' EXIT && curl -q -fsSL --proto '=https' --proto-redir '=https' -o "$f" https://github.com/unstablehumans/gateproof/releases/download/v0.1.1-preview.1/install.sh && sh "$f")
export PATH="$HOME/.local/bin:$PATH"
gateproof version
```

The first line installs or replaces `~/.local/bin/gateproof` without sudo.
Move any local build there aside first. Add the export to your shell
profile to keep the command on PATH. Verify that the CLI release is
`v0.1.1-preview.1`. Engine and catalog versions are separate. The examples
below use a checkout and its own binary. Gate tools still need to be
installed and run directly on the host. Use trusted projects only.

| Command | Result |
| --- | --- |
| `gateproof update --check` | Show the selection without downloading binaries or changing files. |
| `gateproof update` | Install the newest eligible version by SemVer. Preview builds consider stable and preview releases. |
| `gateproof update --prerelease` | Include previews from a stable installation for this invocation. |
| `gateproof update --version v0.1.1-preview.1` | Request this exact published tag, including rollback from a newer release. |

There are no background checks or notifications. Updates only replace
your own writable release at the installer path. Rebuild source builds
yourself. If verification fails, keep the old binary and check the release
assets and network before retrying. To uninstall, remove only the installed
file with `rm "$HOME/.local/bin/gateproof"`.

## Try the CLI

Run GateProof on its own Go code from the repository root. You need Make,
Go 1.26 or later and `golangci-lint` on your `PATH`. If the linter is
missing, run `go install tool` to install the version pinned in `go.mod`.

```sh
make cli
./bin/gateproof scan
```

GateProof reads [`.gateproof.yaml`](.gateproof.yaml) automatically. It
runs `golangci-lint run` and `go vet ./...` on an unchanged copy of the
Go code first (the **baseline**). If both pass, it repeats the checks for
each applicable scenario in the standard profile.

Compare the two columns in **Scenario × Gate**. In this run on GateProof,
both tools caught unreachable code (`QLT-001`), both missed an unused
parameter (`QLT-002`) and only the linter caught an empty error handler
(`QLT-003`).

```text
ID          golangci-lint  go vet
QLT-001     BLOCKED        BLOCKED
QLT-002     MISSED         MISSED
QLT-003     BLOCKED        MISSED
```

| Verdict | What happened |
| --- | --- |
| `BLOCKED` | The gate reported the injected defect and returned a blocking exit code. |
| `DETECTED` | The gate reported the defect without a confirmed blocking result. |
| `MISSED` | The gate completed without reporting the defect. |

Check **Evidence** for the diagnostic behind a verdict. A timeout or an
unrelated failure earns no credit. If the baseline fails, run the failing
command directly from the repository root and fix the error before retrying.

## Choose scenarios and gates

To check the configuration, browse the catalog or run only the
unreachable code scenario, use these commands.

```sh
./bin/gateproof validate
./bin/gateproof scenarios list
./bin/gateproof scenarios show QLT-001
./bin/gateproof scan --profile custom --include-id QLT-001
```

To assess a sibling project, review its `.gateproof.yaml` and run
`./bin/gateproof scan ../my-project`. If the project has no configuration,
`./bin/gateproof init` prints a template. See the [gate recipes](docs/site/docs/gates.md)
for complete examples.

Go preparation can fetch dependencies and toolchains. GateProof runs Go
gates with module downloads and `go.work` disabled. Keep writable Go caches
and temporary directories outside the project.

### Save and reopen a report

Choose JSON to reopen the report in GateProof or HTML for a standalone
browser view. Each `scan` starts a new assessment.
Keep reports private and outside the project.

```sh
./bin/gateproof scan --format json > ../gateproof-report.json
./bin/gateproof report ../gateproof-report.json
```

```sh
./bin/gateproof scan --format html > ../gateproof-report.html
```

Open the HTML file offline in a browser with JavaScript enabled. In Web,
choose **Open JSON report** on Home to inspect a saved JSON file locally
without uploading it. Use `--locale ru` for Russian CLI output.

In CI, `./bin/gateproof scan --min-prevention-rate 80` requires complete results and
at least 80% prevention. Without a threshold, misses alone do not fail
the command. See [CI exit codes and examples](docs/site/docs/ci.md).

## Explore the Web demo

Use the [pinned Node.js and pnpm versions](web/README.md#setup).
From the GateProof checkout, install the Web dependencies and start the
mock server. No Go project or Git credentials are needed.

```sh
(cd web && pnpm install --frozen-lockfile)
make web-mock
```

Open [the local demo](http://127.0.0.1:5173/#/assessment/demo). Under
**Scenario analysis**, open **Details** for `REL-001`. The linter flagged
`orders/store.go` at line 42 but exited successfully. That explains the
`DETECTED` verdict. The test timeout leaves coverage incomplete.

![Demo evidence showing the errcheck finding, lint exit code 0 and test timeout](web/docs/readme-evidence.png)

Use synthetic inputs only. Stop the mock server with Ctrl+C.

## Trusted Web assessment

Use a dedicated host and browser profile. Keep the service on loopback.
Cookies for `127.0.0.1` span ports. With the CLI and Web prerequisites
above, run these commands from the GateProof checkout. Replace the example
URL with a reviewed public Go repository.

```sh
go install tool
make web REPO=https://github.com/owner/repo.git
```

`make web` builds the CLI, Web app, bilingual help and server. It generates
`bin/web-policy.json` allowing the specified repository and two commands,
`go vet ./...` and `golangci-lint run`.

1. Open [GateProof](http://127.0.0.1:8800/) and choose **Set up an assessment**
   → **Set up project**. Enter the same URL and a reviewed Git ref.
2. Choose **Inspect project** and verify the commit. Review the repository
   YAML or load the [go vet example](web/live/vet.yaml) under **Use my YAML**
   for a root module.
3. Choose **Validate configuration**. Confirm the target, commands and
   scenarios before launching. Save JSON or HTML before **Available until**.
   Reports expire after 24 hours by default. A restart can end access earlier.

To build just the app and help under `web/dist`, run `make web-build`.
For a private repository, use the generated policy as a template outside
the checkout. Add `user` and `password` to the approved repository entry
and pass the policy to `bin/gpweb` on stdin. Use a repository-scoped,
read-only credential and keep it inaccessible to gates. Never put it in
`REPO`, the generated file or project YAML.
See [Web service boundaries](docs/developer/architecture.md#web-service)
and the [Web walkthrough](docs/site/docs/web-start.md).

## Further reading

- [CLI reference](docs/site/docs/cli.md) and [configuration reference](docs/site/docs/configuration.md)
- [Scenario catalog](docs/site/docs/catalog.md) and [report interpretation](docs/site/docs/reports.md)
- [Troubleshooting](docs/site/docs/troubleshooting.md)
- [Architecture](docs/developer/architecture.md) and [Web API](api/README.md)
