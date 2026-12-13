# Design

## Context

The [shell](../../../../web/src/app/App.tsx) currently renders the GateProof
heading and a verdict key at the root. The [Preview contract](../../../specs/web-ui-preview/spec.md)
relies on that key. The [assessment entry](../../../specs/web-project-setup/spec.md)
waits for explicit input. [ReportRoute](../../../../web/src/report/ReportRoute.tsx)
owns session reads, expiry, authorization and downloads. Its
[overview](../../../../web/src/report/Overview.tsx) currently requires an
expiry timestamp even when it renders a snapshot.

## Goals and non-goals

Make the first visit useful on a static host. Show how to interpret one
illustrative finding using the [existing report views](../../../specs/web-report-analysis/spec.md)
and [evidence interactions](../../../specs/web-evidence-details/spec.md).
Keep production assessment data private. No service, launch simulation,
new API operation, catalog browser, design system or runtime dependency
is needed.

## Decisions

### Home explains a question and offers two next steps

Extract Home from the shell into a focused product component. Preserve
the GateProof title and single main H1, existing verdict key, skip link
and preferences. Lead with the gap between a green check and knowing
which defects it catches. Provide two links in main with clear, distinct
names for opening the demo and entering assessment setup. A short ordered
explanation connects baseline, a clean copy per validated defect, each
configured gate and the resulting evidence. Reuse shared statuses and
panels to explain blocking, detection, misses and incomplete checks.

Use both local message bundles. Keep verdicts and IDs literal. Explain
that the gate contract defines blocking and that coverage is limited to
the scenarios in scope. Avoid assumptions about catalog size, language
support, tool capabilities and future Phase 2 work. Describe temporary
copies accurately. MVP execution is native in trusted environments.
Do not imply a sandbox or offer hosted execution.

Use the current content width, typography, spacing and theme tokens.
Allow actions and translated text to wrap. Style router links as links
with visible focus, without nesting buttons or adding landmarks for
primary navigation. Give the assessment action a distinct accessible
name so the existing primary link stays unambiguous in keyboard tests
and [deployment verification](../../../../web/e2e/verify.ts).

### A fixed route under Online Assessment

Add `paths.demo` to [paths](../../../../web/src/app/paths.ts) for
`#/assessment/demo`. This is a leaf alongside the protected
`#/assessment/:id/report`. It matches the existing section indicator
and report width. Keep both primary destinations and the existing
`#/assessment` entry. The latter remains empty until the user opens
setup. Keep the project's hash routing, focus on main after path changes,
skip target and Back, Forward and direct reload behavior.

The demo takes no ID. It ignores query values, storage payloads and
location state. An invalid path, including `#/assessment/demo/report`,
follows existing Home recovery. A valid ID always goes through
ReportRoute, even if it equals the example identifier. Never reserve a
magic ID, change the protected route or fall back to the demo on error.
An inline example on Home would place report controls outside the
Online Assessment section and complicate direct links.

### Fixed product content with explicit facts

Author one fictional, versioned report in the product source under
`web/src/`. Give it a distinct example identity, revision and target.
Use a typed [W03 report](../../../../web/src/shared/api/validate.ts) value
and validate the complete document with `matches("Report", ...)` in
automated tests before shipping. This closed, local input needs no
runtime loading state. Do not copy or import W04 data, API examples,
test fixtures, Preview cases, raw output, secrets or an actual assessment.

Use two illustrative scenarios from different categories, for example
REL-001 and QLT-001. Supply a successful baseline. Give REL-001 one
explicit detecting run with a uniquely attributed finding and a separate
timeout. Mark incomplete checks explicitly. Give QLT-001 a reliable
miss. Include both locales for each description and recommendation.
DETECTED plus QLT then exercises no matches. Supply the entire overview,
including counts, rates, category summaries, high and critical escapes
and completeness, as reviewed facts consistent with those scenarios.
These describe only the example. No formula, tool-specific evaluation,
catalog lookup or inference belongs in the browser.

The example is intentionally shipped as public content in both builds.
A mock transport would introduce synthetic API responses in production.
The [production guard](../../../../web/scripts/production.ts) must stay
intact. Use original product copy for the demo label and explanation,
distinct from the Preview notice and its reserved identifiers.

### Share presentation and isolate authority

Keep the existing protected Overview entry and its required deadline.
Extract shared presentation within the report feature so a separate
demo entry renders the same report body with a localized Demo Report
heading and visible explanation that no actual project was assessed.
Share state, completeness, scope, baseline, metrics, category and escape
views, [analysis](../../../../web/src/report/Analysis.tsx) and details.
Keep the demo identification visible in the report header through
filtering, expansion and preference changes. Pass a presentation label
to the shared details heading in the demo so readers deep in a narrow
page still see the distinction. Keep protected details unchanged.

Keep session time formatting, protected actions and live feedback in the
protected header. The public entry accepts only the fixed document and
has no expiry, callback or transport. An optional or fabricated deadline
on the existing view could conceal an access bug. Separate entry points
keep that distinction explicit without copying report components.

Mount each context independently. Route departure discards local filters
and details. Preserve W05c abort, page lifetime and active-route guards,
including the interval between a hash change and React commit. Returning
to a protected assessment requires fresh authorized reads. No demo data
enters report caches, setup, history state, application logs or storage.
Existing locale and theme preferences still apply.

### Preview and parallel ownership

Append one bilingual `demo` destination to the [case registry](../../../../web/preview/cases.ts)
using `paths.demo` without `id`, `report` or `setup`. The current
[controls](../../../../web/preview/main.tsx) can match static paths. Keep
the Home key, existing Home-to-Assessment arrow order, report IDs and
setup links. The demo remains distinct from the Preview notice and
simulated assessment states. Exercise filtering, empty matches, reset
and details through product controls in both builds. Extend the case
inventory, tests and bilingual walkthrough in the implementation PR.
No Preview requirement, publication change or separate PR is needed.

Track A owns the Home and demo code, shell route, presentation changes
and related tests. Reserve Home and demo message keys, the appended
Preview entry and focused browser coverage for A. Coordinate edits to
the shell, route map, shared tokens, message bundles, case inventory,
browser verification and README before implementation. Track B retains
the setup path, forms, configuration editor and setup Preview behavior.

## Risks and verification

- A public example could be mistaken for an assessment. Verify the
  label and explanation on direct links and after interactions in both
  languages, including the static production build without Preview.
- A shared rendering change could weaken session access. Exercise
  unauthorized IDs, delayed reads, late downloads and fresh authorized
  access across navigation. Retain the protected report test suite.
- A future report schema may invalidate the example. Validate it in CI
  and coordinate future contract changes with Phase 2 and the API owner.
- Build both artifacts in either order. Check production isolation,
  direct links, navigation and visual accessibility. Verify the actual
  Pages revision after merge. Synthetic checks leave live assessment
  acceptance to Phase 4C.
