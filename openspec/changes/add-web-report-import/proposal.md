## Why

A reviewer with a saved GateProof JSON report should be able to use the
Web analysis tools after online access expires or without having run an
online assessment. Opening a local copy must keep the project data private.

## What Changes

- Add **Open JSON report** on Home. Within Online Assessment, let the
  reviewer choose or drop one file, inspect it, close it or open another.
- Accept saved CLI and Web reports in schemas 1 and 2, including JSON
  downloaded from standalone CLI and Web HTML reports. Validate the
  complete file locally and give actionable EN/RU errors without echoes.
- Reuse the Web Report overview, matrix, filters, scenario details,
  evidence, recommendations, language and themes. Preserve partial results,
  unavailable facts and recorded CLI threshold decisions.
- Keep the local copy in memory only while the view is open. Leave the
  public demo and all online authorization, expiry and export rules intact.

## Capabilities

### New Capabilities

- `web-report-import` covers local input, validation, privacy, recovery
  and presentation through the existing report views.

### Modified Capabilities

- `web-home` adds a direct entry to local import alongside the existing
  actions. The two primary destinations stay unchanged.

## Impact

This is a user-requested post-MVP follow-up on Web Reporting & Home.
[Requirements v1.3](/docs/product/gateproof-mvp-requirements.md)
§§11–14, 16–18, 21, 23 and 28 govern interpretation, privacy and
presentation. The saved copy is independent of the protected online
resource. No approved requirement or roadmap changes.

[Prerequisites](/docs/product/implementation-roadmap.md) 07, W05a–c,
W06 and 12 are archived, as are `parallelize-scenario-execution` and
`add-cli-html-report` ([#93](https://github.com/unstablehumans/gateproof/pull/93),
archived in #94) and `simplify-web-sessions` (#102). The active Core
change `share-dependency-cache-across-gates` owns separate contracts.

Web Reporting & Home owns the entry, route, import UI, translations,
report integration, Web tests and walkthrough. Coordinate shared shell
and presentation edits in planning review. Phase 2 owns the public
model, saved reader and packaged viewer. Web and Backend jointly own
API v1. Consume those contracts unchanged. Preserve independent builds
and verify viewer parity if shared presentation sources change.

## Non-goals

No HTML parsing, URL import, new export, report history, sharing, upload,
session recovery from a file, assessment execution or recalculation.
No changes to Core, Go behavior, API, mock protocol or deployment.
Implementation belongs in a separate PR after plan approval and merge.
