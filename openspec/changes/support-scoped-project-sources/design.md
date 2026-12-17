# Design

## Context

At #153, `internal/engine/project.go` already validates an explicit file before opening a session and reads the default before capture. S02 compares that read with staged bytes. Both providers use `capture.entry`, which admits directories and treats the root default specially. Web review hashes the submitted setup and visible response. Neither a Git SHA nor those visible fields alone identify a selected tree.

## Goals / Non-Goals

Make one selection decision per capture, before project traversal, with bounded matching and no duplicate payload storage. Keep the existing snapshot, target, replay and supervision lifetimes. Avoid a second configuration parser, language-specific Core rules and S04 resource management.

## Decisions

### Resolve one document

For example, a root configuration can add this mapping alongside its existing targets and gates.

```yaml
source:
  include: [services/api, libs/common, .golangci.yml]
  exclude: [services/api/testdata/large]
```

Extend the strict node parser and validated configuration. Reject unknown keys, nulls and type coercion. Apply `domain.ValidPath` and reject dot and bracket syntax. Match exact spelling without cleaning, expansion or case folding. Keep existing collision detection independent of matching. A missing include key means all eligible files. Reject an empty include to avoid accidental broad capture. Treat each named root as required even inside another include. A child exclusion is legal if each include still contributes a file. Reject equal or ancestor exclusions statically.

Track document origin separately from paths. CLI validate checks the chosen document only, including self-exclusion for the default. CLI scan and Web review keep current timeout accounting and validate overrides without resetting source. The active root default is an implicit required file even for narrow lists. This preserves staged comparison and runner reads. Reject its exclusion before walking. Explicit settings are frozen on first read and never overlaid on repository files. A selected repository copy remains ordinary data even if malformed. An explicit file inside the checkout can also be selected as data. Never reread it for settings or infer repository paths from a host filename.

### Select while acquiring

Pass a copied, language-neutral scope to session capture, with zero value preserving existing callers. Build a component trie once, recording include terminals, exclusions and descendant interest. Traverse only inherited selections and prefixes leading to includes. Exclusion wins. Mark required ancestors satisfied only after staging an eligible file. Check unsatisfied entries in declaration order before sealing. Post-copy filtering would still open unrelated files and consume snapshot space.

- Local retains batched parent enumeration, entry charges, name validation, collision checks and sensitive-name pruning. Decide before child open or descent. Never open a file merely because it prefixes a deeper include. Preserve pinned directory handles, regular single-link checks and identity rechecks. Compare preliminary default presence and bytes with staging. Keep sorted length-framed Local hashing. Concurrent edits do not get an atomic filesystem guarantee.
- Git retains authorized resolution, one pinned commit per session, bounded pack scratch, object checks and cumulative expansion charges including delta bases. Apply selection at tree extraction before staging blobs. Keep validation of encountered tree entries, modes and paths. No checkout of excluded files. Do not promise network or scratch savings.
- Keep host eligibility including the existing default-file exception as an upper bound. Ordinary filtered descendants are skipped. A required root with no eligible file produces a safe indexed configuration diagnostic. Preserve this distinction through source error translation. Unsafe substitutions, limits, cancellation, read and cleanup errors retain operational handling. Close partial stages and transports on all paths.

### Prepare only the captured project

Keep the validated settings alongside the snapshot and retain per-capture mutation identity. Discover through existing modules, then check every declared language/path with Eligible, select one target and bind repository and selected-target gates with BindGates. Directories exist only at root or via retained file ancestors. A missing declared target or gate directory is a configuration error. Preserve existing no-target and ambiguity handling. No automatic additions for manifests, tool files, command arguments, sibling dependencies or generated reports. Users must explicitly include support files they require. Check only knowable prerequisites before commands. Preserve preparation, baseline and evidence classification for later failures.

### Web inspection, review and launch

Inspection has no chosen document. Keep the existing bounded unscoped temporary capture, availability check and preliminary discovery so users can replace invalid defaults. This earlier operation can still hit full-tree limits. Release it immediately. Validation, scenario review and launch each acquire at the inspected SHA under the current repository policy. Resolve the active document before selected extraction. Use existing target reconciliation and safe API diagnostics, including discovery without a target and explicit reselection.

