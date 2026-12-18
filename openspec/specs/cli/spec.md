# cli Specification

## Purpose

The command-line surface: how the gateproof binary runs an assessment from a
terminal, how it separates progress from results, and how its exit status
reports the outcome.

## Requirements

### Requirement: scan invocation

`scan [source]` SHALL assess the current directory by default, a specified
directory or a permitted public HTTPS Git URL without prompts. Existing
source restrictions and single-target rules with either selector SHALL
apply. Scan SHALL use only the explicit `--config` file if given, otherwise
the captured root configuration. Explicit `--format terminal|json` SHALL
override the configured format. `--parallel N` SHALL set the maximum
number of concurrent scenarios, defaulting to 1.

#### Scenario: Default directory
- **WHEN** scan runs without a positional argument in a valid project
- **THEN** the assessment uses the current directory and its captured default configuration

#### Scenario: Specified directory
- **WHEN** scan names a local directory with uncommitted sources and a target ID
- **THEN** the assessment uses that target in the local snapshot and leaves the original unchanged

#### Scenario: Explicit configuration file
- **WHEN** a caller supplies a valid explicit file and requests JSON alongside a conflicting project configuration
- **THEN** only the explicit file and caller overrides determine the assessment and stdout contains one JSON report

#### Scenario: Missing project path
- **WHEN** a local path is missing or is not a directory
- **THEN** scan exits 2 before capture with an explicit diagnostic

#### Scenario: Parallel scan invocation
- **WHEN** scan runs with `--parallel 5` on a valid project with eight applicable scenarios
- **THEN** at most five scenarios execute at once and the exit code, report rows and verdicts match a sequential scan of the same selection

#### Scenario: Progress identifies concurrent scenarios
- **WHEN** progress events arrive while several scenarios run
- **THEN** every progress line identifies its scenario and lines appear in delivery order

#### Scenario: Invalid parallel value
- **WHEN** scan runs with `--parallel 0`, `--parallel 33` or a non-integer value
- **THEN** scan exits 2 before capture with an explicit diagnostic and no assessment starts

### Requirement: Host authorization of configured gates

After validation and target binding, scan SHALL authorize only repository
and selected target gates by exact program, host executable path and argument
vector, plus separately approved internal toolchain operations. Project data
SHALL NOT grant host trust. Scan SHALL deliver the localized native warning
once to stderr before the first command.

#### Scenario: Configured gates are authorized
- **WHEN** two effective gates resolve and an unselected target declares an unavailable tool
- **THEN** both effective gates can run and the unrelated tool is neither required nor approved

#### Scenario: Unresolvable gate executable
- **WHEN** an effective gate cannot be resolved on the host
- **THEN** scan exits 4 before the baseline with a safe diagnostic identifying the gate

#### Scenario: One warning per assessment
- **WHEN** a Russian configuration is captured remotely and a toolchain probe precedes the gates
- **THEN** one Russian warning appears before the probe and no duplicate warning follows

### Requirement: Output separation

Progress SHALL be written to standard error and the report to standard output.
JSON report output SHALL never be mixed with progress lines. Progress SHALL
cover state changes, scenario starts and completions and gate completions,
rendered in the active locale.

#### Scenario: JSON stays pure

- **WHEN** scan runs with the JSON report format
- **THEN** standard output contains only the JSON report and all progress appears on standard error

#### Scenario: Progress follows the assessment

- **WHEN** a scenario starts and later completes
- **THEN** progress lines for both events appear on standard error

### Requirement: HTML scan output

`scan [source] --format html` SHALL select a standalone HTML report
over any valid configured format. Scan SHALL support `terminal`, `json`
and `html` explicitly, preserving configured behavior and the terminal
default when omitted. HTML SHALL require explicit caller selection.
Localized help SHALL list the supported formats for each command.

#### Scenario: Explicit HTML wins

- **WHEN** a caller requests HTML for a local scan with JSON configured
- **THEN** stdout contains one UTF-8 HTML document for that scan and the recorded effective format is html
- **AND** native warnings, progress and diagnostics stay on stderr and the CLI opens no file destination or browser

#### Scenario: Existing formats

- **WHEN** the caller selects JSON for an authorized Git scan, inherits JSON from YAML or requests terminal output
- **THEN** each invocation retains its existing output, source checks and exit behavior

#### Scenario: Invalid selection

