# Design

## Context

[ReportRoute](../../../web/src/report/ReportRoute.tsx) validates the fixed
session deadline, current snapshot and available report through W03. Its
keyed page owns cancellation, expiry and history restoration.
[Overview](../../../web/src/report/Overview.tsx) distinguishes a snapshot
from a document. [Analysis](../../../web/src/report/Analysis.tsx) keeps
original row numbers through filtering, but its matrix index deliberately
collapses duplicate names to an ambiguous cell.

The [shared model](../../../internal/report/report.go) has individual runs,
scenario evidence and localized recommendations. W03 adds provisional
gate verdicts, finding attribution and incomplete flags. The [examples](../../../api/examples/reports.json)
include both a detection with a timeout and a cancellation with no gate
verdict. The UI must accept both without interpreting findings.

## Goals and boundaries

Implement [W05c](specs/web-evidence-details/spec.md) inside the current
report using W02 components and W03 reads. Keep the two destinations,
existing hash, workflow and assessed-language independence. Avoid a new
route, a second report schema, a catalog lookup and additional dependencies.

## Decisions

### D1. Open details next to the scenario

Add a disclosure button to each scenario row. Use a localized accessible
name containing the row number and ID, an expanded state and a generated
association with the detail area. Show the selected scenario in a labeled,
full-width group immediately below its row. A separate detail route would
duplicate session handling and a dialog would hide the comparison context.

Keep one open position in analysis, keyed by the original row number in
this document. Do not key by ID, version or position in the filtered list.
Clear the selection when a filter removes the row. Preserve it across
preference changes. Keep focus on the trigger when toggling and on the
filter when filtering. Leave the existing matrix and its gate filter alone.
Label the detail group as the full scenario so a single filtered column
cannot hide a second gate's failure.

Use W02 controls, theme tokens, technical labels and status cues. Keep
the ID, version, verdict, explicit warning and localized recommendation
close to the run list and evidence. Use labeled, wrapping values and
separators that work in both table and narrow stacked layouts. Preserve
row headers and avoid adding cells to the matrix. Use the existing 4.5:1
text and 3:1 control and focus contrast thresholds.

### D2. Preserve reported facts

Read the selected scenario's original arrays. Number runs in order to
distinguish duplicates. Format nanosecond durations with units without
changing the document. Show zero, negative exit codes and explicit false
flags accurately. Indicate error presence without rendering raw errors.
Keep mutation validation and diagnostics distinct from evidence. They
are retained in the JSON document.

Show findings once in their own ordered list. A finding count describes
one gate's output and can differ from the evidence list. Compare an
explicit `gate_name` against the original scenario runs by exact name.
The small report needs no global index or cross-scenario join.

| Matching runs | Display |
| --- | --- |
| Name omitted | Gate unspecified |
| None | Supplied name and no matching run |
| One | Supplied name and matching run number |
| Several | Supplied name and ambiguous run |

Render untrusted fields as text, including technical strings, source,
message and the active recommendation. Use known keys for UI translation.
Never use payloads as HTML, file links, translation keys, element IDs,
resource paths or style names. W03 requires public-safe fields. Schema
validation alone cannot redact report text. Phase 2 and Backend must
resolve any unsafe upstream content and provisional fields before live
integration. No client-side evaluator or secret scanner belongs here.

### D3. Authorize a download on demand

Place a single report action beside the access deadline when a validated
document is present, outside the scenario guard. This covers retained
baseline-failure and empty documents without enabling snapshot exports.
A prebuilt link could outlive access revoked in another tab.

Reuse the active loader's typed client, injected transport, abort signal
and original deadline. On activation guard against concurrent reads and
check the active page before requesting `api.report(id)` again. The
[existing operation](../../../api/openapi.yaml) checks access directly.
It needs no bootstrap, separate export endpoint or extra session lookup.
Keep the button focusable during the read, communicate unavailability and
announce progress or failure without a second request.

The [W03 client](../../../web/src/shared/api/client.ts) can lose the
HTTP status when JSON decoding throws before it receives a parsed result.
Wrap the injected transport locally in the report loader. For a download,
preserve 401 and 404 as status-bearing failures before decoding the body.
Leave the shared client unchanged. First discard replies for a superseded
page or request, then enforce the original deadline. For a current read,
401 and 404 take precedence even with malformed JSON, an unexpected
Content-Type or an invalid error structure. Never retry either result
against the displayed document.

Check the current page and deadline again after the read and immediately
before browser handoff. Require the validated ID, terminal state and JSON
content to agree with the displayed report. Compare JSON values by type,
object members independent of insertion order, and array order. Comparing
only the ID would allow a changed report under the same ID. Compare own
keys including optional fields without mutating either document.

On success serialize the full document as UTF-8 `application/json` to a
short-lived Blob. Use a fixed prefix, validated UUID and `.json` suffix.
Trigger the browser download, remove the temporary anchor and revoke the
object URL after handoff or on cleanup, including exceptional paths.
Never expose a reusable link. The browser controls the final save. A
downloaded file remains with the user after expiry, outside Web storage.

| Result before handoff | Handling |
| --- | --- |
| Deadline reached or 401 | Clear protected state and show expired |
| 404 | Clear protected state and show missing |
| 409 | Replace the document with pending or unavailable feedback according to the W03 code |
| Invalid response or changed document | Discard the document and show the safe read failure |
| Transport failure, 503 or local preparation failure | Show a localized retryable error while the original page is active |
| Departure, replacement or pagehide | Abort and drop late successes and failures |

Keep W05a page restoration checks. An aborted or superseded callback must
never trigger a save. Handle nonconforming error bodies conservatively and
never echo server messages, report data or exceptions in feedback or logs.

### D4. Verify the same behavior in Preview

Use the [existing report cases](../../../web/preview/cases.ts) and
[local reads](../../../web/preview/transport.ts) for the initial and
download reads. Preserve all published links. Extend the report cases
with synthetic sparse findings, long values and controlled second reads
for waiting, changed, denied and retryable states. Keep per-case state
local to the injected transport and reset it on replacement. Use the
real disclosure and download action. No network fallback, copied screen
or production switch is needed.

## Risks and verification

- Check the actual downloaded file against the original validated JSON
  with Playwright, including hidden rows and omitted fields. Test delayed
  reads, session revocation, expired deadlines and navigation races.
- Scope existing table checks by role and row. Inspect screenshots at
  desktop and mobile widths, including Russian and long technical text.
- Coordinate shared cases, transport edits, messages, browser checks and
  README sections with Track B. Keep new report keys separate. Confirm
  static-only traffic and production isolation in both build orders.

## Delivery and rollback

After planning approval and merge, deliver a separate implementation PR
with tests, Preview coverage and documentation. Verify the existing Pages
deployment after merge. Reverting that implementation restores W05b with
no contract, storage or deployment migration.
