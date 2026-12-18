# Design

## Context

See [proposal](proposal.md). T01 shares `engine.Eligible` between preparation
and review, but preparation selects by ID, review searches its own slice and
`BindGates` looks up declarations by ID alone. Web admission compares the source,
Setup and public Review digests. The latter exposes gate names only. The runner
checks source.Binding and sends Job.Target to the engine as an ID. These boundaries
must agree even when a selected directory never appears in the list.

## Goals / Non-Goals

Resolve once per captured preparation, using the same pure selection rules on
each side of the process boundary. Keep language details, presentation and
authorization separate. No extra preview capture, new discovery walk, report
version, persistence or trust grant.

## Decisions

### Resolve policy after document selection

In internal/config retain a presence-aware boolean through parsing and Effective.
Require a YAML boolean node and reject null, strings, numbers, duplicate and
unknown keys. Parse target_gates through the existing list and gate parsers.
Validate adapters and criteria on all groups with original field locations.
Check names on repository plus common, then that base plus each individual
declaration. Require a nonempty bound set only for a selected execution.

| Effective targets | Omitted | True | False | Eligible list |
| --- | --- | --- | --- | --- |
| Missing or empty | allow | allow | deny | discovered |
| Nonempty | deny | allow | deny | declared |

Compute once from the active document. A plain zero value loses the discovery
default. Explicit files replace the whole document, including source filters.
Keep origin ceilings, registry validation and selection overrides intact.

### Resolve a selector independently of its result

Pass a mutually exclusive ID/path choice through app.ScanOptions, engine,
backend and Job. Preserve absence for implicit CLI selection or discovery-only
Web validation. Reject explicitly empty values at the boundary. Share a
tool-free resolver returning eligible candidates, permission and, when selected,
a target, its optional matched declaration and owning context.

1. Reuse scoped detection and T01 binding for **all** declarations. Compare
   canonical relative paths byte-for-byte, mapping only the internal empty
   root to dot. Validate raw input with domain.ValidPath before any cleaning.
   Require exact component spelling, real directories and no links.
2. Keep ID lookup and implicit cardinality unchanged. For paths check the
   eligible list first. One match returns that same binding even when restricted.
   More than one fails with advice to select an ID. Never resolve a denied miss.
3. For an allowed miss, group discovered projects by language. Consider each
   exact discovered root or, absent that, the language's optional DirectoryResolver
   for a possible ancestor. Count claims across languages, including exact-only
   modules. Require exactly one. Distinguish an explicit no-claim result from
   cancellation, I/O errors, invalid boundaries and uncovered manifests, which
   abort resolution. Refine Go's current errNoOwner cases accordingly. Preserve
   T01 exclusions, nearest manifest checks, source coverage and owner containment.
   Never fall back to another language on uncertainty or read outside capture.
4. Clone facts and preserve the T01 owner accessor. Ask the language for
   optional relative manifest context (Go joins the owner with go.mod).
   Keep project_root private to execution and preview. Preserve toolchain,
   dependencies, subtree compilation, evidence attribution and replay checks.
5. Assign every unlisted selection `custom:<language>:<path>` using canonical
   dot for root. Colons are excluded from both components. This reversible
   encoding avoids hash truncation and order-dependent suffixes. Compare
   against all declared and discovered IDs and fail on equality. Reserve no
   prefix in existing YAML. Thus an unlisted discovered Go module uses its
   facts but receives custom:go:tools/tool2, distinct from go:tools/tool2.
   Generated IDs never become implicit or ID candidates.

### Bind gates and preview together

Clone repository gates, then common gates and then only the matched
declaration's gates. Carry declaration provenance from resolution to avoid
an ID-only join. Join each target scope once to the selected directory.
Validate every bound component, adapter and output limit. Preserve arguments
including ./..., gate order, baseline failure semantics and independent
scenario inputs. Keep relative working directories in existing report fields.
No gate confines what its command can read.

Use the same bound value for authorization and preview before PrepareToolchain.
Pass a read-only projection to the CLI through the native preparation boundary.
Keep scan authorization limited to bound commands, update whole-document
helpers separately. Reject conflicting flags by presence before acquisition.
Keep remote trust and warning behavior. Render localized single-line context
to stderr including JSON runs, without arguments or host paths. Map selector
errors to configuration exit 2 without masking cancellation or storage errors.
A positional service directory still changes the source root.