- **WHEN** a caller supplies an empty or unsupported format or a project sets YAML v1 report.format to html
- **THEN** scan exits 2 with a localized diagnostic, empty stdout and no native execution

#### Scenario: Command help

- **WHEN** a user reads scan and report help in English or Russian
- **THEN** scan offers terminal, json and html and report offers terminal and json

### Requirement: Report and exit behavior for HTML scans

HTML SHALL be available whenever the same scan would emit a JSON report,
including on nonzero assessment exits. Format choice SHALL leave threshold
evaluation, warning order, cleanup, cancellation and exit precedence intact.
Encoding and output failures SHALL follow the CLI output error contract.

#### Scenario: Threshold shortfall

- **WHEN** a completed HTML scan falls below the requested minimum
- **THEN** the report shows the minimum, decision and reason and scan exits 1

#### Scenario: Partial results

- **WHEN** an HTML scan retains a report on failed baseline, execution failure, timeout or cancellation
- **THEN** stdout carries that report and the exit code is respectively 3, 4, 4 or 130

#### Scenario: Early failure

- **WHEN** capture fails before configuration is resolved but the scan produces a partial report
- **THEN** the explicit HTML selection still applies and the report preserves the failure and unavailable facts

#### Scenario: Output failure

- **WHEN** encoding exceeds the report limit or the HTML writer fails or short-writes
- **THEN** scan exits 4 with a safe diagnostic on stderr and no fallback output
- **AND** failure before writing leaves stdout empty

### Requirement: Exit codes

Scan SHALL exit 2 for invalid usage or configuration, 130 for cancellation,
3 for failed baseline, and 4 for execution failure or assessment timeout.
For COMPLETED it SHALL exit 4 when no scenario was evaluated and at least
one was applicable or unresolved, then 1 for an unconfirmed requested
minimum, otherwise 0. Misses alone SHALL NOT fail a scan without a minimum.

#### Scenario: Completed assessment
- **WHEN** scan completes with missed scenarios and no minimum
- **THEN** the exit code is 0

#### Scenario: Invalid configuration
- **WHEN** configuration fails validation
- **THEN** the exit code is 2 and no native command runs

#### Scenario: Baseline failure
- **WHEN** the baseline fails even with a requested threshold
- **THEN** the exit code is 3

#### Scenario: Execution failure
- **WHEN** the assessment ends in an execution failure or timeout
- **THEN** the exit code is 4

#### Scenario: No credible results
- **WHEN** the assessment completes with applicable scenarios but none is evaluated
- **THEN** the exit code is 4 even with a requested threshold

#### Scenario: Unresolved applicability without results
- **WHEN** every applicability check failed and the completed run has no evaluated scenarios
- **THEN** scan exits 4 with or without a threshold

#### Scenario: Cancellation
- **WHEN** scan receives an interrupt during assessment
- **THEN** it cancels, attempts cleanup and exits 130

#### Scenario: Threshold not reached
- **WHEN** a complete assessment falls below the requested minimum
- **THEN** the exit code is 1

### Requirement: Threshold confirmation

`--min-prevention-rate` SHALL accept a finite percentage from 0 through
100 inclusive. Confirmation SHALL require COMPLETED, at least one evaluated
scenario, a complete report including gate coverage, and an unrounded
Prevention Rate at or above the minimum. The report SHALL state the requested
threshold, outcome and reason. Existing exit precedence SHALL apply.

#### Scenario: Incomplete assessment cannot confirm
- **WHEN** some scenarios were evaluated but others ended inconclusive, invalid, erroneous or timed out
- **THEN** even a matching minimum remains unconfirmed and a completed scan exits 1

#### Scenario: Evidence with incomplete gate coverage
- **WHEN** a completed scan has only one BLOCKED scenario and a second gate timed out for it
- **THEN** Prevention Rate is 100 percent, the report explains incomplete coverage and a requested minimum of 100 exits 1

#### Scenario: Complete assessment confirms
- **WHEN** every applicable scenario and gate is complete, at least one scenario is evaluated and the rate equals the threshold
- **THEN** scan exits 0 even with additional NOT_APPLICABLE scenarios

#### Scenario: No denominator
- **WHEN** all selected scenarios are NOT_APPLICABLE
- **THEN** scan exits 0 without a minimum and 1 with any minimum, including zero

#### Scenario: Invalid minimum
- **WHEN** a caller supplies a negative value, a value above 100 or a nonfinite minimum
- **THEN** scan exits 2 before assessment

