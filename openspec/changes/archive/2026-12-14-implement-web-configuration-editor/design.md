# Design

## Context

[Project setup](../../../specs/web-project-setup/spec.md) inspects a pinned
revision. [Targets](../../../../web/src/setup/Targets.tsx) currently owns the
radio selection. [W03](../../../../api/README.md#reviewed-launch) separates
inspection, configuration validation and launch. The
[W04 fixtures](../../../../web/README.md#inputs) already model the template,
explicit replacement, discovery and diagnostics.

## Goals / Non-Goals

Implement the [editor](specs/web-configuration-editor/spec.md) in the
current setup flow with one active configuration and one explicit check.
Keep existing inspection and session semantics. Avoid a new route, store,
dependency, configuration parser or parallel definition of allowed gates.
W07c owns selection overrides and the final settings review. W08 owns run
creation and recovery.

## Decisions

### D1. Extend the inspected project in place

Add a configuration panel in [setup](../../../../web/src/setup/Assessment.tsx)
when inspection succeeds, including when there are no eligible targets.
Keep the URL, ref, resolved SHA and configuration availability visible.
Keep the configuration controls outside the inspection form. Selecting a
target, opening the panel and editing do not request validation.

Default to the repository option only when available. Describe the root
`.gateproof.yaml` and use only `{ source: "repository" }`. Inspection
returns a presence flag. Fetching the file for editing would expose private
configuration and gate arguments. When absent, explain the missing source
and open an empty explicit editor. Never fill it from repository data.

Keep a single explicit text buffer for the inspected project. Switching
to the repository source excludes that buffer from the request and hides
it without losing work. Switching back restores the buffer. A file or
template replaces the full buffer only on successful load. Clearly label
the replacement action and confirm before overwriting existing text.
Cancel keeps the draft intact. No defaults, merge, autosave or editor
history outside the control.

### D2. Preserve text and limit local work

Use a labeled multiline plain-text control with spellcheck, autocorrection
and autocomplete off. Avoid a syntax engine and YAML serialization. Keep
Enter for new lines and Tab for focus movement. Omit field names, prevent
native submission and leave file inputs empty after consuming a choice.
Never send a filename or read any file without a deliberate choice.
Explain that explicit YAML goes to the same-origin server on validation
and advise users to omit secrets.

Apply the [1 MiB document limit](../../../../docs/developer/architecture.md#configuration-v1)
in bytes. Check file size before reading and use strict UTF-8 decoding
that preserves any BOM. Reject malformed encoding, unreadable files,
blank text and oversized documents with safe correction messages.
Check editor and template size using UTF-8 bytes, including multi-byte
characters. Never truncate a value into a different valid document.
Do not rely on filename extensions or MIME type for validation.

Keep imported text separately from the textarea's normalized display
value until the first actual edit. Preserve original line endings and
final newline for an unchanged upload or template. After an edit use the
full editor value, including any indentation and final newline, with the
browser's LF normalization. Use whitespace checks only to detect blank
input. The [mock](../../../../web/mock/http.ts) caps the *entire JSON body*
at 1 MiB including escaped text and setup metadata. Even a permitted
document can therefore trigger BAD_REQUEST. Handle that as a rejected
request. Avoid encoding a mock envelope limit in production.

### D3. Delegate validation to W03

Use the [existing client](../../../../web/src/shared/api/client.ts) with the
setup transport and fixed session from inspection. On explicit template
request call `template()` for the server's command-free version 1 starter.
On explicit validation call `validate()` once with the following fields.

| Field | Value |
| --- | --- |
| `url`, `revision` | Inspected URL and full resolved SHA. Omit the ref. |
| `config` | Repository reference or `{ source: "explicit", yaml }` with the complete active text. |
| `target_id` | Include only the current explicit choice. Allow clearing it for discovery. |

Omit `selection`. W03 and the service own schema validation, selection
rules, policy, effective settings and readiness. No client command
execution, parsing or scoring. Avoid validation on keystrokes or automatic
retries. Each ready review can consume a limited server binding. A
schema-valid `Review` can represent discovery, including a template
without gates, with no prospective ID. Discard any `assessment_id` in
W07b. Retain only the facts needed for candidate display and status.
Do not call catalog, launch, status, reports or events from this step.

### D4. Keep target selection explicit

Lift the chosen identity into local setup state shared by the target
list and editor. Reuse the W07a radio group and expose a clear-choice
action. Until validation use inspection candidates. On a consistent
response show the returned candidates for this configuration, including
an empty list. Preserve order and compare IDs across the whole list
before testing exact language membership in the inspected capabilities.
Continue to show unavailable reasons. Avoid hardcoded language IDs.

Without a choice, validation is discovery. Even if the service resolves
one target, leave the radio group unselected. With a choice, require
the returned `target_id` to equal the submitted ID and match a unique,
supported candidate with the same language and path. A conflicting
response cannot confirm the document for that target. Clear the
incompatible choice, explain the problem and allow fresh discovery.
Do the same for an impossible server-resolved identity during discovery.
On AMBIGUOUS_TARGET explain how to clear the draft choice and revalidate
without it. The W04 file can narrow a two-target inspection to `api`.

Changing target clears feedback and invalidates pending work while
keeping the current text and candidate list. Changing document or source
invalidates configuration-specific candidates. Restore the inspection
list, retaining the user's choice only if its full identity remains unique
and supported. Show a reset when the choice is lost. No silent fallback.

### D5. Tie asynchronous work to inspection and access

Extend [inspection lifecycle](../../../../web/src/setup/useInspection.ts)
locally. Track one active editor operation and invalidate it synchronously
before a replacement, edit, source or target change, new inspection or
unmount. Announce loading and suppress duplicate operations. A pending
file read or template must finish or be superseded before validation.
Cancel network requests and abort file reads when possible. Check
operation identity, current route and session deadline before dispatch
and after every await, including error paths. A stale completion cannot
write into an edited draft even if the earlier text was restored.

Use the current setup hash path and search, preserving the nested skip
anchor. Guard transitions to Home, Demo Report and other routes before
React unmounts. Drop configuration and file references with the W07a
draft on Git input edits, reinspection, departure, page hide and history
restoration. Keep a single fixed session deadline across retries. Recheck
on visibility changes. After checking operation identity, treat current
`ApiFailure.status === 401` as loss of access before examining the body
code, including INVALID_RESPONSE. Expire the entire setup. No implicit
bootstrap, replay or shared session termination.

Use the W03 allowlist for [diagnostics](../../../../api/README.md#errors-before-streaming).
Translate explanations for safe codes, fields and reasons. Keep canonical
values literal. Display all supplied safe diagnostics with one-based line
and column independently when present. Never index the document for
excerpts. For missing diagnostics provide guidance by error code. Use a
generic failure for malformed or unrecognized responses and transport
errors. Keep recoverable errors distinct from service unavailability.
Preserve the project and text for correction. STALE_SETUP instead clears
the obsolete inspection and dependent draft, retaining the URL and ref
for explicit reinspection. Never surface exceptions, bodies or input in
errors, logs, storage, addresses or history.

### D6. Use the existing design system and Preview

Use W02 panels, buttons, theme tokens, native labeled controls, grouped
source choices and translated live status. Associate errors with controls,
keep focus visible and wrap long values with soft visual line breaks.
Preserve keyboard focus and technical values on preference changes.
Maintain 4.5:1 text and 3:1 control and focus contrast.

Extend [Preview cases](../../../../web/preview/cases.ts) and the existing
[setup transport](../../../../web/preview/setup.ts) in the implementation
PR. Reuse the product editor, selection logic and client. Keep all
synthetic inputs, instructions and variants in `web/preview/`. Supply
controlled read-only text, predefined replacements and synthetic file
read outcomes through the setup input boundary. Allow reviewers to
exercise editing transitions with fixed examples. No actual file picker,
drop, paste or free-form input in public Preview. Test real editing and
local file selection in the application with synthetic data.

Support only known W03 operations and exact fixture inputs with
contract-checked replies. Include held loading, expiry and failure
cases without network fallback. Simulate no commands. Preserve existing
case links and static-only operation. No new production activation path,
worker, mock import, deployment changes or Preview requirement delta.

## Risks / Trade-offs

- The W04 fixture accepts exact inputs. Document the trailing newline,
  limited examples and service-side validation boundary. Only integration
  with the real backend can establish live acceptance.
- Coordinate shared edits to App, UI, i18n, Preview registry, e2e and
  README with the lead. Keep Track A routes, reports, transport and
  examples intact and check both tracks together. Coordinate local
  browser ports. Use independent review to check stale work and privacy.

## Delivery and rollback

After planning approval and merge, deliver editor, tests, documentation
and Preview examples together. Check automatic Pages publication after
implementation merge. Reverting that PR restores W07a without migration
or contract changes.