Extend the private review binding with a digest over length-framed origin, exact document bytes, resolved lists and sorted selected path/content digests from sealed metadata. Compare on launch alongside existing setup, catalog, command authorization and budget checks. Reject mismatches as stale. Keep digests private. Pass the binding alongside the existing descriptor and frozen explicit text to the child. Verify against borrowed snapshot and effective inputs before native work. Prepared sessions must check the requested scope against the accepted binding without recapture. Preserve single ownership, cancellation, expiry, failed handoff and cleanup. No additional client fields or YAML interpretation in the browser.

## Risks / Trade-offs

Selection can change tool behavior by omitting optional configuration. Document this with a sibling module and tool configuration example. Scope controls initial files only. Native execution still needs a trusted environment. Preserve Linux and macOS paths. Older binaries reject the new key, so remove it before rollback.

## Linux acceptance for the implementation PR

Use A = archived S02 `3e6eb678376aa702511d396e292667e24fe6f3f6` and B = the exact implementation commit. Export both by full SHA. Adapt `scripts/s02` fixtures, TLS Git server, driver, launcher, overlays and measurement code. Replace the old base and use disk-backed instrumentation on **both** sides. Verify probe anchors, instrumented versus plain results and full fixture hashes. Keep the original S02 comparison reproducible.

1. Pair A and B with identical unscoped YAML on every shape. Separately pair B unscoped with B scoped on the identical exported monorepo. Use external configurations on both sides of this second pair differing only by inclusion of `services/example` and `.gateproof.yaml`. Keep checkout, pack and gate inputs within the service byte-identical. Compare scoped results with A too. Compute the expected scoped Local ID independently from the subset. Git SHA stays fixed.
2. Run as non-root on Linux. Cross Local and Git with many-small (1024 × 4 KiB), few-large (4 × 4 MiB) and monorepo (small service beside 16 MiB), one and two workers, cold empty and separately primed warm Go caches. Use identical machines within pairs and worker comparisons, filesystem, tool versions, limits, two S02 gates and REL-001 then REL-002. Disable network dependency fetching. Keep transfer, entries and expansion within policy. Record six alternating AB/BA pairs per cell, excluding warmup. No privileged cache drops or pooling of cells.
3. Record request through cleanup, capture, queue wait, workspace creation, validation, gates and cleanup in ms, phase totals and concurrent intervals. Count peak live copies through disposal and logical bytes written per snapshot, workspace and internal native copy exactly once. Report Git scratch separately and in total I/O. Sample allocated disk and process-tree RSS at 10 ms plus lifecycle peaks and process high-water marks. Include acquisition, scratch and job caches. Separate persistent host caches. Use dedicated disk runs for both sides to avoid timing interference.
4. For each comparison let R be the reference median per cell and metric. Require candidate medians ≤ 1.25R + 250 ms end to end and ≤ 1.5R + 100 ms per phase. Require peak RSS and disk ≤ 1.25 times corresponding reference maxima + 16 MiB, peak copies ≤ reference maximum and cumulative logical copy bytes ≤ reference maximum. Require two-worker overlap, serial non-overlap and candidate serial/parallel median time ratio ≥ 80% of reference for matched unscoped workloads. Report scoped speedup separately as less copy work can reduce parallel benefit.
5. For scoped monorepo additionally require at least 90% fewer logical project bytes across snapshot and copies excluding pack scratch versus unscoped B for each provider, zero Local sibling reads and zero sibling staging. Check exact expected file manifests, cleanup, stable order, baseline and verdict parity on every run. Compare normalized results allowing only expected identity/configuration differences beyond existing timing normalization. Repeat S02 byte and metadata sweeps separately to check bounded memory and report file-count costs.
6. Publish both SHAs, environment, commands, cache protocol, manifests, raw paired samples, medians, differences, maxima, derived numeric ceilings and pass/fail per cell before merge. Investigate breaches and rerun affected pairs after fixes. Missing evidence, failed correctness checks or unresolved regressions block completion.