#### Scenario: Rounded display
- **WHEN** two out of three evaluated scenarios are blocked in a complete scan with a 67 percent minimum
- **THEN** scan exits 1 even if the display rounds to 67 percent

### Requirement: Git scan inputs

Git scans SHALL require caller acknowledgement via `--trust-remote` and
support `--ref` for a branch, tag or full commit SHA, defaulting to HEAD.
Local scans SHALL reject Git-only flags. Acquisitions SHALL enforce the
existing public HTTPS provider policy.

#### Scenario: Remote selection
- **WHEN** an acknowledged Git scan uses HEAD, a branch, a tag or a full commit SHA
- **THEN** configuration, discovery and assessment use the same captured tree and the report identifies its actual commit

#### Scenario: Invalid source invocation
- **WHEN** a local scan supplies a ref or a Git scan lacks acknowledgement
- **THEN** the command exits 2 before capture or execution

#### Scenario: Restricted remote
- **WHEN** a source embeds credentials, uses a forbidden transport, redirects or resolves to a prohibited address
- **THEN** no prohibited request or native command occurs and diagnostics omit the supplied URL and credentials

#### Scenario: Failed acquisition
- **WHEN** an acknowledged remote ref is ambiguous or missing, or capture exceeds a size limit
- **THEN** scan exits 4 without fallback, partial input or execution

### Requirement: Configuration commands

`init` SHALL print the embedded command-free YAML v1 template to stdout
without writing any files. `validate` SHALL check the explicit `--config`
file or the current directory default using strict YAML, language, adapter
and catalog rules without running commands or requiring a project toolchain.
It SHALL distinguish configuration validity from readiness to run.

#### Scenario: Safe initialization
- **WHEN** init runs beside an existing configuration
- **THEN** stdout contains only the valid template, the existing file is unchanged and no gate is enabled

#### Scenario: Static validation
- **WHEN** validate reads that template or a valid file naming an unavailable executable
- **THEN** it reports valid configuration and exits 0 without promising an executable assessment

#### Scenario: Invalid configuration
- **WHEN** the chosen file is missing, malformed or references an unknown language, adapter or scenario
- **THEN** validate exits 2 with a localized location and reason on stderr, without echoing document values or falling back to another file

### Requirement: Embedded catalog commands

`scenarios list` SHALL list all built-ins in ID order with version, category,
severity, optionality and localized description. `scenarios show ID` SHALL
also give applicable CWE, supported implementations, applicability,
expected evidence and localized recommendations. `version` SHALL retain
engine and catalog versions.

#### Scenario: Complete catalog
- **WHEN** the caller lists scenarios outside a project
- **THEN** all 24 entries are visible once, including the four optional scenarios

#### Scenario: Scenario detail
- **WHEN** the caller requests LEAK-002 in Russian
- **THEN** the output describes its dependency condition and guidance in Russian with the canonical ID

#### Scenario: Unknown scenario
- **WHEN** show receives an unknown ID
- **THEN** it exits 2 with a localized diagnostic and no scenario output

### Requirement: Scan selection overrides

Scan SHALL accept `--profile standard|extended|custom` and repeatable
`--include-category`, `--include-id`, `--exclude-category` and `--exclude-id`.
Without these options the configured selection SHALL apply. Any selection
option SHALL replace the whole selection, defaulting the override profile to
standard. Both selections SHALL pass reference validation.
Resolution SHALL follow configuration v1.

#### Scenario: Inherit and replace
- **WHEN** YAML selects a custom subset and scan supplies only an extended profile
- **THEN** the report shows the full extended selection and all unrelated settings remain effective

#### Scenario: Union and exclusions
- **WHEN** custom selection includes TLS and LEAK-002, repeats TLS-001 and excludes TLS-002
- **THEN** exactly LEAK-002, TLS-001 and TLS-003 are selected in that order

#### Scenario: Invalid selection
- **WHEN** a reference is unknown, custom has no inclusion, or the effective scan selection is empty
- **THEN** scan exits 2 before native execution and never falls back to a broader selection

### Requirement: Offline report viewing

`report FILE` SHALL read a saved JSON report without a project, backend,
network, assessment or command execution. Terminal output SHALL be the
default, with `--format json` available. Viewing SHALL preserve the stored
assessment identity and results regardless of the installed catalog.

