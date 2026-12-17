# Design

## Context

At S01 (`0454013832e0a1a9b9b9dee4a0fba3d3bdf63e84`), Local hashes a byte map. Git buffers HTTP responses, inflated objects and patched deltas. The engine and mutation capture clone files for allocation. Verify streams only the actual side. Internal native commands rebuild the map from the caller. gpweb marshals Job including source bytes into runner stdin. Dropping these values currently needs no explicit disk cleanup.

## Goals / Non-Goals

Bound live payload memory per active stream on unprivileged Linux and macOS. Permit metadata proportional to bounded paths and object count, bounded configuration and existing fixed mutation additions. Keep provider and platform code out of Core. Follow the [target architecture](../../../../docs/developer/source-workspace-architecture.md) through S02 only. No atomic filesystem snapshot during concurrent edits, scheduler changes or capacity controls.

## Decisions

### Resolve once and seal a private tree

Replace the engine capture port with Open returning a single-use session with ReadConfig, Capture and Close. Keep the existing trusted selector. Validate explicit CLI files and Web YAML first. Otherwise read the root default through the same checked session (existing 1 MiB configuration bound), validate and compare presence and bytes at capture. An explicit override bypasses default parsing even when the repository file is invalid. Inspection can check presence alone. Preserve elapsed time from request start, caller ceilings and tighter effective deadlines, including time already spent. No timeout or budget reset between session calls.

Local pins a checked root and retains batched traversal and sensitive-name rules. Stage outside the canonical source under a trusted private parent, rejecting overlap before creation even through aliases. Check components, entry type and opened identity against substitution without following links or blocking on FIFOs. Copy once from the original, checking cancellation and remaining bytes each chunk. Compare early configuration against staged bytes. Reproduce the exact SHA-256 by rereading staged files in sorted relative path order, prefixing each path and content separately with its big-endian uint64 byte length. Hashing individual digests instead would break existing IDs.

Use a 0700 owned directory and exclusive 0600 files. Publish by transferring an opaque handle only after successful writes, closes, identity checks and final context check. Keep revision, sorted path, size and streaming SHA-256 per file. Expose read-only enumeration and checked readers through a language-neutral port, with no writable handles or raw root for gates. Validate identity, length and digest while consuming contents, reject extras and missing files, close readers before release. Concurrent readers have independent offsets. Keep mutable staging separate from published data. Close sessions promptly even on rejected settings or failed handoff. A failed session close also disposes of a pending snapshot.

### Stream Git throughout

Keep HTTPS authorization, host and dial checks, redirect denial, repository-scoped credentials, ref ambiguity rules, shallow negotiation and tag peeling. Pin the advertised object once. Fetch one non-thin pack and resolve the actual commit before config lookup. Read the root blob and walk the same commit at capture. Never expose transport, metadata or credentials to a job.

Replace whole-response reads with counted readers over both responses sharing MaxTransfer. Check advertised lengths and count actual bytes including framing and trailing data through EOF. Bound pkt-lines and ref counts, preserve buffered bytes at the NAK boundary and close bodies on every exit. Check pack header count and verify trailing checksum over the exact pack prefix. Reject malformed, truncated or surplus data.

Stream each inflation through a length-enforcing writer into a private append-only scratch file. Index offsets, kinds, lengths and computed Git object IDs. Keep pending REF/OFS delta instructions on disk. Resolve by ID or pack offset as bases arrive, including forward references and chains. Fail on unresolved cycles or missing bases. Replace whole-slice PatchDelta with checked varint decoding and streamed literal inserts or range reads from the base. Reject overflow, invalid opcodes, wrong base size, out-of-range copies, overrun and short output. Hash typed results as written. Check context inside expansion and between entries.

Debit existing MaxBytes cumulatively for inflated bodies including instructions, reconstructed results and each selected file occurrence. Reserve declared bytes before output and enforce actual lengths during writes. Preserve object and traversal entry checks. Parse bounded tag and commit prefixes and tree entries incrementally, apply current filters and mode handling, never materialize Git links or submodules. Remove scratch before handing off. This costs scratch I/O but avoids retaining whole bases or delegating access to a host Git process.

### Stream allocation, replay and internal commands

Replace Snapshot.Files, CopyFiles and workspace.Files on production paths. Pass a borrowed immutable view through the existing mutation binding. The manager chooses a fresh destination, validates containment and root identity, registers ownership and calls an internal backend create/release pair. Only implement streaming copy. A future native allocator must clean partial registrations and return the exact authorized allocation. Reject foreign roots without fallback. Never share writable inodes.

Use one checked copier with fixed 64 KiB buffers, bounded directory batches, context checks between chunks, exact lengths and checked close errors. Verify compares both streams through EOF and checks the full path set plus disjoint additions. Preserve S01 preparation, validation and replay checks and their distinct outcomes. Internal tool invocations stream from the current checked workspace (including additions), never a pristine substitute. Retain the caller while the disposable copy exists. Collect gate output before release and discard tool writes while preserving authorized cache effects.

Register cleanup immediately at each acquisition, including before engine validation can return early. Stop admission on cleanup failure, drain supervised children and workers, release internal copies, workspaces and manager, then close snapshot readers and owner. Use existing bounded cleanup independent of cancelled parents, idempotent identity-checked removal and joined sanitized errors. Retain interruption and partial results, otherwise fail on cleanup errors before terminal progress. Never classify infrastructure failures as detection.

### Web handoff and lifetime

Use a private per-launch parent under the trusted Web root from acquisition onward. Keep the sealed tree and manifest in a separate child from runner work, review YAML and caches. Inspection, review and changedLaunch own and close temporary trees even on successful target selection. Retain only review metadata. Revalidate at the reviewed SHA including policy, effective settings, target, catalog and selection. Preserve reservation across client disconnect and setup cutoff. Close rejected candidates before resolving waiters, including stale, duplicate, queue-full and expired-budget paths. A timeout without a verified job must clean staging before publishing TIMEOUT.

