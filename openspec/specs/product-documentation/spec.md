# product-documentation Specification

## Purpose

Help GateProof users find the right instructions in English or Russian
through a searchable static site that can be verified independently.

## Requirements

### Requirement: Independent single edition

The documentation SHALL provide one static edition tracking `main` with
all runtime assets on the same origin. It SHALL build from a checkout
using only the declared Docs prerequisites. CLI and Web builds and tests
SHALL remain independent of the Docs toolchain and output.

#### Scenario: Verify a candidate
- **WHEN** a contributor builds a PR checkout and serves only the output at the origin root
- **THEN** both languages open and reload without a backend, credentials, third-party requests or telemetry
- **AND** the site shows only the candidate content with no release selector or versioned copies

#### Scenario: Build products separately
- **WHEN** contributors build and test the CLI or Web with their own prerequisites before and after a Docs build
- **THEN** neither product requires a Docs step or changes to its files or checks

### Requirement: Task-oriented entry

The entry page SHALL explain what GateProof helps readers evaluate,
group available instructions by user task and identify the next action
and expected outcome. It SHALL distinguish running commands from reading
an existing report and label the language of linked external guidance.

#### Scenario: Choose a run path
- **WHEN** a reader wants to assess a project
- **THEN** they can identify the CLI and Web paths and reach the relevant current instructions
- **AND** before the run links they learn that commands run natively and require a reviewed project and a trusted host without sensitive access

#### Scenario: Inspect existing results
- **WHEN** a reader already has a saved JSON report
- **THEN** they can identify `gateproof report` for CLI and local file opening for Web and reach instructions for both without starting an assessment
- **AND** navigation offers no unfinished destinations

### Requirement: Linked English and Russian pages

Each published article SHALL have separate English and Russian sources,
reciprocal links, corresponding routes and a correct document language.
Navigation, accessible names and search feedback SHALL use the active
language. Commands, identifiers, statuses and data contracts SHALL keep
their canonical spelling.

#### Scenario: Switch while reading
- **WHEN** a reader follows the language control from an English article to Russian and back
- **THEN** each destination shows the same topic in the selected language and survives reload
- **AND** technical values retain their spelling

### Requirement: Accessible navigation and themes

Readers SHALL be able to identify the current page, skip navigation,
follow section links, search and change language and theme by keyboard.
Controls SHALL have accessible names and visible focus without traps.
Light and dark themes SHALL provide at least 4.5:1 text contrast and
3:1 contrast for focus and essential control cues against adjacent colors.

#### Scenario: Navigate a narrow page
- **WHEN** a reader uses either language and theme at widths from 320 CSS pixels
- **THEN** the article, outline and controls remain usable without clipping, overlap or page-level horizontal scrolling
- **AND** following or reloading a section link leaves its heading visible

#### Scenario: Operate without a pointer
- **WHEN** a keyboard user activates the skip link, opens and dismisses navigation or search, and switches theme
- **THEN** the skip link moves focus to main content and dismissing an overlay restores focus to its trigger
- **AND** changing theme preserves the page, language and focus on the theme control and exposes the selected state

### Requirement: Local search

Search SHALL find article content in the active language using only site
assets. It SHALL keep queries local and treat them as text. Readers SHALL
be able to recover from a failed or empty search. Both states SHALL be
announced to assistive technology without taking focus from the input.

#### Scenario: Find a topic
- **WHEN** a reader searches for an English term in English or a Cyrillic term in Russian
- **THEN** only matching articles in the active language appear and a keyboard selection opens the correct destination
- **AND** repeating the shared term `JSON` after a language change yields results only in the new language

#### Scenario: No match
- **WHEN** a query has no matches
- **THEN** the reader receives localized feedback and can edit the query and find a result without reloading

#### Scenario: Missing index
- **WHEN** the search index cannot be loaded
- **THEN** localized feedback distinguishes unavailable search from no matches and the reader can still navigate to an article

### Requirement: Independent Docs verification

A separate Docs check SHALL verify changes to site inputs and its own
workflow on pull requests and pushes to `main`. It SHALL require a frozen
dependency install, bilingual source parity, a production build, valid
internal links and assets, valid linked README sections and browser
checks of the built site. Failure at any stage SHALL fail the check.

#### Scenario: Valid change
- **WHEN** the sources, links, dependencies and browser behavior pass verification
- **THEN** the check succeeds without installing the Go or Web projects, running assessments or deploying a site

#### Scenario: Hidden translation gap
- **WHEN** either locale has a missing, extra, duplicate or mismatched page or a missing or empty required translation
- **THEN** verification identifies the offending locale and page or key and fails even if fallback would render a page

#### Scenario: Broken destination
- **WHEN** a page links to an absent local route, file, fragment or README section, or two pages claim the same route
- **THEN** verification fails with a diagnostic identifying the offending source and destination or conflicting routes