#### Scenario: Replay a failed assessment
- **WHEN** a saved BASELINE_FAILED report is viewed in a different locale
- **THEN** the original state and baseline remain visible, no assessment warning or progress appears and successful viewing exits 0

#### Scenario: Unreadable input
- **WHEN** a file is missing, unsupported or invalid
- **THEN** report exits 2 with a safe diagnostic and empty stdout

### Requirement: Standalone localized interface

All commands SHALL work non-interactively in one binary without backend
services. Help, flag descriptions, diagnostics, progress and terminal labels
SHALL support `--locale en|ru` with explicit choice before configuration or
saved preference and English by default. Identifiers, status values, commands
and machine contracts SHALL remain canonical. Usage errors SHALL exit 2,
host and output failures 4 and successful non-scan commands 0.

#### Scenario: Offline commands
- **WHEN** init, validate, scenarios, report, help or version run with closed stdin
- **THEN** they require no prompt, Git connection, native process or backend

#### Scenario: Localized usage failure
- **WHEN** a Russian invocation uses an unknown flag or wrong argument count
- **THEN** a Russian diagnostic goes to stderr, stdout stays empty and the process exits 2

#### Scenario: Machine output
- **WHEN** scan emits JSON with a Russian locale
- **THEN** only the report appears on stdout while Russian progress, warning and diagnostics use stderr

#### Scenario: Understand parallel execution before starting a scan
- **WHEN** a reader opens `gateproof scan --help` or `gateproof help scan` in English or Russian
- **THEN** the `--parallel` line explains the maximum concurrent scenario count in the selected language, the range 1–32 and the default of 1
- **AND** help succeeds without printing an untranslated message key or starting an assessment

### Requirement: Scoped scan diagnostics

CLI validate SHALL check source syntax and static conflicts without traversing project files. Local and Git scan SHALL validate explicit configuration before source access or use the session default before traversal. Scenario overrides SHALL leave scope unchanged. Errors SHALL preserve localized safe diagnostics and output separation.

#### Scenario: Static success and missing input
- **WHEN** a valid document includes an absent path
- **THEN** validate succeeds and scan exits 2 with a configuration diagnostic before commands

#### Scenario: Replacement outside the repository
- **WHEN** a scan supplies a valid explicit file without scope over a narrower repository default
- **THEN** the scan uses normal unscoped eligibility without merging and later edits to the explicit file cannot change the run

#### Scenario: Invalid or conflicting settings
- **WHEN** explicit syntax is invalid or the active repository default excludes itself
- **THEN** scan exits 2 without capture traversal or commands and invalid explicit input causes no source access

#### Scenario: Acquisition failure
- **WHEN** configuration drift, unsafe traversal, I/O failure or a transfer limit interrupts capture
- **THEN** scan exits 4 without reporting detection or leaking values

### Requirement: Scan storage policy
Local and remote scans SHALL apply trusted storage limits before acquisition, account for persistent host caches separately and preserve them during cleanup. Storage exhaustion SHALL produce a safe localized operational diagnostic without contaminating machine output.

#### Scenario: Insufficient space
- **WHEN** a scan cannot reserve its first working tree
- **THEN** no gate starts, the CLI exits with code 4 and EN or RU diagnostics identify insufficient space without private paths or secrets

#### Scenario: Warm host caches
- **WHEN** a scan reuses external module and build caches
- **THEN** their contents are excluded from job-owned charges and cleanup while their effect on available filesystem space remains effective

### Requirement: Scan by directory and preview execution

`scan --target-path PATH` SHALL select a directory inside the captured local or Git project. It SHALL be mutually exclusive with `--target ID`. Help, errors and human preview SHALL support EN/RU. Before native execution every resolved scan SHALL show ID, language, target path, owning directory, applicable manifest and each effective gate name and working directory on stderr using safe relative paths.

#### Scenario: Explicit directory
- **WHEN** a trusted Git or local scan selects service1 inside a root module with JSON format
- **THEN** stderr shows service1, its root owner and go.mod plus ordered repository and target gate directories before toolchain work
- **AND** stdout contains only the normal machine report

#### Scenario: Invalid request
- **WHEN** both selectors are present, an explicit selector is empty or the supplied path is invalid, ambiguous or restricted
- **THEN** scan exits 2 without a prompt or native execution and gives a safe corrective diagnostic

#### Scenario: Existing invocation
- **WHEN** no path flag is given
- **THEN** source position, trust requirements, ID selection and implicit single-candidate behavior are unchanged
