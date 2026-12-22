# Design

## Context

See [the proposal](proposal.md) for the failure. Cookies share a host across ports. Both paths match API requests, and the Cookie header omits the original paths. The current mock removes server state on DELETE but leaves its browser cookie behind.

## Goals / Non-Goals

Keep both grants independently usable in a trusted loopback profile. Preserve the existing same-origin client, language-independent target discovery and production validation. Separate names cannot prevent the browser from sending both cookies to the same host.

## Decisions

1. **Separate names at the mock HTTP boundary.** Use one mock name for exact lookup, creation and successful revocation in `web/mock/http.ts`. On DELETE dispose of the mock state and send an empty value with Max-Age=0 and matching path and attributes. Keep the existing transport rules. A shared path would overwrite the other cookie. Different ports alone cannot isolate cookies. The development name is the only intentional exception to the OpenAPI cookie scheme. Keep the real scheme and generated client unchanged.
2. **Preserve strict real lookup.** A protected request with duplicate real names must fail in either order. Choosing the first or last value could accept ambiguous credentials. Verify this with a live synthetic grant and an invalid value in a backend test. Keep explicit bootstrap behavior unchanged.
3. **Use conditional guidance in the existing message.** Suggest a separate browser profile if retrying fails. This works even after reload without storing an attempt counter or the URL. Keep the current access-loss cleanup and stale-response guards. Reserve legacy cookie details for documentation because the UI cannot identify the cause of a 401.
4. **Exercise both servers together.** Extend the opt-in Playwright live suite with a separate loopback mock on the same host. Keep both running to distinguish lost state on restart from cookie replacement. Use one browser context, inspect the synthetic sample then the approved GateProof repository, verify the root Go target and read protected endpoints on return before any bootstrap. Check both revocation directions independently. Keep ordinary Web CI offline and the mock out of production.

## Risks / Trade-offs

- Shared host credentials can reach both servers. Use trusted loopback services only and exclude Cookie and Set-Cookie values from logs, traces and review evidence.
- A successful new bootstrap can hide lost access. Require protected reads before renewal and check cookie names, paths and flags without publishing values.

## Migration Plan

Restart the updated mock and inspect again. Older mock grants are disposable. If access repeatedly fails after using the old mock, try a separate profile or remove only `gateproof_session` on `127.0.0.1` with path `/api/v1`. Preserve the root cookie and unrelated site data. Neither server should guess which legacy cookie to delete. Rolling back the mock restores the collision risk, so use separate profiles with older builds.
