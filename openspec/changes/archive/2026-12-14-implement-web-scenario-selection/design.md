# Design

## Context

[W07a](../../../specs/web-project-setup/spec.md) owns inspection and the
session deadline. [W07b](../../../specs/web-configuration-editor/spec.md)
validates one source and reconciles target candidates. Today
[useConfiguration](../../../../web/src/setup/useConfiguration.ts) keeps
the candidates and a status string and discards the rest of the response.
The [v1 client](../../../../web/src/shared/api/client.ts) already exposes
`catalog()` and `validate(Setup)`. The [review contract](../../../../api/README.md#reviewed-launch)
allows discovery and binds a prospective ID to the exact reviewed input.

## Goals / Non-Goals

Extend the existing form with [selection and review](specs/web-scenario-selection/spec.md)
and [one validation action](specs/web-configuration-editor/spec.md).
Keep the server authoritative for configuration, selection, limits and
target resolution. Avoid a second form, a YAML parser, new dependencies
or another API. W08 owns acknowledgment and all execution interactions.

## Decisions

### D1. Load a catalog on demand

In [Configuration](../../../../web/src/setup/Configuration.tsx) expose
a scenario section after inspection, independent of validation and target
choice. A labeled action reads the catalog once through `setupApi(signal)`.
Avoid prefetch on inspection or validation. This keeps discovery usable
during catalog outages and lets users override a rejected YAML selection
without first getting a successful review. A user who accepts the file's
settings can validate and see effective values without opening the catalog.

Render the version, profiles and scenarios grouped by category in service
order. Use the existing `Wire` types and runtime schema checks. Also reject
empty profile, category or scenario arrays, repeated profiles, categories
or scenario IDs and unlisted scenario categories. Never deduplicate
conflicting entries by guessing. Allow a manual retry on failure. Keep
technical fields literal. Show description and applicability in the active
locale and optional status explicitly. Keep longer details in keyboard
accessible disclosures. Language IDs describe implementations. Only the
engine can determine actual applicability.

### D2. Separate inheritance from an explicit profile

Use a labeled group with a configuration option selected initially and
one option per advertised profile. Show an override's active state near
validation, including when details are collapsed. Keep the existing
validation control reachable directly from the editor when the catalog
is closed. In override mode, give each category and ID independent
include and exclude controls. Their accessible names identify the action,
kind and exact value. Provide a clear way to restore inheritance.

| User choice | Selection in the request |
| --- | --- |
| Use configuration | Omit the field, including after reset |
| Choose `standard` or `extended` | Send the profile even with no filters |
| Choose `custom` | Require an included ID or category before sending |
| Change profile | Keep active filters and recheck the custom constraint |

Keep the draft separate from `Wire["Selection"]` because incomplete custom
input is editable. Build that type at submission in a small pure helper
in `web/src/setup/selectionDraft.ts`. Emit each selected value once per list
in catalog order. Omit empty arrays and empty filter objects. A category
and one of its members can both appear. Preserve overlaps between include
and exclude. Explain [profile and filter semantics](../../../../docs/developer/architecture.md#configuration-v1)
next to the controls. Avoid a local preview count or expansion into IDs.
The service applies the profile, restricts it by the union of inclusions
when supplied and subtracts exclusions. Only the response gives the
effective list.

### D3. Validate once and review the response

Extend the existing validation action. Build one `Wire["Setup"]` with
the inspected URL, full SHA, active source, optional chosen target and
optional override. Never send the ref, inactive document or catalog version
in this request. Preserve W07b's document checks and exact unedited upload
text, including CRLF. Avoid validation on edits or an extra request for
review. Each successful review can consume a limited session binding.

Use the existing target reconciliation first. Render a read-only summary
in `web/src/setup/Review.tsx` from the submitted revision and source,
confirmed target and `Wire["Review"]`. Show the returned profile, both
filter groups, catalog version, selected IDs with count, gate names and
effective limits. Keep order. Show empty lists explicitly. Format timeout
losslessly, e.g. `10500000000` ns as 10.5 seconds with the exact ns value
available. Label output in bytes per gate. Never substitute capabilities
ceilings or infer whether a cap was applied.

| Response for the current request | Presentation and retained state |
| --- | --- |
| No explicit target requested | Discovery with candidates and effective facts. Ask for a choice and new validation even if the server returned a target and UUID. Discard that UUID. |
| Chosen target absent, ambiguous, unsupported or changed in ID, path or language | Follow W07b mismatch recovery. Clear the incompatible choice, withhold review and allow discovery. |
| Confirmed target but no gates, scenarios or prospective ID | Show available facts, identify missing settings or incomplete review and offer correction. Keep no binding. |
| Confirmed target with gates, scenarios and prospective ID | Show reviewed settings. Retain the exact submitted setup, returned catalog version and prospective ID together in memory only for future W08 use. |

Keep validation distinct from readiness or execution. Never display the
UUID or create a run link. Reconstructing the request from the summary
could turn inherited settings into an override or change filter order.

### D4. Reject conflicting data without guessing

For an explicit override, require the returned selection to match the
requested profile and the four sets of category and ID filters. Compare
include and exclude independently, treating missing lists as empty and
ignoring order. Keep the original request intact. For inheritance, use
the service's selection directly. Reject conflicting overrides, duplicate
effective scenario IDs or repeated gate names as invalid responses.
Keep the draft for correction or retry and retain no review or binding.

When both responses are available, compare versions and check all returned
profile, filter and scenario references against the loaded catalog. Check
in both orders. Do not recompute the expected results or infer profile
membership from language or severity.

On a catalog conflict, discard the review and binding. Mark the catalog
obsolete and block submission of its choices. Explain the issue and offer
an explicit reload. If an override exists, label the action to make clear
that a successful reload will clear it. Until success keep it visibly
unusable, even after a failed reload. Allow the user to explicitly restore
inheritance independently. After reload, require fresh choices and
validation. Never silently remap identifiers, resubmit or fall back.
A server `STALE_SETUP` instead requires a new inspection.

### D5. Use the existing operation and session boundaries

Keep state inside the inspected project. Extend the single pending
operation in `useConfiguration` to cover catalog reads. Guard duplicate
actions and allow draft edits to cancel pending work. Check operation
identity, active route and fixed deadline before committing any response
or error. Keep catalog feedback distinct from configuration diagnostics.

| Event | Effect |
| --- | --- |
| Target, source, document or selection edit | Cancel obsolete work and clear validation feedback, review and binding. Retain the loaded catalog and visible override across target and document changes. Preserve W07b candidate reset rules. |
| File or template import | Preserve the draft on cancellation or failure. A successful replacement counts as a document edit. |
| New validation | Drop the old review and binding before local checks. Retain draft and safe diagnostics for correction on rejection. |
| URL or ref edit, reinspection, departure, page hide or history restoration | Drop the entire inspected project including the catalog and any override. |
| Current HTTP 401 or deadline | Clear the entire setup through W07a, including Git fields. No implicit session or retry. |

Reuse [setup transport](../../../../web/src/setup/useInspection.ts) for
401 handling before body parsing. Ignore superseded failures, including
late 401s. Reuse W07b safe diagnostics and explain `INVALID_SELECTION` in
terms of the active source or override. Render supplied strings as text
and use fixed translation keys. Keep user input, returned data and IDs
out of addresses, history, persistence and logs. No credential fields,
repository YAML retrieval, command details or error excerpts.

### D6. Verify in the product

Use W02 panels, buttons, theme tokens, native labeled controls, visible
focus, live feedback and linked errors. Keep the focused control stable
through preference changes. Test wrapping, 4.5:1 text and 3:1 control
and focus contrast. Follow the [Web checks](../../../../web/README.md#verification)
and [loopback walkthrough](../../../../web/README.md#local-mock-api).
Inspect actual screenshots and include representative evidence in the
implementation PR. Keep all synthetic variations in tests and the existing
mock environment. No Preview site or deployment.

## Risks / Trade-offs

- The W04 sample has only REL-001 and REL-002, both standard. Use it for
  real HTTP flows, including excluding REL to get INVALID_SELECTION.
  Use schema-checked test responses for optional scenarios, multiple
  categories, mismatches, races and failures. Avoid changing W04 to
  imitate the evolving Phase 2 catalog.
- A valid discovery response can carry an ID. Test the exact target and
  retained input boundary independently from the visible success message.
- The mock cannot prove live policy or engine behavior. Integration with
  the backend remains a later milestone.

## Delivery and rollback

After planning approval and merge, deliver setup, translations, tests and
walkthrough together in a separate Web PR. Reverting that PR restores
W07b without data migration or API changes. Archive only with explicit
user approval.