### Negotiate v1 review explicitly

Review is closed to extra properties. Extend Setup and the separately defined
launch setup in api/openapi.yaml with optional literal `target_preview: true`.
Omission retains the original response shape, including ID launches. The new
UI always opts in, even for discovery. A path requires opt-in. Accept neither
selector for validation only, exactly one for launch. Use presence-aware
decoding plus existing strict duplicate, null and unknown-field rejection.
A client can request detail but cannot set permission or the resolved plan.

Extended Review adds boolean allow_custom_targets. Only a selected review adds
target_preview as a closed object with target (existing Target), project_root,
optional manifest and gates (ordered objects with name and directory). Use
relative paths with dot for root. Keep target_id equal to target.id and
gate_names in lockstep. Do not append custom targets to targets. Keep
assessment_id conditional on readiness. Validate conditional shapes in the
generated runtime validator and check request/response consistency in the UI.

Use BAD_REQUEST for malformed selectors. Use 422 AMBIGUOUS_TARGET with
target_path and FORBIDDEN for restricted misses, DUPLICATE for ambiguity or
collision, UNKNOWN for unavailable and INVALID for invalid syntax. Preserve
INVALID_CONFIG for scope, hidden boundary and gate failures, existing policy
denials for sources and commands, and STALE_SETUP for changed valid launches.
Never echo rejected paths. Keep the legacy error vocabulary for legacy requests.

### Bind review through runner

Retain the session, exact Setup digest (including selector kind and opt-in),
source.Binding, public Review digest, catalog and deadline. Also store a
private SHA-256 digest of a deterministic typed execution record. Include
source binding, original selector, permission, matched declaration identity,
resolved target and owner facts, manifest, complete ordered gate definitions
with bound directories and criteria, approved program paths and arguments,
effective selection, ordered scenario IDs, catalog version, limits and
concurrency. Use explicit serializable fields, stable map ordering and
consistent empty values. Fail on encoding errors. Never expose this record.

At launch reserve as today, recapture the pinned SHA under the same budgets,
resolve and authorize again, and compare both public and private bindings
before admission. Preserve denial precedence, identical retries, expiry and
cleanup. A timed-out reservation cannot dispatch a job. Pass the original
selector and expected private digest with the existing trusted Job envelope.
In cmd/gpweb verify the snapshot binding, reuse the handed-off snapshot and
effective document, resolve again through engine preparation, match commands
against the handed-off approval and recompute the record before native work.
Reject missing or different bindings. Comparing gate names alone misses scope
and argument changes. Never trust a client-supplied digest or fetch in the child.

### Keep the Web choice current

Inspection remains provisional. Use explicit validation without a choice to
refresh candidates and permission. Preserve eligible list choices under the
existing identity checks. In useConfiguration separate draft path from ID and
from reviewed identity. Offer manual entry only for current permission.
Invalidate permission and clear path on document edits, replacement, source
or revision change. Invalidate preview, prospective ID and acknowledgment on
every reviewed input change or new validation. Ignore stale completions by
request generation, including edits that return to the same text.

Update reviewedSetup and launch serialization to use the original selector.
Check supported language, submitted path, eligible exact identity or authorized
unlisted identity, gate order and safe relative context. Block conflicting
responses. Allow clearing the choice and revalidating without losing YAML.
Keep preview text escaped and keyboard accessible. Use localized recovery
and deterministic mock fixtures without duplicating resolution in the SPA.

## Risks / Trade-offs

- Custom IDs can be long. Wrap them in Web and preserve complete values in reports.
- Narrow includes can hide boundaries. Explain recovery through explicit source
  changes and retain mandatory filters and storage limits.
- Permission is document policy. Replacement may change it. Server source and
  command policy, credentials isolation and trusted native execution still apply.

## Migration Plan

Deploy backend and runner together before the matching SPA. Test old requests
against frozen v1 response schemas. A new UI against an old server must surface
failed validation and block launch. Roll back the SPA first, drain jobs and
remove new YAML keys and path flags before downgrading binaries. Existing
reports, ID configurations and source snapshots need no conversion.
