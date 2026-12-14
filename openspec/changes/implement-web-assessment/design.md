## Boundary

Use an optional operator-supplied absolute assets directory in gpweb.
Without it the existing API works independently. Load bounded regular
production files at startup from the built Web tree, only index.html
and the generated JS and CSS under assets. Reject links, unexpected
files and invalid roots. Never serve a directory listing, arbitrary
filesystem paths, fallback HTML for the API, or a development server.
Require the configured authority for the shell as well as API calls.
Keep same-origin cookie, mutation, no-store and event protections.
The SPA already uses hash routes. The CLI and standalone Web checks
retain separate builds. Embedding the bundle into Go would couple them.

## Live verification

Use the production build and actual API, CLI-independent engine and
separate supervised processes. Add a dedicated integration command
alongside standalone Web CI. Use explicit opt-in for connected Git
access. Exercise the normal public HTTPS path on a reviewed immutable
GateProof revision. For private access, provision a disposable real Git
repository with a synthetic read-only account on a controlled TLS Git
upload-pack endpoint. Prove unauthenticated denial and authorized
capture. Route only the fixture Git connection through test code compiled
separately, pinned to that endpoint with TLS verification. No operator
input or shipped artifact may relax production SSRF checks. No browser
interception or synthetic assessment responses in the live suite.
Keep credentials, helper tools, VCS hooks and ambient Git settings out of
the assessed tree and native commands. Use a disposable workspace and
stop all test services. Keep mock tests for deterministic edge cases.

Inspect execution with Playwright, EN/RU, both themes, 320 and 1280 CSS
pixels, keyboard, contrast and axe. Exercise real events and authoritative
REST recovery by ID. Verify an accepted request is never resubmitted on
refresh, cancellation waits for actual termination, revocation prevents
recovery and temporary sources disappear. Correct observed mismatches
in setup or tracking without changing business rules. Retain safe
representative screenshots. Report detail and export checks follow in 12.
