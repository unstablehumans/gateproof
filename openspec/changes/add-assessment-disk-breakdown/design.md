# Design

## Context

O02 samples disjoint CLI roots and one pinned Web job parent. The Web observer stays in the server while the leased runner creates private caches. The current disk walk returns one number. Reconstructing categories after cleanup would lose short-lived acquisition data and parallel workspaces.

## Goals / Non-Goals

Explain the live total and one observed high point with bounded work. Keep O02 observation scope, timing, partial coverage and trust assumptions. No new sampling process, historical series, cache policy, admission charges or user-configurable paths.

## Decisions

### Assign roles at trusted layout boundaries

Pass a small immutable layout description with the pinned roots in internal/usage/scope.go. Source, workspace and native owners supply their roles. Share the private Go cache layout between gpweb supervision and runner setup via the Go integration. Core sees only generic roles. The parent can interpret the fixed job layout before dispatch without receiving paths from a child. CLI registers stage and assessment layouts independently. Never register ambient host caches.

| Field in a breakdown | Allocation charged |
| --- | --- |
| acquisition_bytes | Source stage objects used during Git acquisition |
| snapshot_bytes | Stage directory, captured files tree and manifest |
| workspace_bytes | Active workspace trees including generated content and executor copies |
| dependency_cache_bytes | Private dependency cache, currently Web work/mod |
| build_cache_bytes | Private build cache, currently Web work/build |
| temporary_bytes | Command scratch including its private home |
| other_bytes | Parent overhead, review metadata, unknown owned entries and cross-category links |

Recognize only expected children at trusted boundaries under verified roots. Descendants inherit their role. A repository directory named build cannot become a cache. Track S transfers a workspace generation to the executor in place (internal/workspace/pool.go), so group these trees together and count a transfer once. Keep charging present trees until removal.

### Extend one read-only pass

Carry the role through internal/usage/disk.go alongside the existing total. Keep descriptor-relative no-follow traversal, pinned identities, one device, depth and entry limits, cancellation and generation checks. Charge directories and symlink entries themselves, using allocated blocks times 512. Never inspect contents. Preserve O02 limitations for clones, open unlinked files and changes between reads.

Extend the existing multiply-linked inode record with first charged bytes and role. On the first different role move that charge once to other and keep it there. This avoids order-dependent attribution. Unresolved external links still invalidate the whole pass. Use checked integer addition and compare the seven counters to the independently accumulated total. Unknown ownership within the authorized set goes to other. If classification itself fails or reconciliation fails, discard all details and publish a valid aggregate normally. Never infer a remainder from an incomplete walk.

Keep O02's one-second schedule and bounded worker. Avoid extra walks, per-file retained paths, queued samples and locks across I/O. Extra state is fixed counters, bounded traversal state and fields on tracked hard links. Measure against O02 with BenchmarkOccupied10000Files and alternating matched runs on Linux and macOS with warm and cold caches, sustained writes, hard links and parallel gates. Report elapsed and CPU time, allocations, walk count, missed ticks and cleanup latency. Investigate repeatable regressions and any new coverage loss.

### Publish immutable pairs

Extend Observer.record under its existing lock. Each accepted disk reading replaces current bytes and optional details together. Copy both into peak storage only for the first valid reading or a strictly larger total. For workspace/cache pairs in MiB of (80,10), (20,70), (5,60), current ends at (5,60) and peak stays (80,10). An equal reading cannot fill missing details. A higher total without details clears the old peak details. No independent maxima or mutable counter aliases.

Clear current details wherever current expires, including root updates, gaps, stop and client freshness expiry. Keep peak details through gaps and partial reports. Freeze them with the existing backend finalization after cleanup. Preserve the existing no-report outcome.

### Wire format and readers

Add optional current_breakdown to resource_usage.disk in opted-in live status and optional peak_breakdown to the report disk object. Keep status peak scalar only. Split the shared OpenAPI memory and disk shapes where needed. Each present breakdown is a closed object with all seven fields above, each an exact integer from zero through 9007199254740991, summing to its associated present total. Absence means unavailable detail. Reject null, unsafe numbers, duplicates, misplaced fields and inconsistent sums in strict readers. Producer failure to obtain detail differs from malformed external input.

Update internal/report/saved.go, the browser reader and semantic checks, generated client, mock and viewer together. Keep schema 1 closed. Drop optional details first under report size pressure, then apply O02 fallback. Older closed readers may reject extended documents. Deploy compatible readers first and upgrade server and SPA together. Drain runs before rollback and retain a compatible reader for extended exports.

### Presentation

Keep totals visible in ResourceUsage and standalone viewer.html. Use a collapsed native disclosure with localized category labels, accessible exact bytes and a short explanation of rounding and other. Label the live control as current and the report control as composition at the observed total peak. Preserve focus and expansion through polling, showing unavailable inside when details disappear. Apply existing revision, authorization and two-second freshness rules to the complete current pair. No network request on expansion.

## Risks / Trade-offs

Layout drift can misclassify owned bytes. Exercise actual producer layouts alongside synthetic trees and use explicit other for unmatched entries. Peak retention favors a reproducible first observation even when a later tie has richer details. Keep link identities, raw paths and classification diagnostics out of public data.
