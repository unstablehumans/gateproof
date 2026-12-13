# Proposal

## Why

`gateproof scan` is unusable on most real-world Go repositories. Two hard failures share one root: internal Go operations (toolchain probe and mutation compilation) run with `GOTOOLCHAIN=local`, `GOPROXY=off` and a fresh empty private cache per invocation (a design decision of the archived `implement-native-execution` change):

- A repository whose `go.mod` requires a Go version newer than the host's installed binary fails the whole assessment at toolchain preparation (`engine: prepare toolchain: golang: local Go version is below the target requirement`). The failure is confusing in practice because an interactive `go` in the same directory silently auto-switches toolchains (`GOTOOLCHAIN=auto`), so the user's local Go *appears* sufficient.
- A repository with non-vendored module dependencies fails every scenario's mutation check, because `go test -c` cannot resolve missing modules offline (`GOPROXY=off`, empty module cache). All scenarios end in ERROR.

Product requirements §132 position offline operation as "offline when dependencies are available", not as a prohibition of network access; MVP requirements contain no network ban for native execution. The strict lockdown was a design-level choice that we now amend.

## What Changes

- Internal Go operations (version probe, mutation compilation) select the toolchain with `GOTOOLCHAIN=auto` instead of `local`: the go command resolves the target's declared requirement (and `toolchain` line) itself and downloads the matching official toolchain when the local binary cannot satisfy it.
- Internal Go operations resolve missing modules from a **pinned** public module proxy (`https://proxy.golang.org`, no `direct`/VCS fallback) with checksum verification (`GOSUMDB=sum.golang.org`), both set explicitly in the request environment; no ambient Go configuration or credentials are inherited (`GOENV=off`, `GOWORK=off` stay).
- Toolchain downloads, module downloads and build caches are stored in a **per-assessment private cache directory** allocated by the workspace manager outside all working copies, shared by the assessment's internal Go commands and removed with the assessment. No shared or cross-assessment host cache is introduced.
- The version probe reports the **effective** toolchain version (the one that will compile the module) and still fails closed: unavailable toolchain, failed fetch, timeout or a resolved version below the declared requirement are explicit preparation errors; no version is ever guessed from the manifest.
- Repositories satisfied by the local toolchain with vendored dependencies keep today's fully offline behavior.
- Error messages for toolchain preparation include the involved version numbers (safe data); raw tool output is still never exposed.
- The native-execution trust warning mentions that internal toolchain and dependency fetches from the public Go proxy may occur.

Non-goals:

- No persistent cross-assessment caches (a caller-approved cache location is a possible post-MVP follow-up).
- No proxy configuration surface (flags/config) for corporate proxies; the proxy is pinned for MVP.
- No network changes for user-configured gates: gate environment policy stays as-is.
- No changes to the language module contract, report error categories, or other languages.
- No modification of product requirements; this change amends a design decision of the archived `implement-native-execution` change with explicit user approval.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `language-modules`: the "Installed Go toolchain" requirement changes from "never install or switch toolchains" to automatic toolchain resolution with remote fetch, keeping explicit failure semantics; the "Native Go mutation validation" requirement allows resolving missing dependencies from the pinned public proxy into the per-assessment private cache, keeping fail-closed semantics when resolution is impossible.
- `native-execution`: the trusted-execution warning requirement extends to disclose remote toolchain and module fetches.
- `workspace-management`: adds a requirement for per-assessment private service allocations (non-workspace directories with owned cleanup) used by internal operations.

## Impact

- Code: `internal/language/golang` (environment construction, probe semantics, diagnostic filtering, error messages), `internal/workspace` (service allocations and cleanup ordering), `internal/app` (composition wiring of the cache directory), i18n warning message text.
- No public API or contract changes: the language module `Tools` contract, engine flow, report schema and CLI surface are untouched.
- Security posture: internal Go operations gain outbound network access to the pinned official Go module proxy; downloads are initiated by untrusted manifest content but restricted to checksum-verified official artifacts, with no `direct`/VCS fallback and no ambient credentials.
- Roadmap: Phase 2 (CLI) track; prerequisites `implement-native-execution` and `implement-first-assessment` are archived. Runs in parallel with the Phase 4A web track (`implement-web-report-overview`); no shared contracts are touched.
- Tests: unit tests of environment construction and probe semantics (fake executor, injected proxy value), offline fail-closed tests with a controlled offline proxy, and a network-gated end-to-end scan of a repository requiring a newer toolchain and non-vendored dependencies.
