## Why

Phase 4C change 11 connects the completed Web flow to the trusted
backend. MVP §§5, 8, 10, 16–19, 21, 23 and 25 require real assessments
and recovery from a browser against a separate native runner.

## What Changes

Serve built production assets with the API on one trusted origin. Exercise
real public and approved private Git projects through setup, launch,
progress, recovery, cancellation and cleanup. Fix integration defects
within these boundaries and document a source launch.

## Capabilities

### Modified Capabilities

- `web-frontend` gains trusted single-origin serving.
- `web-assessment-execution` requires live end-to-end verification.

## Impact

W06, W08 and 10 are archived. Phase 4C coordinates the Web client, Go
entrypoint, API and browser tests. Backend retains API semantics, source
authorization and process ownership. Phase 2 owns evaluation, reporting
and CLI. No changes to CLI presentation, scoring, release, deployment,
untrusted execution or public access. Detailed report acceptance is 12.
