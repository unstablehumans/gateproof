# Design

## Context

[W05a](../../../../web/src/report/ReportRoute.tsx) validates the session,
snapshot and conditional report read. Its keyed page owns expiry, aborts
and page restoration. [Overview](../../../../web/src/report/Overview.tsx)
already separates snapshots from documents and suppresses results after
baseline failure. The [W04 fixtures](../../../../web/mock/fixtures.ts) and
[UI Preview](../../../../web/preview/cases.ts) use this same read path.

The [shared report](../../../../internal/report/report.go) has scenario
verdicts and gate execution facts. The [Web contract](../../../../api/README.md#report-compatibility)
adds optional, provisional gate verdicts and incomplete flags. The partial
[example](../../../../api/examples/reports.json) has a cancelled scenario and
a vet run with no verdict. It is valid input.

## Goals / Non-Goals

Implement the [analysis](specs/web-report-analysis/spec.md) and
[preview](specs/web-ui-preview/spec.md) behaviors with existing Web
dependencies. Keep data local to the authorized document and independent
of the assessed language. Avoid a second loader, a catalog join, a new
report schema or a client evaluator.

## Decisions

### D1. Share the existing report lifetime

Mount one full-width analysis section after the W05a results and interpretation
guidance, inside the same document and baseline guard. Pass the validated
`Wire["Report"]` or its scenarios directly. A separate route would need to
repeat access checks and restore the overview context. Keep filters in the
mounted analysis component so disposal of the document also clears its
selections. Reopening or reloading starts unfiltered. Keep the existing hash,
two primary destinations, one main landmark and one page heading.

Render descriptions in the active UI language regardless of the run locale.
Use only known translation keys for UI text. Treat every supplied string as
literal text, including option labels. Never use payloads as HTML, URLs,
style names, DOM IDs or dictionary keys for localization. Exclude execution
details, raw errors, evidence and recommendations from this surface. Keep
report data and selections out of application storage, logs and telemetry.

### D2. Preserve row identity and explicit attribution

Start with `report.scenarios` in document order. Retain the original
position with each row through filtering. Use ID and version as visible
identifiers and a stable row number in both views to disambiguate repeats.
W05a's escape lookup by unique ID can intentionally return unavailable
details. Reusing that lookup here would discard valid rows.

Collect distinct names from scenario gate lists in first-seen order.
The baseline describes different executions and cannot establish which
gates ran for a scenario. Do not introduce columns from baseline, catalog
or configuration. Index each row independently by exact gate name using
a Map, recording duplicates explicitly. Array positions can change across
scenarios and several gates can share an executable.

| Runs with that name in this row | Cell |
| --- | --- |
| None | Localized “No run recorded” |
| One with no `verdict` | Localized “Verdict unavailable” |
| One with a `verdict` | Canonical gate verdict with W02 status cue |
| More than one | Localized “Ambiguous gate” even if verdicts agree |

Keep neutral explanations separate from all nine verdicts. A missing run
does not establish why a gate is absent. Only the scenario's own
`incomplete === true` triggers its warning. Never propagate that warning
to an individual gate. Recheck provisional fields with the current model
before implementation. Escalate discrepancies to the owners of 07 and 10
for reconciliation before integration. W05b needs no Phase 2 edits.

### D3. Use one set of filters for both views

Place four labeled native single-select controls, a reset button and a
localized matching count above the matrix and table. Derive options from
the entire scenario list, including categories without a summary. Use an
empty value for “All” because W03 requires nonempty codes and names.
Keep choices stable on each edit. Cascading options would hide the way
out of a conflicting selection. Compare exact technical values, including
case, with AND across dimensions. Match a gate even if its name repeats
or its verdict is absent. Focus the matrix on the chosen gate so a reviewer
can isolate a column even when every gate ran for every scenario.

Apply this predicate once and share the ordered rows. Show matching rows
out of `scenarios.length`. Selection size can exceed retained rows, and
evaluated counts exclude some verdicts. The overview keeps the full report
at all times. Announce count and no-match feedback through a polite status
region. Keep reset focusable after use. Distinguish three empty states.

| Condition | Presentation |
| --- | --- |
| No scenario entries | Explain once, omit controls and both tables |
| Entries but no gates in the document | Keep scenario filters and table, disable gate selection and explain the missing matrix |
| Active filters match nothing | Retain controls, show zero matches and reset guidance in place of results |

### D4. Keep comparisons readable

Follow W02's Analytical Workspace and [Web design system](../../../../web/README.md#design-system).
Reuse theme tokens, Panel, Button, TechnicalLabel and Status. Group controls
with visible labels. Use compact separators and tabular digits, with
canonical text and distinct symbols for verdicts. Keep severity and
incomplete coverage separate. Use the existing contrast thresholds of
4.5:1 for text and 3:1 for focus and essential control edges.

Lead with the matrix so descriptions do not push gates out of view. Follow
with a table for scenario metadata and localized descriptions. Use named
tables and row and column headers. Wrap long technical values. When space
runs out, reflow rows into labeled groups that repeat the relevant field
or gate beside each value. Keep associations available to assistive
technology and expose each value once. This costs vertical space but
keeps wide reports usable at 320 CSS pixels without tiny type, hover-only
legends or page overflow. A grid library and virtualization would add
keyboard complexity for a catalog of 24 scenarios.

### D5. Extend UI Preview through its existing case list

Keep published IDs and the [local transport](../../../../web/preview/transport.ts).
Use mixed, blocked, categories and partial cases to exercise real analysis
controls. Add stable, bilingual cases for sparse and repeated names across
several rows, long values and many gates, a nonempty report with no runs
and a retained empty report. Use explicit, consistent synthetic facts.
The existing empty case has empty summaries and still has a scenario.
Keep it distinct. Let reviewers reach zero matches with DETECTED and QLT
in the categories case. A second preview-only filter implementation could
mask product regressions.

## Risks and verification

- More selects and repeated scenario IDs break global assertions. Scope
  W05a checks to their original regions, select the preview picker by
  accessible name and check cells by row and gate. Update
  [browser cases](../../../../web/e2e/preview.spec.ts) and the
  [deployed-site check](../../../../web/e2e/verify.ts) together. Exercise a
  filter and reset after direct reload while retaining revision, asset,
  navigation and network checks.
- Extend geometry checks to cover new labels, cells and controls without
  treating nested text as a collision. Check axe, focus and contrast in
  Chromium and inspect actual screenshots of the application and preview.
  Require independent review by another agent before implementation ends.
- Validate cases through W03. Keep synthetic inputs in tests and the
  separate preview build. Verify both build orders and continued production
  denial for unauthorized sample links. Preserve W04 loopback isolation.

## Delivery and rollback

After planning approval and merge, deliver a separate implementation PR.
The existing Pages workflow publishes and verifies the tested preview on
main. Check the deployed revision and analysis interaction after merge.
Reverting the implementation restores W05a and its preview without a
migration or changes to deployment permissions.
