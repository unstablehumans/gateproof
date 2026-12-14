# Proposal

## Why

Online Assessment ends at configuration review. Today a reviewer needs
the developer console to launch the mock assessment, follow progress and
reach the protected report. W08 connects these steps inside the Web UI.

## What Changes

- Warn about native execution, require acknowledgment for the current
  review and submit the exact reviewed inputs on a separate action.
- Recover a lost response by the same ID. Explain refusals and prevent
  duplicate launches, including across reloads.
- Show live progress, separate baseline results, bounded masked logs and
  cancellation. Recover from stream interruptions and refresh within the
  fixed session lifetime. Clear protected data on access loss.
- Offer the existing Report view for retained results, including partial
  reports. Verify the product and update the loopback walkthrough in EN/RU.

## Capabilities

### New Capabilities

- `web-assessment-execution` — launch, observe, recover and cancel one
  reviewed assessment and open its report.

### Modified Capabilities

- `web-configuration-editor` — scope the restriction on sending setup
  to validation so a separate launch can submit the same reviewed input.
- `web-scenario-selection` — keep review passive and the prospective ID
  private until the user explicitly launches the confirmed review.

## Impact

- [Phase 4A integration](../../../../docs/product/implementation-roadmap.md#integration)
  follows archived W05c (#48) and W07c (#66). W06 is also archived.
  The planning PR contains only OpenSpec artifacts. Implementation needs
  approval and merge of this plan first and a separate PR.
- [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md)
  §§2, 8–11, 13, 16–18, 21, 23 and 25 cover execution, shared results,
  trusted environments, privacy, accessibility and verification.
- W08 owns the setup handoff, execution UI, its routes and messages,
  related Web tests and walkthrough. Coordinate shared edits with the Web
  lead. Reuse shared controls, the v1 client, W04 mock and Report.
  Phase 4A owns `api/` until Phase 4B. Phase 2 owns the report model.

## Non-Goals

No changes to approved requirements, Phase 2, Go, Core, dependencies,
API schemas, generated client, mock behavior, evaluation or report semantics.
No real Git or command execution, backend, persistent history, new top-level
section, deployment or hosted preview. Changes 10–12 own server enforcement
and verification with live assessments. W08 uses synthetic inputs only.
