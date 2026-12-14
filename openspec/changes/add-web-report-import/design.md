## Context

The SPA has a public demo and a protected `ReportRoute`. The latter
checks ownership, fetches status and enforces a deadline on reads and
downloads. Both paths already share Web Report components. The standalone
`Offline` page owns its own shell, schema 2 parser and JSON download.
Import needs the shared presentation inside the SPA with a separate
source of data.

## Goals / Non-Goals

Open one untrusted saved document on a static deployment. Keep Web
analysis and the recorded engine decisions intact. File validation
establishes a safe display shape. It cannot authenticate the author or
prove the assessment ran. No server fallback, new file format, export
or assessment lifecycle is involved.

## Decisions

### Keep ownership in one route

Link Home to `#/assessment/import`, a sibling of the demo outside the
ID-based execution and report routes. A fixed path keeps the existing
navigation and permits a bookmark to the empty picker. A query parameter
on a protected route would mix local input with authorization and expiry.

Use a labeled single-file control with a JSON hint and a drop target.
Suppress native file navigation on this view, accept drops only on the
target and reject mixed items, directories and multiple files as a unit.
Never follow text or URI data. Copy the File reference and immediately
reset the native input so a retry can select the same file. Picker
cancellation does nothing.

Keep idle, reading, error and ready mutually exclusive. On submission,
invalidate prior work, unmount the old report and start a fresh attempt
even for the same ID. Keep replacement and close controls available.
Publish only while that attempt still owns the active route. Cancel work,
release references and clear the DOM on close, route departure and
pagehide, including back/forward cache restoration. Ignore search,
history state and storage as report sources. A skip link or preference
change within the page preserves the view.

### Validate the file before handing it to React

Use one reader for both inputs. Check File.size against the saved reader's
64 MiB ceiling before reading, enforce the bound on actual bytes and use
fatal UTF-8 decoding. Keep large reads and validation off the UI thread
in a disposable worker. Bundle its code inline with the import view so
the first selection and each retry work after the page goes offline.
Terminate it on replacement or departure. Return only a validated
projection and exact numeric text, or a fixed error code. Discard raw
bytes and parser state.

Use a bounded JSON token pass before ordinary object decoding. A reviver
alone loses duplicate names and a plain number conversion loses precision.
Check the full grammar, decoded property names per object, one root,
trailing whitespace only and at most 12 path steps as in
`internal/report/saved.go`. Track field paths and numeric lexemes without
expanding exponents. Use own keys and maps, never merge parsed objects
into application settings or use their values as translation keys.
Reject invalid fields early and bound validation diagnostics.

Limit work independently of bytes. Budget at most 250,000 JSON values,
including containers, and 20,000 matrix cells (reported rows times
distinct scenario gate names) before mounting. Narrow layouts repeat
gate names in cell labels, so also cap the row count times the sum of
distinct gate name lengths at 4,194,304 UTF-16 code units. These proposed
browser limits allow headroom over the 24-scenario catalog while bounding
sparse input expansion. Test and document each boundary. Return a
distinct display-limit error instead of showing a subset.

### Respect the two existing saved forms

Reuse the generated Web validation definitions, selecting the declared
version explicitly. Apply file-specific changes to an isolated schema
copy and perform saved-report checks on the validated fields. Keep the
hosted client, generated files and shared contracts intact. Direct use
of the hosted validator rejects CLI fixtures. Relying on the CLI reader
alone would discard Web schema 1 extensions.

- Both versions require a nonempty assessment ID, never a routing key.
  Check terminal state, required fields, closed objects, enum values,
  portable paths, numeric ranges and baseline failure shape. Preserve
  empty facts permitted for early failures. Use the public schema for
  language and scenario data without consulting the installed catalog.
- In schema 1 accept optional Web gate outcomes, evidence attribution,
  completeness and summaries. Apply the legacy privacy projection even
  to files claiming a Web origin. Retain only approved target facts
  (`module`, `go`, `version`, `toolchain`) with safe values. Strip both
  styles of executable directory, suppress unsafe file references, map
  errors and termination to safe categories, and replace private
  evidence and validation text as in `sanitizeLegacy`. Keep missing facts
  absent. Never let legacy rules rescue malformed schema 2 input.
- For schema 2 require public fields and safe metadata, executable names,
  error categories, matched findings and validation markers. Check
  inventory identities, gate definitions, run references and evidence
  attribution within the same scenario. Allow an ordered subset of the
  inventory with gaps after interrupted parallel work. Preserve supplied
  summaries and `partial`. Never derive escape membership or totals.
- Accept the recorded formats empty, terminal and json, plus html only
  for schema 2. Validate integer tokens before conversion. Preserve
  signed 64-bit CLI limits and duration precision, including the legacy
  fixture, using exact decimal text for display when needed. Apply safe
  bounds to counts and validate rates in [0, 1] before rounding. Check
  the threshold's original decimal token at its own path against
  `ValidMinimum` and its decision/reason pairing. Whole-file text search
  could confuse an unrelated string with the threshold.

### Share the presentation and recovery paths

Mount a fresh `ReportView` with a local label, no download callbacks and
the recorded threshold when present. Reuse the threshold presentation
from `Offline`, the exact limit handling in `Context` and existing duration
formatting helpers. Bind exact values to the returned projection after
worker transfer. The shared metrics panel currently omits `partial`.
Allow the local view to show that count overall and per category where
supplied, including explicit zero, without inferring it from rows.
Keep the SPA language and theme. Render user strings
only as inert text. No imported ID becomes a link, command or file name.

Use local EN/RU messages for wrong item count or kind, read failure,
size or complexity limit, invalid encoding or syntax, unsupported version
and invalid report data. Explain how to use **Download JSON** in an HTML
report. Announce progress and errors, focus the ready heading and return
focus to file choice on close. Avoid raw exceptions, logs and automatic
retries. Allow recovery even if reading or rendering fails.

## Risks / Trade-offs

- Saved and hosted contracts evolve separately. Exercise checked-in CLI
  fixtures without rewriting IDs, Web example response bodies and real
  downloaded JSON in browser tests. Keep fixture checks independent of Go.
- Shared presentation changes can affect both offline exports. Check
  viewer reproducibility and coordinate any necessary generated refresh
  with Phase 2. Keep import controls and parsing out of the offline bundle.
- Large documents can exhaust browser resources. Test adversarial depth,
  sparse matrices, long strings and abandoned reads, including recovery
  after worker failure. Report limits explicitly in the walkthrough.
