# Design

## Context

The capture policy carries a content-level suspected-secret tripwire
(`sensitiveData` patterns, `ErrSensitiveContent`) that aborts assessment
preparation when any selected file looks like it contains a credential.
Real repositories — including this one — always contain such strings in
test fixtures, documentation and golden files, so `gateproof scan` cannot
assess them. See `proposal.md` for the maintainer decision this change
records.

Constraints that shape the design:

- MVP §5 keeps the guarantee "секреты и учетные данные не копируются
  автоматически" for *recognized credential stores* — the name-based
  exclusions (`.env` variants, private keys, credential files, host stores)
  already deliver it and never abort.
- §23 security validation keeps covering those exclusions; no other
  capability references the content check.

## Goals / Non-Goals

Goals:

- One behavior: capture includes every file that passes the documented
  name-based selection; nothing about file contents influences capture.
- Honest documentation: the selection rules and architecture notes state
  that committed secrets are project material and are the domain of
  configured secret-scanning gates.

Non-Goals:

- No skip-and-surface middle ground: the maintainer explicitly rejected
  keeping any content analysis — a heuristic tripwire must not influence
  capture at all.
- No masking of gate output or reports.
- No configuration surface.

## Decisions

### D1. Remove the content check outright, keep name-based exclusions

Delete the `sensitiveData` patterns, the `ErrSensitiveContent` error path
and the per-file content check from local and Git capture. The name-based
exclusions (`sensitiveName`, `sensitiveFile`) stay exactly as they are:
they identify *recognized credential stores and files* — the mechanism §5
guarantees — and pruning them is silent, bounded and never fails a
capture.

Alternatives rejected:

- *Skip-and-surface* (exclude the matched file, list exclusions in the
  report): still lets a heuristic influence the assessed snapshot, which
  the maintainer rejected; also adds a reporting surface for a case that
  should not exist.
- *Configurable strictness*: speculative surface for a mode nobody asked
  to keep.

### D2. The security story moves to gates, explicitly

With content checks gone, committed secrets flow into workspaces and may
appear in gate output, findings and reports. This is intended: a
configured secret-scanning gate (gitleaks, gosec rulesets) is the
mechanism that detects them, and it now sees the whole project. The
architecture notes state this boundary: GateProof does not police project
contents; it evaluates the gates the operator configured. Existing
guarantees are untouched: operational logs still exclude raw tool output,
reports still exclude gate arguments, and the host-credential exclusions
still keep environment-level secrets out of the snapshot.

### D3. Removal is code-plus-tests-plus-docs

The detector disappears with its tests (the source package's
secret-content cases) rather than being disabled behind a flag; the
documented selection rules lose the abort semantics; a regression test
asserts that a file with secret-shaped content is captured cleanly.

## Risks / Trade-offs

- [Committed secrets reach workspaces and reports] → Accepted by the
  maintainer: a secret in the repository is already exposed; workspaces
  are temporary, private-permission (0700) and cleaned after the run;
  gitleaks as a configured gate now reports them instead of the assessment
  never starting.
- [Users who relied on fail-closed preparation lose that safety net] →
  Documented in the selection rules and the README-level usage notes; a
  secret-scanning gate restores a stronger version of the check as part of
  the assessment itself.
- [The name-based exclusions stay heuristic] → Unchanged behavior; their
  scope (recognized stores) is narrow and documented.

## Migration Plan

Single commit on `docs/remove-secret-content-check` for review; after the
planning PR merges, the implementation lands in the Phase 2 track (after
change 04 completes, per one active change per track). Rollback is a
branch revert; no data or users exist.

## Open Questions

None. The scope decision (content check only; name-based exclusions stay)
was recommended and is recorded here for review.