#### Scenario: Dependency drift
- **WHEN** a direct dependency declaration conflicts with the lockfile
- **THEN** verification fails without rewriting the lockfile

### Requirement: Feature instructions ship with behavior

Repository and OpenSpec instructions SHALL direct feature owners to name
affected guides in proposals, plan documentation and verification tasks,
and update both languages in the same implementation PR as user-visible
behavior. Such updates SHALL leave the Track D slot available.

#### Scenario: A feature precedes its chapter
- **WHEN** a feature changes a user task that has no guide
- **THEN** the owner plans a focused pair of linked pages, coordinates shared material and verifies the steps against the feature
- **AND** review includes the results, applicable Docs checks and inspected visual evidence where useful

#### Scenario: No reader impact
- **WHEN** a change affects only internal implementation
- **THEN** the instructions allow the owner to proceed without creating a user guide

### Requirement: Task-page template

Contributors SHALL have a reusable template outside the published site
that guides readers from prerequisites through steps to an observable
outcome and recovery. It SHALL explain pairing languages and preserving
technical values.

#### Scenario: Prepare a new page
- **WHEN** a contributor follows the template for a task supported by CLI and Web
- **THEN** they can present both paths under that task, use synthetic examples and identify what to check before review
- **AND** readers see no author prompts in navigation or search

### Requirement: Reproducible documentation examples

Local checks and Docs CI SHALL compare published code blocks in each
language with shared, nonempty synthetic examples, verify matching
example references and validate YAML and JSON syntax. The check SHALL
read only designated examples and SHALL NOT execute snippets.

#### Scenario: Equivalent examples
- **WHEN** the paired pages use the same checked examples, including a block nested inside a list
- **THEN** verification passes despite translated prose or different line endings

#### Scenario: Example drift
- **WHEN** a reference is absent, mismatched or unsafe, a fixture is missing or blank, a block differs, or structured input is malformed
- **THEN** verification fails with the page and offending location or reference without printing the example body

#### Scenario: Unsafe example
- **WHEN** a reference attempts path traversal or follows a symbolic link outside the examples directory
- **THEN** verification rejects it before reading the target
- **AND** commands shown in a block never run

### Requirement: Guided first assessment

The documentation SHALL give English and Russian readers a linked path
from the task index through an introduction, source installation, one
trusted synthetic assessment and a repeat run after a gate improvement.
Readers SHALL see prerequisites, native execution risks and a safe place
to work before running commands.

#### Scenario: Start with a clean checkout
- **WHEN** a reader follows either language on a supported host
- **THEN** they can build and verify the CLI, create a new example outside the checkout, validate the gate and run one selected scenario
- **AND** the guide explains what changes in the temporary copy and how to leave the original project untouched

#### Scenario: Navigate a long example
- **WHEN** a reader finds the guide by search or the task index, follows a section link and switches language
- **THEN** the corresponding guide is available with the same steps, code and technical values
- **AND** the reader can copy commands and return to the index at narrow and wide widths

### Requirement: Evidence for the improvement

The walkthrough SHALL demonstrate a passing baseline and a missed
defect followed by another passing baseline and a blocking result for
the same scenario. It SHALL explain the specific matching evidence,
the gate change and what the results cannot establish.

#### Scenario: Compare runs
- **WHEN** a reviewer repeats the documented experiment with a real CLI and reviewed synthetic inputs
- **THEN** the first result is `MISSED` and changing only the gate's package scope yields `BLOCKED` with a matching diagnostic
- **AND** verification fails if the baseline, scenario, verdict, evidence or original source differs from expectations

#### Scenario: Baseline failure
- **WHEN** the gate fails on the unchanged project
- **THEN** the guide explains why injection stops, how to check the original gate and how to retry
- **AND** verification distinguishes this state from a successful detection or a miss

### Requirement: Choose and follow an assessment

The documentation SHALL guide readers in both languages from the task
index through source, target, configuration, profile and scenario choices
to execution, progress, cancellation and completion. It SHALL associate
CLI and Web actions with each decision where supported and state trust
requirements before execution.

#### Scenario: Select a workload
- **WHEN** a reader chooses a local directory or a reviewed Git source
- **THEN** they can identify supported interfaces, select a ref and a single target where relevant and check the effective inputs
- **AND** they can predict the effect of profile and filter replacement, exclusions and parallelism limits

#### Scenario: Recover or stop
- **WHEN** a choice is invalid, status updates stop or the reader wants to cancel
- **THEN** the guide explains the applicable recovery or cancellation action, how to confirm the outcome and where to find any available result
- **AND** it distinguishes a paused view from a stopped assessment

### Requirement: Checked CLI reference

