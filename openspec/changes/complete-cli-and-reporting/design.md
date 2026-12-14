# Design

## Context

[04](../archive/2026-12-13-implement-first-assessment/design.md) deferred
authorization at gate binding, matrix rendering and saved reports. Today
`runScan` and `App.Scan` both pre-read configuration before the engine loads
it again. This cannot bind a remote default to one immutable tree.
`report.Build` counts only started scenarios and flattens findings across
gates. `Metrics.Incomplete()` misses failures masked by a positive verdict.

## Goals / Non-Goals

Keep one lifecycle, one evaluator and one public model, with the CLI
responsible for user choices and presentation. Reuse existing registries,
source providers and native supervision. Keep language-specific knowledge
in modules and composition. No new transport, persistence service, policy
language or parallel execution path.

## Decisions

### 1. Command surface and input precedence

Keep Cobra in `cmd/gateproof`. Resolve the shared locale early enough for
help, usage and parse failures. Translate all human text including version
labels, gate summaries, validation and reason codes via embedded bundles.
Use the explicit supported locale first, then the valid active configuration
or saved preference, then English. Queue early preparation progress until
locale resolution, flushing with the fallback on early failure. Keep stdout
for results, stderr for safe diagnostics, warning and progress. Never prompt.

| Invocation | Contract |
| --- | --- |
| `init` | Print `config.Template()` verbatim. Users redirect it to a chosen file. No overwrite logic or hidden commands. |
| `validate [--config FILE]` | Validate the explicit file or current root default, with the same bounded strict decoder, registry checks, adapter lookup and catalog resolution as scan. Report static validity only. |
| `scenarios list`, `scenarios show ID` | Use the embedded catalog and registered implementations. Show localized guidance and evidence expectations without rendering mutations. |
| `version` | Preserve both embedded version values. |
| `scan [directory or HTTPS URL]` | Retain 04 flags. Add remote and selection options below. |
| `report FILE [--format terminal or json]` | View a user-saved document. Default to terminal even for a JSON-producing scan. |

Only scan needs the execution environment. Static validation accepts the
empty-gate template. It rejects invalid references even on excluded entries,
unknown adapters, unsupported locales and selections resolving to no IDs.
Discovery, selected gate availability and real directories require scan.
Keep config v1 unchanged. Replace the whole selection when any selection
flag appears. Merging individual lists could silently carry exclusions from
YAML into a new profile. Validate YAML independently first, then apply
`--profile` (default standard for a replacement) and repeated include/exclude
category and ID flags using the same resolver. Require a nonempty effective
selection. Keep all other configuration fields and caller ceilings.

Invalid usage or configuration exits 2, including parser errors, bad
references and ambiguity in target selection. Identify eligible IDs safely
when a choice is required. Distinguish unsupported language from an
unavailable tool or failed acquisition (4). A successful viewer exits 0
regardless of the stored state. Treat output errors as failures.

### 2. Source, trust and native binding

Classify a URL before any local path lookup. Reject non-HTTPS transports,
credential-bearing URLs, malformed invocations and Git-only flags on local
paths with safe usage errors. Reserve `--trust-remote` for the caller's
explicit decision to run a trusted remote workload, even with an explicit
config. A successful fetch grants no authority. The warning still explains
native execution and possible toolchain and dependency fetches. Keep the
existing local trust decision. Never execute arbitrary public projects in
tests.

Construct `source.Local` or `source.Git` at the CLI boundary with the current
selection and budgets. Pass the optional ref without retries against HEAD.
Retain HTTPS destination checks on every connection, blocked redirects,
no ambient credentials or helpers and the verified commit. Keep cancellation
and deadlines active from acquisition through finalization. Use explicit
file validation before capture and load a default only from snapshot bytes.
Preserve separate repository ceilings and charge elapsed capture time.
Avoid a second fetch for discovery or authorization.

