# Proposal

## Why

The capture-time suspected-secret content check aborts every assessment whose
repository contains secret-shaped strings — synthetic test fixtures,
documentation examples, golden files. Real repositories, including this one,
always do, so `gateproof scan` dies in preparation before producing any
results. The maintainer decision (December 2026): secrets committed to a
repository are already exposed; GateProof assesses quality gates against the
project as committed and must not fail on its contents.

## What Changes

- Remove the capture-time suspected-secret content check: selected files are
  captured regardless of their contents, and the `ErrSensitiveContent`
  failure mode disappears. **BREAKING** for the documented capture failure
  behavior: files whose contents resemble secrets now enter workspaces, gate
  output and reports like any other project file.
- Keep the name-based exclusions of recognized credential stores and files
  (`.env` variants, private keys, `credentials.json` and peers). They never
  abort a capture and continue to satisfy MVP §5 ("секреты и учетные данные
  не копируются автоматически") for recognized stores; host credentials were
  never eligible for capture.
- Gates such as gitleaks (with gosec or dedicated secret rulesets) remain the
  mechanism that flags committed secrets — with this change they see the full
  project instead of an assessment that never starts.
- Remove the now-unused detector (content patterns and the distinct error)
  and its tests; update the documented selection rules and the architecture
  notes.

## Capabilities

### Modified Capabilities

- `project-sources`: the file-selection requirement loses the
  capture-abort content check; the documented selection rules and the
  name-based exclusions of recognized credential stores stay in force.

## Impact

Track: Phase 2 (Working CLI). Depends on archived change 02
(`implement-project-and-configuration`), which owns `project-sources`; no
dependency on the open change 04 implementation — the code paths touch
`internal/source` only. Per one active change per track, implementation is
sequenced after change 04 completes.

Shared contracts: none outside the `project-sources` capability; the
snapshot identity format, workspace management and gate behavior are
unchanged.

See [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §5
(selection rules documented; recognized credential stores remain excluded)
and §23 (security validation keeps covering the name-based exclusions), and
the [implementation roadmap](../../../../docs/product/implementation-roadmap.md)
track rules.

## Non-Goals

- No changes to the name-based exclusions of recognized credential stores
  and files.
- No masking or redaction of gate output, findings or reports: committed
  secrets are project content; a configured secret-scanning gate is the
  mechanism that reports them.
- No configuration surface for selection strictness or content filters.
- No changes to snapshot identity, budgets, workspace management or any
  other capture behavior.
