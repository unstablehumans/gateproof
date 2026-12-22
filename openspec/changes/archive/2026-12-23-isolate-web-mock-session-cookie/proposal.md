# Proposal

## Why

[Issue #168](https://github.com/unstablehumans/gateproof/issues/168) shows how a local mock cookie can block repository inspection on gpweb across ports on the same host. Retrying replaces only the root cookie, so the browser keeps sending two credentials with the same name.

## What Changes

- Give the development mock its own cookie throughout creation, lookup and revocation. Keep real session validation strict.
- Verify switching from mock to gpweb and back in one browser profile without clearing site data or launching an assessment.
- Give users an EN/RU recovery option if setup repeatedly loses access. Explain targeted recovery for legacy mock cookies in Web Quick Start, Troubleshooting and the local mock README.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `web-mock-api` — isolate mock cookie operations from gpweb on the same host.
- `web-project-setup` — provide localized guidance for recurring access loss during inspection.

## Impact

This Phase 4C Web Integration fix follows archived W03, W04, W07a, 10, 11 and 12 and supports MVP §§16–18, 21 and 23. Frontend owns the mock, setup copy and browser tests. Coordinate the regression test with Backend, which owns session validation, and guide edits with Track D. The shared Frontend/Backend OpenAPI contract stays unchanged.

No production cookie changes, automated legacy cleanup, automatic retries, new dependencies or changes to assessment execution are in scope.
