# Design

## Context

The [W04 walkthrough](../../../../web/README.md#local-mock-api) produces a
session and an assessment ID. Its default run ends in `COMPLETED` with
two evaluated scenarios, one `DETECTED` with a gate timeout and one
`MISSED`. Both appear in the high and critical summary. A cancelled run
can retain a report without any provisional fields. A failed baseline
usually has a status snapshot only. These cases exercise different parts
of the [Web contract](../../../../api/README.md#report-compatibility).

## Goals / Non-Goals

Make these outcomes readable without opening individual gate details.
Keep report rendering reusable by W06 and the read path usable by W08.
Leave assessment execution, active-run recovery and session management
to W08. No new API operation, report model or dependency is needed.

## Decisions

### D1. Read an existing assessment within the shell

Add `#/assessment/:id/report` in the [hash router](../../../../web/src/app/App.tsx).
Keep Online Assessment current on this child location, one main landmark,
one localized h1 and the existing skip and focus behavior. The only route
parameter is the opaque W03 assessment UUID. It identifies a resource and
grants no access. Keep inputs, session tokens and report content out of
the URL. Validate the ID with the W03 schema before any request. Preserve
the shell fallback for unknown paths.

Use a thin route component and a separate overview that accepts validated
data. Contributors can open the link in the same browser after the W04
walkthrough. A fixture embedded in the shell would bypass authorization,
conflict with the production guard and pre-empt the Home demo. Opening
Home or the empty Online Assessment section still makes no API calls.
There is no setup form, launcher, polling, stream or automatic redirect
from an active run.

### D2. Load with the existing client and keep data local to the view

Use [createApi](../../../../web/src/shared/api/client.ts) and its generated
`Wire` types. On entry read `session()`, then `status(id)`. These reads
cost an extra round trip compared with fetching the document directly.
They supply the deadline and preserve baseline outcomes even when no
document exists. Use the fixed UTC expiry, including the time zone in
the localized display. A read never creates or extends a session.

| Snapshot or response | View |
| --- | --- |
| Read in progress | Localized loading status, previous data cleared |
| `pending` or `REPORT_PENDING` | Report pending, no execution controls |
| `unavailable` or `REPORT_UNAVAILABLE` | Report unavailable, retain the authorized terminal state and separate baseline where supplied |
| `available` | Read `report(id)` once per load, including interrupted runs. Use its facts after identity and terminal state agree |
| 401 or elapsed deadline | Clear protected data and show session unavailable |
| 404 | Same missing result for foreign and unknown resources |
| Invalid response, mismatched state, service or transport failure | Safe localized failure without old results or raw messages |

The client validates schemas and matching IDs. Reject inconsistent expiry
or terminal state across responses. Keep the report in memory only. Key
the view by ID and invalidate each load on navigation, replacement or
expiry so late successes and failures cannot affect another view. Arm a
deadline while waiting and displaying, check again before accepting data
and on return from a suspended page. Revalidate access on page restoration
before redisplay. Clear timers on teardown. No application cache, history
of results, telemetry or logging of payloads. Server enforcement belongs
to 10. W05a can react to known expiry and access loss, without detecting
revocation in another tab continuously.

### D3. Make the dashboard readable in review order

Follow W02's compact Analytical Workspace design. Use the existing
[theme tokens](../../../../web/src/main.css), `Panel`, `TechnicalLabel`,
`Status` and bundled EN/RU messages. Allow this view to use the shell width
beyond the narrow placeholder body. Keep one reading order across widths.

1. Lead with terminal state, explicit completeness and session deadline.
   Group assessment ID, full revision, target ID, language, path, profile,
   reported scenario count, schema, engine and catalog versions and elapsed
   time in a compact definition list. Format nanoseconds with explicit
   units. Show supplied target facts as labeled text, preserving distinct
   metadata keys without branching on language. Keep unavailable facts
   explicit. Avoid calling the reported count a catalog total.
2. Give baseline its own region with gate names, success, blocking flag,
   timeout and exit code as separate facts. Use the document when present,
   otherwise the authorized terminal snapshot. For `BASELINE_FAILED` lead
   with the stop before mutation and omit scenario effectiveness panels,
   even for a document with placeholder counts.
3. Put overall counts and rates together. Surface high and critical escapes
   alongside them on wide screens. Place category comparisons below.
   Use labeled numeric groups and tabular digits instead of a chart library.
   This keeps exact counts readable with long translations and no color.
4. Stack groups and wrap long tokens at narrow widths. Keep visible labels
   adjacent to values, a logical heading hierarchy and text plus symbols
   for outcomes. Announce loading and errors without stealing focus. Use
   W02 contrast targets of 4.5:1 for text and 3:1 for essential cues.

Include concise localized guidance on interpretation. Command blocking
alone cannot establish merge or deployment policy, and catalog coverage
cannot establish project security.

### D4. Preserve evaluation and missing data

The [shared model](../../../../internal/report/report.go) and
[OpenAPI schema](../../../../api/openapi.yaml) supply counts and ratio values.
Use one metrics presentation for overall and per-category data. Format
available ratios with locale-aware percentages. Keep meaningful precision
near zero and one. Show N/A whenever availability is false, ignoring the
numeric placeholder. Use supplied counts alongside the rates without
computing numerators, denominators or a score.

| Source | Display rule |
| --- | --- |
| `metrics` | Evaluated, applicable and all nine outcome counts. Detection, prevention, miss and escape use evaluated as context. Coverage uses evaluated and applicable |
| `categories[]` | Each supplied category and its own metrics in report order. Missing signifies unavailable, empty means no entries supplied |
| `incomplete` | True marks incomplete, false is explicit completeness, absent means unknown. Keep state, coverage and this flag independent |
| `scenarios[].incomplete` | Identify explicitly incomplete scenarios with ID and supplied verdict even outside the escapes list. Never infer the report flag from them |
| `high_critical` | Show evaluated count, escape rate and supplied escape IDs. Match by ID to show severity and verdict. Emphasize MISSED separately from DETECTED |

Categories, both incomplete flags and the high and critical summary are
provisional. Do not synthesize missing summaries from scenarios. For an
empty escape list distinguish zero evaluated from an evaluated group with
no listed escapes. If an ID lacks one unambiguous scenario match, keep
the ID visible with unavailable details. Avoid guessing by position,
severity, gate failure or exit code. Present interrupted state and retained
values together without filling unreported scenarios. Recheck compatibility
with Phase 2 before implementation and coordinate any schema issue separately.

## Risks and verification

- Use [report examples](../../../../api/examples/reports.json) only in tests.
  Add synthetic variants for critical misses, multiple categories, missing
  and empty summaries, misleading exit codes and literal markup. Resolve
  only known translation keys. Never interpret data as HTML, links, CSS
  or resource paths. Exclude raw errors, logs, commands and evidence.
- Test races with delayed responses and controlled time. Exercise a real
  W04 session in Playwright. Use controlled responses for edge states so
  tests do not depend on cancelling within a 500 ms step.
- Check keyboard use, axe, contrast and geometry in both locales and themes.
  Inspect actual Playwright screenshots and obtain independent agent review
  of the implementation before completion. Record evidence and fixes in
  the implementation PR. Live integration remains unverified until 11–12.

## Delivery and rollback

After planning approval and merge, implement under `web/` with W05a task
tracking in a separate PR. Reverting that PR restores the W02 shell and
W04 workflow without a data migration.
