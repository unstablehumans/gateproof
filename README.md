# GateProof

GateProof injects known defects into disposable copies of a Go project
and checks which of your quality gates detect or block them. It keeps
the original project unchanged.

**Run only reviewed projects on a trusted host without sensitive access.**
Commands execute natively with your account's permissions. Internal Go
operations can fetch dependencies and toolchains. Use Linux or macOS with
Go 1.26 and the tools named by your gates installed.

Gates run offline against the caller's Go module and build caches, so
the first assessment of a project needs network access for dependency
resolution. A gate that downloads tools during its own run, such as
`go run pkg@version`, is unsupported; use natively installed tools.
Gates run with Go workspace mode disabled, so a repository that relies
on a `go.work` file for its gates (for example a root `go test ./...`
in a workspace without a root `go.mod`) is not supported yet.

## Build and inspect

```sh
go build -o /tmp/gateproof ./cmd/gateproof
/tmp/gateproof version
/tmp/gateproof scenarios list
/tmp/gateproof scenarios show LEAK-002 --locale en
/tmp/gateproof init
```

For Russian output, replace `--locale en` with `--locale ru` in the
`scenarios show` and `report` examples.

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

For SARIF input, use `adapter: sarif` and select one report via
`findings: stdout`, `findings: stderr` or `findings: {file: findings.sarif}`.
For example, the pinned golangci-lint can write a fresh file with
`run --no-config --output.sarif.path findings.sarif --show-stats=false --output.text.path none`.
The adapter reads SARIF 2.1.0 runs with a named driver and explicit
results arrays. Each active failure needs a rule ID, message text and
one physical location with a direct local URI and positive start line.
Relative paths start at the gate working directory. Suppressed,
ambiguous, externally referenced or failed runs raise adapter errors.
GateProof never fetches referenced files or exports SARIF.

Keep the temporary directory and writable Go caches outside the project.
The CLI checks their resolved paths before use, including symlinks.

## Run from the project root

```sh
/tmp/gateproof validate
/tmp/gateproof scan --profile custom --include-id QLT-001
/tmp/gateproof scan --format json > ../gateproof-report.json
/tmp/gateproof scan --format html > ../gateproof-report.html
/tmp/gateproof report ../gateproof-report.json --locale en
```

`validate` checks configuration without running tools. `scan` defaults
to the current directory and starts with an unmodified baseline. Use
`--config FILE` to supply a separate configuration or `--target ID`
to select a module. Any profile or filter flag replaces the YAML selection.
The default profile is `standard`. Add `--min-prevention-rate 80` in CI to
require at least 80% prevention and complete results. `--parallel N`
bounds how many scenarios execute at once: an integer from 1 through 32,
defaulting to sequential execution.

For a **trusted** public Git repository, substitute a reviewed HTTPS URL
and ref in this example. The report records the resolved commit.

```sh
/tmp/gateproof scan https://code.example/project.git --ref main --trust-remote
```

