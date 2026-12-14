## Context

`cmd/gateproof/scan.go` resolves flag and project preferences, builds one
public report and applies the optional prevention threshold before output.
The Web route authorizes reads and enforces expiry. Its presentation in
`web/src/report/Overview.tsx` already shares the report body with the demo.
The offline viewer can share it too, without a second evaluation or an
API client.

## Goals / Non-Goals

Match the product Report for the same data, viewport, locale, theme and
interaction state. Keep a single executable and a single portable output
file. Online navigation, setup, sessions and access to remote reports
have no role in this file.

## Decisions

### Select a renderer at the scan boundary

Extend the explicit scan flag only. Keep the YAML parser strict and use
the existing format override, including the path where capture ends
before settings exist. Record `selection.format = "html"` on an HTML
scan. Extend the saved reader's allowlist for schema 2 only so a JSON
download is replayable. This is an additional string value in the public
document. Older CLI readers may reject it. The Web wire type already
uses a string. Keep normal JSON serialization and schema 1 unchanged.

Separate scan help from the shared `cli.flag.format` lookup in both
locales so `report FILE` advertises only its own options. Follow the
existing checked writer and exit handling. Shell redirection opens its
destination before capture, so document paths outside the project.

### Share the report body and isolate online behavior

Factor the status and report content out of the session header. Keep
the same components, design tokens, responsive shell, icons, preference
controls and translations in a small offline entry. Initialize language
from the resolved scan locale, including English fallback. Use in-memory
preferences. Keep the shared filters and open details across preference
changes. Show the CLI threshold in the local header when requested,
even on partial runs. Preserve the minimum's original decimal text
alongside the recorded decision and reason. Never derive the decision
from displayed percentages.

The local header identifies a saved file and offers JSON from the file.
It has no session clock, demo label or links into the service. Leave
`ReportRoute` and its fresh authorized download path separate. A hosted
report must never fall back to local data. Exclude routing, API calls,
mock handlers, demo fixtures, storage and telemetry from the viewer.

### Package a reproducible viewer

Build one inline script and stylesheet from a dedicated entry using
the repository's pinned Web tools. Keep a deterministic, versioned copy
of the viewer in the Go source tree for inclusion in the CLI. This is
the sole packaged Web resource allowed by the proposed CLI independence
delta. Do not depend on `web/dist`, local generation, Node.js, a browser
or a network at CLI build or execution time. The standard SPA build
continues to produce one application and never rewrites the CLI.

Use an explicit maintainer refresh command. Web CI rebuilds to a temporary
location and compares bytes, including for changes only to the packaged
copy or generator. Keep the comparison independent of Go. Verify the real
CLI output in a separate integration run. Record size impact and retain
required third-party notices. A second handwritten template would drift
from the product. Embedding the whole SPA would bring session and routing
dependencies into a local file.

### Separate report data from trusted code

Serialize the final public report once with `report.WriteJSON` into a
bounded buffer before writing any HTML. Retain its existing 64 MiB
payload limit. Place those bytes in an inert `application/json` block.
Keep the encoder's JSON Unicode escaping for less-than signs so text
cannot close the block. Avoid a second round of HTML entity encoding.
Read the block as text and check the parsed shape before rendering.
Allow partial CLI reports without requiring an API session or status.
Never interpolate values into executable code, styles, URLs or markup.
Use the original UTF-8 JSON bytes for the local download
to preserve precision, including decimal thresholds. Keep the payload
separate from UI state and release temporary download URLs.

Keep the page self-contained under `file://`. Restrict executable code
to the fixed viewer with a hash-based content security policy, deny
network access, external resources, base changes and forms, and test
the actual bundle with the policy enabled. Display report strings as
text. On unreadable data show localized failure feedback without echoing
the payload or offering download. A saved file is persistent and can
contain repository and finding details. Document its handling like JSON
and recommend opening only trusted files.

## Risks and verification

- Catch visual drift by comparing the same report body in the production
  application and exported file, including filtered and expanded states.
  Match only the shared region so session metadata cannot mask differences.
- Exercise CLI reports that differ from typical online assessments,
  especially missing preparation facts, cancellation and precise thresholds.
  Preserve the original numbers for download and decisions.
- Document that shell redirection may leave a truncated file on write
  failure. Return an output error without appending a second format.