Replace pre-reads in the scan path with a narrow callback in engine
preparation after the target, scopes, adapters and effective gates are
bound, before toolchain probes. The application resolves and approves
only those program/path/argument triples for this run. Preserve the separate
internal approvals, trusted caller policy, warning sink, temporary parent
overlap check and cleanup. An absent callback never confers authority.
Keep existing injected and preauthorized callers working. The engine has
no native imports. Move locale, output and progress resolution onto the
same validated inputs. Preserve known preparation facts even on errors.

### 3. Population and evaluation

Keep the ordered selected descriptors separately from `Result.Scenarios`.
Evaluate applicability once via the registered module on clean input
after toolchain preparation and before baseline, respecting cancellation.
Reuse decisions during execution. Preserve existing per-scenario isolation
and the baseline-first mutation rule. A check error leaves applicability
unknown and yields ERROR when that scenario is reached, without mutation.
Unvisited checks stay unknown. A failed baseline retains the inventory
and zero scenario results. Never synthesize progress or verdicts.

Use one evaluator operation for each run with the target-anchored evidence
spec, gate override and that gate's own baseline. Retain its decision and
matched findings for aggregation and reporting. Preserve the distinction
between ordinary process completion and declared success from
[01 D7](../archive/2026-12-13-bootstrap-core-architecture/design.md).
A parsed unrelated blocking exit supplies zero matches. Failures supply
no usable findings. Keep BLOCKED before DETECTED, then MISSED only for
credible absence across all gates. Preserve homogeneous timeout/error and
mixed inconclusive rules. Assessment interruption overrides the active
scenario while earlier gate judgments survive. Capture the interruption
cause at the active operation. A gate timeout and an assessment deadline
both produce a TIMEOUT cell even if the runner exposes different errors.
Distinguish cancellation from timeout and keep secondary cleanup failures
separate. Never relabel a completed gate from the final assessment state.

Count started verdicts separately from selected, applicable, unknown
and unstarted totals. Inapplicable inventory entries count towards the
selection even if baseline fails. Count NOT_APPLICABLE verdicts only when
recorded. Group by canonical category in lexical order, including categories
without runs. Compute the five §12 ratios over each group and the whole run.
Use known applicable counts for coverage only when all applicability in
that population is known. A known positive denominator and no evaluations
gives zero. Unknown or zero denominators yield N/A. High and critical
escapes use the evaluated subset of those severities, in selection order.
No interface computes metrics or joins findings by adapter.

Compute the threshold decision once from the same counts, state and
explicit incompleteness before rendering. Compare the exact count ratio
against the requested decimal percent before display rounding. Distinguish
an omitted flag from every supplied value, including -1. Record the first
applicable reason in order of terminal failure, no evaluated results,
incompleteness, below minimum, confirmed. After usage and configuration
checks, cancellation exits 130, baseline failure 3, failure or expiry 4.
A completed run with no evaluations and applicable or unresolved entries
exits 4. Otherwise an unconfirmed requested threshold exits 1 and success
exits 0. No minimum means misses alone are harmless.

### 4. Shared wire contract and migration

Use `schema_version: 2` for new scans. Preserve v1 field names, enum spelling,
nanoseconds for durations, byte units, bilingual text maps, and rates as
`{available, value}` with a ratio in [0,1] and value zero when unavailable.
Required collections serialize as arrays, including empty arrays. Keep
unknown early facts empty or omitted with an explicit unavailable state.
The v1 selection count previously tracked started runs. A new version
makes its corrected meaning and the new required fields unambiguous.