Keep saved reports outside the assessed tree. Progress and the native
warning go to stderr. JSON uses schema 2 with a 64 MiB limit. The viewer
also reads schema 1. See [developer notes](docs/developer/architecture.md#scan-command)
for selection rules, exit codes and report compatibility.

### Offline HTML report

Choose one format per scan. Use `--format html` to save the
[interactive report](web/docs/cli-report.png) as a single file. Open it
in a modern browser with JavaScript enabled. No network connection or
server is required.

Switch between English and Russian, choose a light or dark theme, and
filter scenarios. Open the scenario details to review the
[evidence](web/docs/cli-report-mobile.png) for each gate.

**Download JSON** saves the full report even with filters applied.
Use `gateproof report` on that JSON. Older readers may reject the
recorded `html` format. YAML v1 still accepts only `terminal` and `json`.

Open only trusted HTML files. Both formats retain project and finding
details without expiry. Keep them private. A failed write can leave a
truncated file. Check the exit code and stderr before sharing it.

### Open a saved JSON report in Web

On Home, choose **Open JSON report** and select or drop one GateProof
JSON file from the CLI or Web. If you have a standalone HTML report,
open it and choose **Download JSON** first. You can filter results
and inspect evidence even after online access expires.

The browser reads the file locally without uploading it or running
another assessment. Close the report, leave the page or refresh to
clear the view. See the [file limits and walkthrough](web/README.md#open-a-saved-json-report).

## Trusted Web assessment

Use a dedicated macOS or Linux host without sensitive access. Review every
allowed source, tool and argument. Gates run with the host account's
permissions. The loopback service trusts the local audience.

```sh
make web-build
go build -o ./gpweb ./cmd/gpweb
./gpweb < /path/to/private-policy.json
```

Follow [Web setup](web/README.md#setup) for the pinned Node and pnpm
versions. Replace the example URL and tool paths with approved values.
Set `assets` to the absolute path of this checkout's freshly built
`web/dist`. Keep that directory under trusted control. Omit the field
and skip `make web-build` for API-only use.

Choose **Help** in the header to open the local English or Russian guides
at `/docs/` or `/docs/ru/`. Links beside a task open that section in a
new tab so the current draft stays open. Start with the [browser
walkthrough](docs/site/docs/web-start.md) to explore the demo before
running a trusted project.

`make web-build` packages the application and guides together. Running
`pnpm build` inside `web/` alone replaces that directory with just the SPA.
If help is missing, rebuild the combined package and restart `gpweb`.
The [standalone documentation build](docs/site/README.md) still serves
from the origin root. CLI builds require only Go.

```json
{
  "address": "127.0.0.1:8800",
  "assets": "/absolute/path/to/gateproof/web/dist",
  "go": "/usr/local/go/bin/go",
  "repositories": [{"url": "https://git.example.test/team/sample.git"}],
  "commands": [{"program":"go","path":"/usr/local/go/bin/go","arguments":["vet","./..."]}],
  "workers": 1,
  "pending": 2,
  "session_seconds": 1800,
  "report_retention_seconds": 86400
}
```

Open <http://127.0.0.1:8800/> in a dedicated browser profile. Cookies on
127.0.0.1 span ports. Choose **Set up an assessment** and paste an approved
HTTPS repository URL. If the policy lists `https://github.com/owner/repo.git`,
you can also paste `https://github.com/owner/repo` with or without a final
slash. Both public and private repositories require approval. Leave the ref
empty to inspect the default branch or supply a branch, tag or commit.

Review the resolved commit, select a Go target and validate the configuration.
If the server denies the repository configuration for a root Go module,
keep the default scenario selection and choose **Load go vet example**.
This loads [an editable example](web/live/vet.yaml) for QLT-001 and QLT-002
for this run only. If the repository has no configuration, load the same
file in **Use my YAML**. Validate again and review the commands, selection
and native execution warning before launching. Reloading the execution URL
resumes the same job while its browser session is valid.

Rebuild the SPA and server together. Each project inspection renews the
setup window (`session_seconds`, 30 minutes by default). A launch under
review, queued or running has its own execution time limit.

The server keeps each result in memory for 24 hours by default
(`report_retention_seconds`), starting when the assessment ends. Viewing
the report or starting another assessment does not extend that period.
Both settings accept 1–86400 seconds. With `make web`, use `SESSION_SECONDS`
and `REPORT_RETENTION_SECONDS`. At capacity, wait for cleanup or reduce
retention for future runs.

A server restart, access revocation or loss of the browser cookie can end
access early. Save the report as JSON or offline HTML before the time
shown under **Available until**. Keep downloaded files private. They
contain sensitive project details and never expire.

For a pre-approved private repository supply `user` and `password` in
its entry using a repository-scoped read-only service credential. Keep
the policy outside the repository and inaccessible to assessed code.
Prefer piping it from a separate trusted account. Never put credentials
in a URL, shell argument or project configuration. See the [API](api/README.md)
and [process boundaries](docs/developer/architecture.md#web-service).
