## ADDED Requirements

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