Both languages SHALL provide a navigable lookup for available commands,
subcommands, arguments and flags, including values, defaults and constraints
where relevant. Verification SHALL compare coverage to the current CLI.

#### Scenario: Look up a command
- **WHEN** a reader follows a workflow link to the command reference
- **THEN** they can find syntax, supported options and a path back to the task in their language

#### Scenario: Detect drift
- **WHEN** a documented command or option is missing, extra or on the wrong command compared with the current binary
- **THEN** the reference check fails with an actionable difference

### Requirement: Configuration reference

Readers in both languages SHALL be able to create and validate a
configuration for a supported project. The reference SHALL cover the
available v1 fields, required combinations, defaults, limits, repository
and target binding, override precedence and Web policy constraints.

#### Scenario: Configure a module
- **WHEN** a reader starts from the CLI template or replaces a configuration in Web
- **THEN** they can choose the file, target, gates, selection, execution limits and reporting settings and check the effective configuration
- **AND** they know which checks still require actual execution

#### Scenario: Correct invalid settings
- **WHEN** validation rejects a field, reference or command
- **THEN** the reader can distinguish configuration errors from policy restrictions and take an appropriate next step without bypassing policy

### Requirement: Verified gate recipes

The site SHALL provide linked, reusable EN/RU examples for the supported
gate integrations, including all registered adapters. It SHALL explain
prerequisites, native execution, working directory, arguments, timeout,
finding source, success and blocking criteria and how to verify results.

#### Scenario: Connect an existing check
- **WHEN** a reader chooses a tool or custom output format
- **THEN** they can copy a complete example, validate it and follow the documented check on a trusted synthetic project
- **AND** verification compares each recipe with GateProof and records the actual outcome

#### Scenario: Avoid false conclusions
- **WHEN** a report is missing, malformed or unrelated to the injected defect
- **THEN** the guide explains how to check the adapter and output and why an exit code alone cannot establish detection
- **AND** the example verifier rejects invalid configurations without executing their gates

### Requirement: Browse documentation across pages

The documentation SHALL provide localized navigation between published
guides on each article, grouped by task. It SHALL show the current page
with a non-color cue and an accessible current-page indication, separate
from the current section of the article.

#### Scenario: Read on a wide screen
- **WHEN** a reader opens a guide or a section link at desktop width
- **THEN** a persistent left menu links to the published guides, the article is in the center and the section outline is on the right
- **AND** scrolling, reloading, navigating or switching languages keeps the correct destination marked and all links reachable

#### Scenario: Browse on a narrow screen
- **WHEN** a reader opens the drawer by keyboard or pointer at widths from 320 CSS pixels
- **THEN** the active guide and translated links are available, focus stays within the open drawer and the background cannot be operated
- **AND** a close control, Escape and backdrop dismissal restore focus and preserve the reading position
- **AND** choosing a link opens its local destination with the drawer closed

#### Scenario: Recover from layout or search changes
- **WHEN** a drawer is open and the layout becomes wide, or search is unavailable
- **THEN** readers can still navigate by guide without a trapped focus, blocked scrolling or overlapping controls
- **AND** both themes retain readable contrast and visible keyboard focus

### Requirement: Browse built-in scenarios

The documentation SHALL let readers in both languages find every current
scenario by ID or category. Each entry SHALL expose its version, category,
severity, optional status, CWE when present, implementation, applicability,
defect, expected evidence and remediation.

#### Scenario: Follow an ID from a result
- **WHEN** a reader searches or opens a scenario link and changes language
- **THEN** the same ID is available with equivalent facts and localized explanations
- **AND** the reader can locate the scenario in the product and return to selection or gate configuration

#### Scenario: Check a proposed explanation
- **WHEN** a scenario has an unmet requirement or a gate reports an unrelated finding
- **THEN** reviewed examples distinguish applicability, a matching finding and insufficient evidence
- **AND** readers can identify a code fix and a way to check the gate

### Requirement: Reproducible catalog publication

Published scenario facts SHALL be generated deterministically from the
built-in catalog and verifiable against the current product. The static
site SHALL remain usable without a CLI or external data service.

#### Scenario: Regenerate without manual transcription
- **WHEN** a maintainer refreshes and compares both languages from the same build
- **THEN** the outputs agree with the built-in catalog, retain reviewed prose and produce no changes on a second run

#### Scenario: Reject stale or unsafe data
- **WHEN** inputs drift, an ID or translation is missing, the format is unknown or generated values are edited
- **THEN** verification reports the mismatch and provides a recovery path
- **AND** generated text cannot introduce executable markup or expose private mutation data

### Requirement: Interpret an assessment

The documentation SHALL guide readers in both languages from a run summary
to a defensible next action using an annotated example.

