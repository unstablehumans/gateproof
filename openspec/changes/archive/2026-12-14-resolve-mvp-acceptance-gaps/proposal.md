## Why

Independent acceptance of archived change 12 uncovered omissions against
MVP §§5, 8–9, 11, 13, 16, 17–18, 23 and 25. Change 05 deferred input-only
SARIF within the MVP. Malformed tool output and nested command scopes can
distort evidence. Ambient handles, cache writes and malformed requests
also need regression coverage before sign-off.

## What Changes

Finish SARIF input at the existing adapter seam. Correct structured report
validation and location mapping. Close local execution and Web request
boundary gaps. Verify with synthetic fixtures and pinned tools. Harden
the native test harness and run lint with integration tags too.

## Capabilities

### Modified Capabilities

- `quality-gates` adds SARIF input and accurate diagnostic provenance.
- `native-execution` protects inherited descriptors and local originals.
- `assessment-backend` enforces operation body contracts before effects.
- `web-api-contracts` restores the existing schema 2 partial metric across the Web boundary. Web owns OpenAPI generation, reporting owns the unchanged JSON.

## Impact

MVP acceptance follow-up after phases 4B and 4C. The adapter track owns
normalization, the engine owns runtime target binding, native and CLI
own the source and process boundaries, backend owns Web admission. No
new checks run implicitly. No SARIF export, changes to scoring, CLI
rendering, contract versions, requirements, deployment or release.
