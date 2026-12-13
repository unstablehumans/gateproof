# Design

## Context

Internal Go operations (version probe, mutation compilation) run through the supervised executor with `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOSUMDB=off` and a fresh private home per invocation (`internal/execution/native/command.go` builds `PATH`/`HOME`/`TMPDIR`/`XDG_CACHE_HOME` per command under `os.MkdirTemp(e.Scratch, "command-")`). Consequences: repositories declaring a Go version above the host binary fail preparation, and non-vendored dependencies fail every mutation check. See `proposal.md` for motivation.

Relevant constraints verified in the current code:

- The executor already forwards arbitrary env keys for `Internal` requests except `PATH`, `HOME`, `TMPDIR`, `XDG_CACHE_HOME`, `LANG`, `LC_ALL` (`command.go:74`), so `GOTOOLCHAIN`, `GOPROXY`, `GOSUMDB`, `GOMODCACHE` and `GOCACHE` need no executor change.
- The composition (`app.RunNative`) already authorizes the fixed internal argument vectors and injects the golang-specific `PrepareHome` hook, so language-specific wiring at composition time is an established pattern.
- The executor's per-invocation `HOME` means Go's default cache locations (derived from `HOME`) are scratch and empty: `GOMODCACHE` and `GOCACHE` must be set explicitly for any reuse to happen.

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

- No cache management surface, no proxy configurability, no network changes for user gates, no report/error-category changes (see `proposal.md`).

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

### D3: Reuse the persistent host Go caches

Internal Go requests set `GOMODCACHE` and `GOCACHE` to the host's persistent Go cache locations, resolved by the trusted caller: from the caller's `GOMODCACHE`/`GOCACHE`/`GOPATH` environment when set, otherwise Go's standard defaults (`$HOME/go/pkg/mod` for the module cache, the user cache directory for the build cache). Project input never influences the values.

Toolchain downloads land in `$GOMODCACHE/download`, so a toolchain or module is fetched at most once and every later assessment reuses it; the build cache keeps compilations incremental across commands, scenarios and scans. For a host that already builds Go projects (toolchains already present in the module cache — verified locally: `GOTOOLCHAIN=auto` resolves `go 1.26` to the cached `go1.26.0` without any download), assessments perform zero fetches.

- A per-assessment private cache (the previous design draft) re-downloaded ~70 MB of toolchain plus modules on every scan; rejected by product decision as the dominant scan cost.
- A GateProof-owned persistent directory (`~/.cache/gateproof/go`) isolates downloads from user state but starts empty and ignores already-downloaded toolchains; rejected for the same reason.
- Concurrent access is safe: Go's module and build caches use file locking, and scenario checks are sequential within an assessment anyway.
- Ambiguity note: a `GOPATH` configured only through the Go env file (not an environment variable) is not visible to the trusted caller and falls back to the standard default; acceptable for a local-run MVP.

### D4: Keep the version comparison as a fail-closed post-condition

`Version()` still reads the declared requirement (target metadata or the manifest) and still fails when the resolved effective version is below it. Auto is trusted to switch; the guard verifies the outcome. Probe failures (missing tool, unrecognized output, nonzero exit from an unavailable toolchain, timeout) remain explicit preparation errors, now phrased with the involved version numbers (`golang: toolchain for go 1.27 is unavailable (local go 1.25.5)`) — version numbers are manifest facts, not captured output, so they are safe to surface.

### D5: Tolerate known fetch progress in diagnostic parsing

`parseDiagnostics` classifies every non-skipped line or fails the check. Successful fetches emit benign stderr progress (`go: downloading ...`). Extend the skip list with conservative exact prefixes for known progress lines; anything else still fails the check (fail closed). A dependency that cannot be resolved produces unclassified output and therefore an explicit check failure — the desired behavior.

### D6: Inject proxy and cache locations at composition time

`golang.NativeTools` gains the cache locations and the proxy URL as fields; `app.RunNative` resolves the host cache locations (D3) and passes them plus the proxy (defaulting to the pinned constant). `NativeOptions` gains optional overrides used only by tests to inject `off` or a `file://` fixture proxy and temporary cache directories, so unit and integration tests stay offline and never write to the real host caches. No CLI flag or repository-visible configuration is introduced.

### D7: Update the trust warning

The localized native-execution warning gains one clause mentioning possible toolchain and dependency fetches from the public Go module proxy, in every supported locale.

## Risks / Trade-offs

- [Untrusted manifest content initiates network egress] → bounded to the pinned official proxy, checksum-verified artifacts, no VCS fallback, no ambient credentials; the download itself does not execute fetched project code (compilation only, as today).
- [Untrusted manifest content can write into the host Go caches (module and toolchain downloads, build cache entries)] → accepted by product decision for a local-run MVP: the blast radius equals the host's normal `go build` behavior, downloads are checksum-verified, and cache locations are resolved by the trusted caller, never from project input. A malicious repository can fill disk with requested modules, same as any `go get`.
- [Assessment results depend on host cache state (already-present modules and build artifacts)] → the same property as the host's normal builds; the effective toolchain version is still verified by the probe and recorded in facts/report.
- [Fetch time counts against command limits] → a timeout is an explicit failure, never a verdict; no partial result is classified as successful detection. Fetches occur at most once per toolchain and module thanks to the persistent cache.
- [Auto-selected patch version depends on the manifest and proxy state] → the effective version is verified by the probe and recorded in facts/report; two-part directives resolve to the minimal satisfying toolchain (verified `go 1.26` → `go1.26.0`).
- [Gates still resolve dependencies in their own per-invocation environment] → unchanged status quo; gate environment policy is out of scope.

## Migration Plan

No persisted state or configuration changes. Rollback is reverting the change; behavior returns to `GOTOOLCHAIN=local` with offline-only internal operations.

## Open Questions

None.