#### Scenario: Trace a result to evidence
- **WHEN** readers investigate a completed example
- **THEN** they can check the run identity, scope, baseline and completeness, locate a scenario and gate, and inspect findings and recommendations
- **AND** they can use available Web filters and distinguish view changes from changes to the assessment

#### Scenario: Check the reported rates
- **WHEN** readers compare blocked, detected and missed results
- **THEN** worked counts explain detection, prevention, miss, escape, coverage and high and critical escape rates, including which results enter each denominator
- **AND** the guide distinguishes a zero denominator from a measured zero

#### Scenario: Recognize limits
- **WHEN** a report is incomplete, a scenario was skipped or an execution failed
- **THEN** readers can distinguish all current verdicts and identify reliable evidence and appropriate follow-up
- **AND** the guide explains why command results and catalog coverage cannot establish deployment policy or project security

### Requirement: Revisit results safely

The documentation SHALL explain supported save and reopen paths in CLI and Web in English and Russian.

#### Scenario: Return to a saved report
- **WHEN** readers want to inspect a past run
- **THEN** they can select an available format, save and reopen it where supported and understand file sensitivity, local processing and access limits

#### Scenario: Recover from an unusable file
- **WHEN** a viewer rejects a report
- **THEN** readers can check compatibility and recover without uploading the report or rerunning project commands unnecessarily

### Requirement: Use assessment outcomes in CI

The documentation SHALL provide an EN/RU path to configure a noninteractive
assessment of a trusted project, handle output and interpret the job status.

#### Scenario: Run the example in a job
- **WHEN** a reader follows the documented prerequisites and reviewed example
- **THEN** a reproducible scan writes machine-readable output separately from progress and preserves the scan status
- **AND** the reader knows how to protect saved results and handle absent or partial files

#### Scenario: Decide whether the minimum was confirmed
- **WHEN** a reader compares outcomes with and without a prevention threshold
- **THEN** the guide explains every current scan exit code, precedence, equality and rounding, incomplete evidence and zero denominators
- **AND** readers can distinguish scan status from a gate exit code or successful report viewing

### Requirement: Choose a safe path and recover

The documentation SHALL explain the current trust boundary, privacy and
recovery steps for CLI and Web in both languages.

#### Scenario: Decide whether to proceed
- **WHEN** readers consider a source, an execution host or a report
- **THEN** they can recognize unsafe workloads and access, native execution limits, repository and credential constraints and the lifetime of sensitive information
- **AND** they know when to stop and how to keep project and report data private

#### Scenario: Recover from a failure
- **WHEN** readers encounter a source, setup, baseline, execution, result or access problem
- **THEN** they can find the symptom, check likely causes, take a safe action and verify recovery or recognize when recovery is unavailable
- **AND** linked FAQ and glossary entries help them interpret the product's terminology and return to the appropriate task

### Requirement: Choose an interface for a task

The EN/RU guides SHALL group shared tasks by goal with keyboard-accessible
Web and CLI tabs, one remembered selection and common explanations outside
the panels. Navigation SHALL distinguish shared concepts and focused
interface-specific articles, retaining established routes and section links.

#### Scenario: Continue in the chosen interface
- **WHEN** a reader selects CLI on an assessment step, moves to configuration or saved results, changes language and reloads
- **THEN** the chosen interface remains active across related steps and the reader can switch back to Web by keyboard
- **AND** shared concepts, metrics, catalog and focused CLI and Web articles remain reachable without switching tabs

#### Scenario: No preference storage
- **WHEN** storage is empty, invalid or inaccessible
- **THEN** shared tasks start on Web and both paths remain usable with visible focus and selected state

### Requirement: Start in a browser

The site SHALL guide a reader in either language from a clearly marked demo
through their own approved Git assessment without terminal steps. It SHALL
show actual Web screenshots with synthetic data and localized text alternatives.

#### Scenario: Follow the Web guide
- **WHEN** a reader has a trusted GateProof Web service and an approved repository
- **THEN** they can distinguish the demo from a real result, inspect the revision, select a target, validate YAML, select scenarios and review native execution risk before launch
- **AND** they can follow progress, confirm the outcome, examine evidence and save a report before access expires

#### Scenario: Cannot proceed
- **WHEN** inspection, validation or baseline fails
- **THEN** the guide identifies a safe correction and where to resume without claiming detection

### Requirement: Equivalent static publications

The site SHALL support both standalone root publication and packaged
publication under `/docs/` with the same content and local assets.

#### Scenario: Navigate either build
- **WHEN** a reader opens a deep link, reloads, uses the sidebar or drawer, switches languages on a fragment and searches in each language
- **THEN** the correct articles, section targets, illustrations and search results stay within that publication and keyboard navigation works from 320 CSS pixels in both themes
- **AND** a missing search index still permits navigation and displays localized recovery
