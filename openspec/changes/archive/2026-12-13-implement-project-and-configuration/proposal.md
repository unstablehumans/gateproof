# Proposal

## Why

GateProof has an assessment engine and language contracts, but it cannot yet identify the project revision, resolve a Go target or validate user-defined gates from YAML. Roadmap change 02 gives the shared engine reproducible, validated inputs before native execution arrives in change 03.

## What Changes

- Load a versioned configuration from an explicit file or the project's `.gateproof.yaml`. Provide an embedded starting template and structured validation errors. Cover targets, gates, scenario selection, limits, reporting and locale (MVP §§6, 9–10, 13, 21).
- Capture a read-only local selection including uncommitted changes, or resolve a remote Git ref to a commit. Retain the source identity and enforce file, network and resource boundaries (§§5, 18, 23).
- Discover Go modules and their metadata through the existing language registry. Exercise toolchain preparation, applicability and mutation validation with injected toolchain responses (§§4, 7).
- Resolve exactly one target and its effective gates against the captured project. Reject invalid input before baseline or mutation (§§4, 8–9).

## Capabilities

### New Capabilities

- `configuration` covers YAML selection, validation, defaults, gates and scenario filters.
- `project-sources` covers local snapshots, remote Git revisions, source identity and safe acquisition.

### Modified Capabilities

- `language-modules` gains Go discovery and Go-specific behavior behind the existing contract.
- `assessment-engine` gains preparation rules for binding configured targets and gates to a single captured revision.

## Impact

Depends on archived change 01, `bootstrap-core-architecture`. Reuse its language and adapter registries, catalog queries, gate validation, workspace view, localization and engine ports. Add shared configuration and source packages, extend composition and preparation, and update architecture documentation and tests. Review any new Git dependency against the existing import boundaries.

The agreed split assigns both source providers to 02 and workspace lifecycle to 03. See [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) and the [implementation roadmap](../../../../docs/product/implementation-roadmap.md).

## Non-Goals

- No native processes, installed toolchain probes, dependency downloads, workspace manager or gate runner (03).
- No end-to-end assessment, new commands, concrete adapters, catalog entries or report rendering (04–07).
- No Web or backend workflows, private credential management, server policy implementation, additional languages or multi-target runs. No change to approved product requirements.