| Location | Meaning in schema 2 |
| --- | --- |
| `project`, `target`, `environment` | Source kind (local or git), safe project label, snapshot ID or commit in `revision`, target ID, language, relative path, public declared and verified facts, native mode, OS and architecture. |
| `selection` | Keep profile, effective locale, format and limits. `scenarios` counts selected IDs. Add effective `include`, `exclude` and ordered `inventory` with ID, version, category, severity, applicability (yes/no/unknown) and optional reason. |
| `selection.gates` | Effective ordered definitions with name, safe program label, resolved relative scope, adapter, findings source kind, timeout and success/blocking codes. Omit private inputs. |
| `baseline`, `scenarios` | Only recorded results. Preserve run timing, verified tool versions when known, validation, canonical outcomes and errors. Add scenario `incomplete`, scenario gate `verdict` and evidence `gate_name`. Baseline has no defect verdict. |
| `metrics`, `categories[]` | Existing counters and rates plus selected, unknown applicability and unstarted counts. Category entries pair `category` with `metrics`. |
| `high_critical` | Escaped `scenario_ids`, count `evaluated`, and `escape_rate`. Numerator is the number of escaped IDs. |
| `incomplete`, `limitations`, optional `threshold` | Explicit flag, stable interpretation codes and, when requested, `minimum_percent`, `confirmed` and `reason`. |

Use recorded scenario rows and the ordered effective gates for the matrix.
Exact gate names within each row link cells to verdicts and evidence. A
second dense matrix would duplicate judgments. Distinguish no run from
a legacy run lacking a verdict. Show the data, individual recommendations,
failed baseline, partial results and limitations in both locales. Pair
available percentages with counts and distinguish unknown coverage from
zero applicable. Identify missed severe entries separately from detections.

The [Web compatibility notes](../../../api/README.md#report-compatibility)
mark six additions provisional. Adopt their names and shapes for gate
verdicts, attribution, both incomplete flags, categories and high/critical
escapes. The Web schema pins version 1 and rejects extra properties.
Its existing clients cannot consume v2 unchanged. Supply Phase 2 golden
documents for later reconciliation in change 10. Leave API, Web schemas,
fixtures and client untouched. Keep a version-specific v1 reader for CLI
files. Preserve legacy counts as recorded, flag their historical coverage
limitation and leave missing fields unknown. A rollback to 04–06 can still
produce v1 but cannot display v2.

### 5. Safe projection and offline input

Build public data by allowlist after evaluation. Keep canonical IDs, safe
relative paths and version facts. Use a short directory or repository
label, never an absolute host path or raw URL. Expose only approved target
facts via the module boundary. Omit dependency maps and unverified values.
For evidence, retain a safe relative file and line, severity, exact gate
name and the matching catalog rule or predicate identity. An adapter's
source may contain an absolute executable and its rule can be arbitrary
when a message matches. Use the public program label for source and only
the matched catalog identity for the rule. Replace free tool messages and
validation prose with safe codes. Preserve raw streams
only in bounded internal results. Keep cleanup failures visible alongside
primary interruption causes. Escape terminal controls in all untrusted
labels, including progress and errors. Use fixed localized errors with safe
field locations instead of interpolating raw Cobra, YAML, Git or tool errors.

Support saving with `scan --format json > run.json` outside the assessed
tree. No hidden file or expiry. Accept a regular local file, bounded to
64 MiB with an extra-byte overflow check. Enforce the same limit for JSON
emission before writing, failing explicitly on overflow without truncating
findings or emitting a partial success. Decode exactly one object, rejecting
duplicate keys, trailing values, unknown schema versions and invalid typed
fields. Validate required fields, terminal states, nonnegative counters,
rate ranges, unique gate associations and version-specific invariants
before output. Decode by version and render typed data only. Reject fields outside the public v2 schema and preserve all accepted v2
values. Before either legacy rendering, omit unapproved metadata, strip
executable directories, suppress untrusted rule and source strings and
replace free validation and evidence messages with safe placeholders. Never consult current catalog data to fill gaps.

## Risks / Trade-offs

- Native execution still trusts the host and workload. Use controlled
  fixtures, synthetic secrets and offline Git transports in tests.
- A stricter completeness check can change a CI result from 0 to 1.
  Show the gate cause beside the retained positive verdict and threshold.
- Large reports can exceed the file limit. Document the limit and test
  the boundary. Keep evidence and counts consistent on every successful write.
- Schema validation cannot authenticate a saved file. Treat it as supplied
  data and never use it to authorize execution or establish a fresh CI result.
