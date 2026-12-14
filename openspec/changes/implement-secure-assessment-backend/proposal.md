# Why

W08 can follow a simulated run. Phase 4B change 10 must let an authorized
browser submit reviewed work to the real engine without giving the Web
process permission to run project commands. MVP v1.1 §§2, 4–5, 8–13,
16–19, 21, 23 and 25 require this boundary.

## What Changes

- Implement API v1, session ownership, read-only discovery, review,
  bounded scheduling, runner supervision, recoverable progress and
  short-lived shared reports.
- Authorize exact public and private Git sources and gate commands.
- Reconcile OpenAPI, examples and typed consumers with schema 2 from 07.
  Keep compatibility with existing Web fixtures.

## Capabilities

### New Capabilities

- `assessment-backend` implements the trusted service and runner lifecycle.

### Modified Capabilities

- `project-sources` adds explicit read-only server authorization.
- `web-api-contracts` adds shared schema 2 exchanges.

## Impact

07 and W03 are archived, as are W06 and W08. Phase 4B owns the service
and coordinates the contract and client together with Web. Phase 2 owns
the report model, engine and CLI. Reuse the model unchanged, expose
shared preparation and safe progress facts as needed, and keep CLI
presentation independent. No change to the CLI polish work, requirements,
release or deployment. SPA serving and live browser acceptance belong to
11 and 12. Public execution, user OAuth, persistent history, sandboxing,
additional languages and new scoring remain out of scope.
