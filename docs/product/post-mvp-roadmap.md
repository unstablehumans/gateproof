# GateProof Post-MVP Implementation Roadmap

## Source of Truth

Product requirements: `docs/product/gateproof-mvp-requirements.md`

MVP roadmap: `docs/product/implementation-roadmap.md`

Target: completing the deferred MVP capabilities after v0.1.0, before the language expansion (v0.2.0).

This track contains the changes moved out of the MVP by the requirements v1.1 scope reduction. They are not part of v0.1.0 and must not be implemented while MVP changes remain open.

## Phase P1 — Isolated Execution

- [ ] 15. `implement-isolated-execution` (container runner; was the scope of MVP change 03)
  Container-isolated runner with least privilege: no privileged mode, no Docker socket, no sensitive mounts, no host secret inheritance; CPU/RAM/PID/disk limits; network restriction. Restores the container-by-default posture with explicit native opt-in for trusted projects and no native Web mode (product requirements §18).

## Phase P2 — Developer Experience

- [ ] 16. `implement-interactive-tui` (was MVP change 08)
- [ ] 17. `implement-cli-distribution` (was MVP change 09)

## Phase P3 — Release Completion

- [ ] 18. `implement-downloads-and-documentation` (was MVP change 13): website Download and Documentation sections, the full documentation suite, multi-platform binaries with SHA-256 and Release Notes.
- [ ] 19. `finalize-self-hosted-mvp` (was MVP change 14): deployment instructions, hardening, proxy/trusted CA configuration, corporate authorization and the external security review.

## Milestones

- Change 15: container security posture restored; Web deployments may drop the trusted-environment-only restriction.
- Change 17: Developer Preview.
- Change 19: full self-hosted release with documentation.

## Development Constraints

- The MVP roadmap constraints apply, including one change at a time, language-agnostic architecture and automated tests for every change.
- Do not start this track while MVP changes remain open.
- Security requirements deferred by requirements v1.1 apply from change 15 onward; until then the trusted-environment assumptions of the MVP hold.
