## Why

Phase 4C change 12 closes the roadmap by verifying the shared report in
a real browser (MVP §§11–13, 16–18, 21, 23 and 25). Change 11 is archived.
The Web overview still treats a root path as missing and omits schema 2
project and execution context.

## What Changes

Show the safe effective context and cleanup failures in real reports.
Prove evidence attribution, filters, full JSON export, compatibility with
offline CLI reading, recovery and loss of access against the live service.
Correct integration defects within this flow.

## Capabilities

### Modified Capabilities

- `web-report-overview` presents supplied schema 2 facts and root identity.
- `web-evidence-details` verifies live analysis, export and session expiry.

## Impact

Web owns presentation and browser tests. Phase 2 owns the shared document
and CLI. Backend owns session enforcement, OpenAPI and temporary storage.
Reuse these contracts and the trusted change 11 harness. No change to
evaluation, thresholds, CLI presentation, schema versions, persistence,
deployment, release or the post-MVP scope.
