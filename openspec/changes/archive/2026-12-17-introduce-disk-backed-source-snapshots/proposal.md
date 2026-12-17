# Proposal

## Why

S01 replays one validated defect in fresh workspaces. Today each copy can duplicate the entire project in memory, and Remote Git buffers both the transfer and expanded objects. [Track S, S02](../../../../docs/product/source-workspace-roadmap.md) needs stable inputs with bounded payload memory throughout acquisition and execution.

## What Changes

- Resolve Local and authorized Remote Git sessions, support early configuration reads and publish one private disk snapshot per assessment. Preserve Local identity and Git commit pinning.
- Stream pack and delta processing, workspace creation, verification and disposable native command copies. Keep every gate independent.
- Transfer the revalidated Web launch snapshot to one admitted job. Release storage on every exit path, independently of report retention.
- Verify correctness and publish paired Linux measurements in the implementation PR under NFR-01 and NFR-02.

### Non-goals

Keep current selection, concurrency and acquisition limits. Defer include/exclude to S03 and pooling, reservations and disk limits to S04. Exclude new providers, privileged mounts, reflinks, new dependencies on external Git tools and changes to scoring. Issue #101 stays open.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `project-sources` — session consistency, private disk capture and bounded Git expansion.
- `workspace-management` — streamed allocation and exact verification.
- `native-execution` — streamed disposable command inputs.
- `assessment-engine` — capture ownership through final cleanup.
- `assessment-backend` — review disposal and supervised job handoff.

## Impact

S01 and its dependency cache prerequisite are archived on main (#150). Track S owns capture and provisioning. The coordinator authorizes the scoped Core and language integration, CLI and Web wiring and Track D guide edits. Preserve [MVP §§4–5, 7–14, 16–18 and 23](../../../../docs/product/gateproof-mvp-requirements.md), S01 replay, native trust and cache policy, API and report formats. No new UI, settings or flags.

Users need temporary disk space for a snapshot alongside working copies and Git staging. Update the English and Russian safety and troubleshooting guides in the implementation PR for stable inputs after capture, disk or cleanup failures and safe retries in CLI and Web.
