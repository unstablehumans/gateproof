# Design

## Context

The [shell](../../../../web/src/app/App.tsx) opens an empty Online Assessment
at `#/assessment`. [W03](../../../../api/README.md#reviewed-launch) separates
inspection from configuration validation. The [local mock](../../../../web/mock/http.ts)
already supports bootstrap, capabilities and inspection. The static
[Preview](../../../../web/preview/main.tsx) currently injects report reads only.

## Goals / Non-Goals

Implement [project setup](specs/web-project-setup/spec.md) up to one
selected candidate for a pinned commit. Preserve both primary destinations,
report access and existing contracts. Avoid a wizard, application-wide
store, new route or dependencies. Configuration review can change the set
of eligible targets later. W07a cannot declare a setup ready for launch.

## Decisions

### D1. Keep setup local to Online Assessment

Retain the empty entry with a “Set up project” action. Opening it reveals
a compact form in the same section and focuses the URL field. No API is
needed until submission. Keep one main heading and reuse W02 panels,
buttons, technical labels, focus styles and theme tokens.

Use labeled controls for URL and optional ref with visible guidance about
approved repositories, server-managed read-only access and avoiding
credentials. Disable autocomplete and spellcheck. Prevent native submission
and omit field names from form serialization so a browser fallback cannot
put source values in the address. Validate the original URL with W03
`GitURL` and HTTPS URL parsing before bootstrap. Reject malformed input,
user information, queries and fragments. Omit a blank ref and send other
refs as entered. Avoid a second Git parser or host policy. The backend
owns authorization, destination checks, Git resolution and SSRF protection.

Associate translated validation messages with the fields and focus the first
invalid control. Use a live status for pending, result and error feedback.
Keep native labels and radio controls, wrap long paths and SHAs, and keep
selection visible without color. Use W02 contrast thresholds of 4.5:1 for
text and 3:1 for focus and control edges.

### D2. Bind discovery to the active session and request

Use [createApi](../../../../web/src/shared/api/client.ts) with a setup-specific
request transport injected at the shell. Production uses same-origin fetch
with an abort signal. Keep the existing report transport independent.
Sequence calls on explicit valid submission so a failure ends the attempt
before subsequent requests.

1. Bootstrap to create or resume access when setup has no live session.
   Capture its fixed expiry. Reject an invalid deadline and expire a past
   deadline immediately. Reuse an active session across inspections.
2. Read capabilities for the attempt. Preserve the advertised language
   IDs exactly, including unfamiliar values.
3. Inspect the captured source. Display only the latest valid response.
   Never call template, validation, catalog, launch, status or event APIs.

Allow source edits while pending. Suppress duplicate submissions. On any
edit or new attempt discard results and selection, invalidate the previous
attempt and abort outstanding work. Check request identity and expiry
before each subsequent call and state update, including rejection paths.
Cancellation alone cannot prevent an already resolved promise from
publishing stale data.

Keep the session deadline running across edits and failures. Recheck on
visibility changes and before using protected data. At expiry or access
loss, abort work, clear all inputs and derived state and explain the need to
start again explicitly. Never silently retry or end the shared session on
navigation. Clear the draft on unmount and synchronously on page hide,
including before browser cache restoration. Return to empty setup on
restoration. W08 owns recovery of actual assessments.

For capabilities and inspection, first confirm the failure belongs to the
current attempt and session. A late 401 cannot erase a newer draft. Check
`ApiFailure.status` before the error code. HTTP 401 means access loss even
when W03 reports `INVALID_RESPONSE` for malformed JSON, an unexpected
content type or an invalid error structure. Test through the real W03
client and keep the shared client and transport unchanged.

Use the client's safe codes and localized copy. Distinguish bad input,
policy denial, unsupported language, unavailable service and lost session.
Treat other malformed responses, unknown errors and transport failures as a
generic error. Preserve editable fields for correction on recoverable
failures. Never render raw diagnostics, exceptions, HTML or server markup.
Keep drafts and responses in memory only, outside logs and history.

### D3. Preserve the inspected identity

Display the complete `revision` separately from the requested ref and
show whether `.gateproof.yaml` exists without reading its contents.
Use the inspected URL, revision and chosen target ID as the local draft.
A future configuration step must recheck eligibility against validation.

List candidates in response order with exact ID, language and relative
path. Omit arbitrary metadata. Match language IDs against capabilities
without hardcoding Go. Use a labeled radio group with no initial choice,
including for a single candidate. An explicit choice keeps discovery
separate from any later automatic resolution by the server.

W03 permits an empty list and repeated target IDs. Count IDs across all
entries before considering language support. Disable every repeated ID
and unsupported language with a visible reason. Keep unrelated valid
targets usable. Explain an empty result separately. Use stable local
positions for UI identity and treat values as plain text, never as links,
markup, translation keys or element identifiers.

### D4. Extend the existing Preview in the implementation PR

Keep the existing empty case, report links and all report behavior.
Use the same project setup component and W03 client. Supply controlled
synthetic source values and an in-memory request transport from
`web/preview/` only. Let reviewers choose predefined examples there,
including invalid input, instead of asking for real repository data.
Render sample values in the real fields as read-only. Keep edit and
submission tests against the ordinary application as well.

Use stable bilingual cases on the assessment route. Distinguish examples
with fixed case keys in the Preview hash only. Keep real input, responses
and service URLs out of links. The Preview entry owns key parsing and
selection. Production has no case switch. Reset the mounted setup when
the case changes, support direct reload and history, and provide bilingual
steps to reach interactive states using the product controls.

Build examples from W04 synthetic inspections and capabilities with
contract-checked variants. Allow only local bootstrap, capabilities and
inspection for setup. Reject unexpected operations and sources without
a network fallback. Simulate loading until aborted and expiry through
a deterministic 401. Keep the existing CSP, static-only requests, no
cookies and preference-only storage. Ship no Preview or mock modules,
strings, controls or data in production.

## Risks and verification

- The W04 sample contains two targets. Use controlled tests for single,
  empty, duplicate and unsupported candidates and for out-of-order results.
  Verify both credential-free public and pre-authorized private examples.
- Track B owns setup integration and the setup portion of the Preview
  registry, selector and transport. Coordinate shared edits to App, EN/RU
  dictionaries, Preview checks and README with the lead. Preserve Track A
  cases and review the combined build before merging. Schedule Playwright
  runs with the lead because local ports are shared.
- Check keyboard focus, contrast and wrapping in the application and built
  Preview. Inspect actual Playwright screenshots and obtain independent
  agent review. Synthetic checks cannot establish real Git authorization
  or backend isolation.

## Delivery and rollback

After planning approval and merge, deliver one implementation PR with
tests, Preview coverage and contributor notes. Verify automatic Pages
publication on main. Reverting that PR restores the empty section without
a migration, API or workflow change.
