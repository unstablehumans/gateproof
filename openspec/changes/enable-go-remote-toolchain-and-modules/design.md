# Design

## Context

Internal Go operations (version probe, mutation compilation) run through the supervised executor with `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off` and a fresh private home per invocation (`internal/execution/native/command.go` builds `PATH`/`HOME`/`TMPDIR`/`XDG_CACHE_HOME` per command under `os.MkdirTemp(e.Scratch, "command-")`). Consequences: repositories declaring a Go version above the host binary fail preparation, and non-vendored dependencies fail every mutation check. See `proposal.md` for motivation.

Relevant constraints verified in the current code:

- The executor already forwards arbitrary env keys for `Internal` requests except `PATH`, `HOME`, `TMPDIR`, `XDG_CACHE_HOME`, `LANG`, `LC_ALL` (`command.go:74`), so `GOTOOLCHAIN`, `GOPROXY`, `GOSUMDB`, `GOMODCACHE` and `GOCACHE` need no executor change.
- The composition (`app.RunNative`) already authorizes the fixed internal argument vectors and injects the golang-specific `PrepareHome` hook, so language-specific wiring at composition time is an established pattern.
- Working copies are per-scenario; detection walks the workspace FS, so caches must live outside every working copy or their module manifests would be discovered as targets.

Empirical Go behavior (verified with the local toolchain):

- `GOTOOLCHAIN=auto go version` inside a module directory re-execs into the selected toolchain and reports the effective version (`go 1.26` + local go1.25.5 → `go1.26.0`); outside a module it reports the local version.
- Two-component values are invalid `GOTOOLCHAIN` settings (`go1.26 is a language version but not a toolchain version`), so an explicit `GOTOOLCHAIN=go<required>` strategy would need its own version resolution.
- A nonexistent required toolchain under a set `GOTOOLCHAIN` fails with a nonzero exit before any compilation.

## Goals / Non-Goals

**Goals:**

- Assess repositories regardless of the host's installed Go version and vendoring state, with network use limited to checksum-verified official artifacts from one pinned host.
- Preserve today's fully offline behavior when the local toolchain satisfies the manifest and dependencies are vendored.
- Keep every failure explicit (fail closed); never let a fetch failure or a resolution mismatch produce a verdict.

**Non-Goals:**

- No cross-assessment or host-shared caches, no proxy configurability, no network changes for user gates, no report/error-category changes (see `proposal.md`).

## Decisions

### D1: Delegate toolchain selection to the go command (`GOTOOLCHAIN=auto`)

Set `GOTOOLCHAIN=auto` for all internal Go requests instead of `local`.

- Auto handles two- and three-part `go` directives and the `toolchain` line without us re-implementing version resolution; an explicit `GOTOOLCHAIN=go<version>` strategy breaks on two-component directives (invalid toolchain names) and would require resolving a concrete patch version ourselves.
- When the local toolchain satisfies the manifest, auto does not switch, so the satisfied case stays offline and unchanged.
- The probe under auto reports the effective version directly, which is the fact the report and applicability conditions want (requirements §88 "toolchain versions", language-modules spec).
- Alternative rejected: a caller-registered pool of pre-installed toolchains — offline-pure but requires manual host preparation; rejected by product decision in favor of fetch-by-default.

### D2: Pin the module proxy; no direct/VCS fallback

Set `GOPROXY=https://proxy.golang.org` (single value, no `,direct`) and `GOSUMDB=sum.golang.org` explicitly in the internal request environment; `GOENV=off` and `GOWORK=off` stay.

- A `direct` fallback would let untrusted `replace` paths drive VCS commands against arbitrary URLs; the single pinned proxy keeps every fetch on checksum-verified official artifacts.
- `GOENV=off` already prevents ambient user configuration from leaking in; explicit values keep the behavior independent of host state. No ambient credentials exist in the per-invocation home (`.netrc` and friends are absent by construction).

### D3: Per-assessment private Go cache via a workspace-manager service allocation

The workspace manager gains a service-allocation API: a private directory created once per assessment under the assessment root, outside every working copy, tracked for identity-checked removal at close, removed after the working copies and before the assessment parent.

`GOMODCACHE` and `GOCACHE` point into that directory for all internal Go requests. Toolchain downloads land in `$GOMODCACHE/download`, so the toolchain, modules and build artifacts are fetched once per assessment and shared by the probe and every scenario's mutation check.

- Per-invocation scratch (status quo) would re-download the toolchain and modules for every command — unusable.
- A shared host cache is rejected by the archived native-execution design and by security: untrusted compile jobs must not write to ambient host state, and `GOCACHE` entries are not checksum-verified. The assessment-private cache bounds any cache-poisoning concern to one assessment and is always removed.
- The API is language-neutral ("service allocations"); the Go module supplies the env keys, preserving the language-agnostic core.

### D4: Keep the version comparison as a fail-closed post-condition

`Version()` still reads the declared requirement (target metadata or the manifest) and still fails when the resolved effective version is below it. Auto is trusted to switch; the guard verifies the outcome. Probe failures (missing tool, unrecognized output, nonzero exit from an unavailable toolchain, timeout) remain explicit preparation errors, now phrased with the involved version numbers (`golang: toolchain for go 1.27 is unavailable (local go 1.25.5)`) — version numbers are manifest facts, not captured output, so they are safe to surface.

### D5: Tolerate known fetch progress in diagnostic parsing

`parseDiagnostics` classifies every non-skipped line or fails the check. Successful fetches emit benign stderr progress (`go: downloading ...`). Extend the skip list with conservative exact prefixes for known progress lines; anything else still fails the check (fail closed). A dependency that cannot be resolved produces unclassified output and therefore an explicit check failure — the desired behavior.

### D6: Inject proxy and cache location at composition time

`golang.NativeTools` gains the cache directory and the proxy URL as fields; `app.RunNative` allocates the service directory and passes both (the proxy defaulting to the pinned constant). `NativeOptions` gains an optional proxy override used only by tests to inject `off` or a `file://` fixture proxy, so unit and integration tests stay offline and deterministic. No CLI flag or repository-visible configuration is introduced.

### D7: Update the trust warning

The localized native-execution warning gains one clause mentioning possible toolchain and dependency fetches from the public Go module proxy, in every supported locale.

## Risks / Trade-offs

- [Untrusted manifest content initiates network egress] → bounded to the pinned official proxy, checksum-verified artifacts, no VCS fallback, no ambient credentials; the download itself does not execute fetched project code (compilation only, as today).
- [Toolchain re-download on every assessment that needs a switch (~tens of MB)] → accepted for MVP; the default 15-minute assessment ceiling covers it; a caller-approved persistent cache remains a post-MVP option.
- [Fetch time counts against command limits] → a timeout is an explicit failure, never a verdict; no partial result is classified as successful detection.
- [Auto-selected patch version depends on the manifest and proxy state] → the effective version is verified by the probe and recorded in facts/report; two-part directives resolve to the minimal satisfying toolchain (verified `go 1.26` → `go1.26.0`).
- [Shared `GOCACHE` across scenarios within one assessment] → cache is assessment-private and always removed; compiled artifacts are keyed by content; cross-assessment poisoning is impossible by construction.
- [Gates still resolve dependencies in their own per-invocation environment] → unchanged status quo; gate environment policy is out of scope.

## Migration Plan

No persisted state or configuration changes. Rollback is reverting the change; behavior returns to `GOTOOLCHAIN=local` with offline-only internal operations.

## Open Questions

None.