Under Server.mu move the owner only on fresh enqueue. Dispatch and queued cancellation compete to detach it exactly once. Mark cancelling jobs unavailable for dispatch, perform bounded removal outside the mutex and finish under lock after cleanup. Track draining work through shutdown and owner expiry. Preserve deadlines, idempotency, admission bounds and independent result expiry.

Reuse gpweb's directory lease and parent-death supervision. Send bounded control JSON with reviewed settings, revision and manifest digest. Derive a fixed snapshot child from the leased parent, verify parent and child identities against trusted launch metadata and validate manifest digest, paths and streamed contents before use. Reject substituted or mismatched inputs. Never accept a client path or serialize file bodies. The runner borrows a read-only session over that capture. The backend retains physical ownership through child exit and lease release, including startup, pipe and decode failures. Preserve orphan cleanup via the existing parent-loss path. Reconcile cleanup errors with report state and logs before public finish, including when no report exists.

## Linux acceptance protocol

Use the S01 SHA above as reference and the exact implementation head as candidate. In the implementation PR supply a repeatable read-only GitHub Actions job on ubuntu-24.04 with full history and credentials disabled after checkout. Assert nonzero UID. Export each SHA with git archive into separate temporary trees. Build optimized integration test binaries with the same pinned Go and flags. Apply version-specific test-only Go overlays to attach identical boundary counters and monotonic timestamps to both versions. Publish overlays and invocation. Keep product behavior intact and run parity checks without probes. No sudo, mounts, cache dropping, privileged tracing or public network acquisition.

Generate once with fixed seed, export and checksum identical files, YAML, synthetic gate binary and smart HTTP responses. Use the existing integration-only TLS fixture transport with a separate server process outside measured RSS. Exercise Local and Git for each shape with a dependency-free Go target, two applicable scenarios (REL-001 and REL-002), two deterministic successful no-finding gates and 1 and 2 workers. Confirm both scenarios validate and overlap at two workers. Use a fixed brief gate delay to observe overlap. Run the full 24 separately for correctness.

| Shape | Payload beyond the same small project |
| --- | --- |
| Many small | 1,024 files of 4 KiB |
| Few large | 4 files of 4 MiB |
| Monorepo | small nested target and 16 MiB of sibling data, all captured |
| Memory sweep | 16 files, one fixed at 2 MiB and 15 each of 128 KiB, 1 MiB or 2 MiB |
| Metadata sweep | 4 MiB split across 64, 256 or 1,024 files |

Use distinct deterministic contents and include REF and OFS chains. Preflight each export against 10,000 entries, 64 MiB combined transfer and 128 MiB cumulative expansion including extraction. Keep the largest pack within budget by using bounded instruction streams. Use the sweeps for isolated capture, copy, Verify and internal-copy measurements in fresh processes. Run the three workload shapes end to end. Keep pairs on one machine and filesystem, record CPU, kernel, free space, tools and environment. Alternate AB and BA for six pairs per cell. Give each side separate identical empty application caches for cold runs and one identical untimed priming run from empty for warm runs. Leave OS caches unmanaged and disclose this. Exclude builds and fixture setup.

Measure request through cleanup, capture, ready-to-start queue wait, creation, validation, gate execution and cleanup separately. Record per-operation spans and overlap, including internal copies. Record zero for absent queueing. Log allocation and release events, peak simultaneous copies including partial and retiring trees, and cumulative logical bytes written per copy including internal commands, snapshot and Git staging separately. Track peak allocated disk using Linux stat blocks across private roots at creation, pre-removal and stage boundaries plus 10 ms samples, deduplicating inodes. Include scratch, acquisition and job caches and report persistent caches separately. Record sampled simultaneous process-tree RSS from /proc at 10 ms plus process high-water marks from wait4, isolating the assessment parent from tool peaks. Report sampling limitations. Use separate instrumented space runs if scanning distorts timings, identically on both sides.

For each provider, shape, cache and worker cell publish raw pairs, medians, paired differences and numeric ceilings computed from reference medians R before evaluating candidate results. Require identical normalized revisions, ordered results, evidence, verdicts and metrics, unchanged default serial behavior and no leftover storage. Require median end-to-end time at most 1.25 R + 250 ms and each timed stage at most 1.5 R + 100 ms. Require two-worker speedup (serial time divided by parallel time) at least 80% of reference speedup. Allow fixed overhead for short phases and extra disk passes. Require peak work copies no greater than the reference maximum at equal concurrency, counting the snapshot separately. Explain disk and byte differences against one extra snapshot, measured Git scratch, filesystem rounding and actual copy counts. Reject unexplained extra trees or full-tree writes.

For isolated byte sweeps require median parent peak RSS growth from smallest to largest at most 8 MiB and at most half the corresponding positive reference growth when that growth exceeds 8 MiB. Check intermediate points against the same ceiling above the smallest. Report metadata growth separately. Back RSS with deterministic chunk and allocation tests, including malformed expansion. Publish all results, environment and limits before merge. Investigate failures and rerun complete affected pairs after fixes. Do not waive failed cells or tune thresholds after measurement.

## Risks / Trade-offs

- Full copies increase disk traffic. Report exhaustion and remove partial state. S04 owns future capacity policy.
- Private directories cannot sandbox hostile same-user native code. Preserve trusted-only deployment, sanitized diagnostics and existing command restrictions.
- The internal runner protocol changes together with its parent. Drain active jobs before replacing or rolling back the single binary. No persisted snapshot migration.
