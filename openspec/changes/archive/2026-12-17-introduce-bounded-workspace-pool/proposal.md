# Proposal

## Why

Track S04 follows the archived dependency cache change and S01–S03, through #155 at 343e9c1. Today a native probe, download or validation copies a live caller tree. Limiting only scenario workers misses that peak. Simply blocking the second copy can stall every worker. Even a small Git selection can consume substantial space before extraction.

## What Changes

- Bound all simultaneous working trees and reserve disk from source acquisition through disposal for Local and Git. Reuse capacity only after verified removal.
- Give internal commands exclusive use of a verified input, discard their writes and restore the protected view within one slot. Preserve once-only preparation and validation, cache policy and independent replay.
- Let available space reduce effective parallelism. Surface resource and cleanup failures safely through existing CLI and Web paths. Verify NFR-01 and NFR-02 on unprivileged Linux and retain macOS support.

Exclude new providers, Windows execution, privileged quotas, incremental resets, concurrent gates within a scenario, new user settings, scoring changes and report/API changes. Issue #101 stays open.

## Capabilities

### New Capabilities

None.

### Modified Capabilities

- `workspace-management` — exclusive leases, reservations, exhaustion and retirement.
- `project-sources` — acquisition charges and ownership through publication.
- `native-execution` — single-slot disposable commands and scratch.
- `assessment-engine` — admission, interruption and protected input checks.
- `assessment-backend` — review and admitted job accounting across runner handoff.
- `cli` — scan budget and resource diagnostics.

## Impact

Implements the source and workspace roadmap under MVP §§4–5, 7–9, 11–14, 16–18, 21 and 23. Track S owns capture, replay and provisioning. The Track S coordinator covers shared Core scheduling, language and native command boundaries, CLI composition, Web backend and runner, and Track D guide coordination for this scope. Preserve language module behavior, Phase 2 reporting and Web contracts.

In the implementation PR update the EN/RU assessment, CLI, Web start, safety and troubleshooting guides for effective concurrency, temporary space, cache ownership, failures and recovery. No browser configuration or new UI state. This PR contains planning only.
