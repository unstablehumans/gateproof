# Design

## Context

See [the proposal](proposal.md) and Track T architecture. Today `engine.Eligible` indexes detected targets by language and exact path. Both assessment preparation and `internal/backend/review.go` use it. Go discovery returns module roots, while native tools, package placement and gate enrichment assume the selected path is also the module directory. Mutation plans and reports already anchor files at the selected path.

## Goals / Non-Goals

Keep one deterministic resolution for the same document and snapshot across CLI, Web and the runner. Preserve Track S isolation, single-slot progress and existing module-root behavior. Avoid a second source walk, new public fields, directory enumeration and implicit command changes.

## Decisions

### Resolve declarations after discovery

Keep the exact index, duplicate rejection and empty-declarations fast path. Extend shared binding with context, workspace, registry and a read-only file selection predicate. Validate every declared directory component with contained, link-rejecting access before accepting a match. Keep exact matches first, including the existing empty internal root path and YAML `.` equivalence.

On a miss, ask the registered module through an optional language-neutral directory resolver. Supply only same-language candidates, indexed by canonical directory, and the declared path. The resolver returns an owning candidate or an error. Modules without the capability keep exact matching. This avoids applying ancestry rules to every language or changing every implementation of the required module interface. Check cancellation while binding and preserve the original error category.

Go checks components against discovery exclusions and walks upward by whole components, stopping at the first discovered owner. Discovery still rejects malformed eligible manifests. Reject a present unusable manifest in the workspace before ascending. Do not require direct Go files in a service directory. Prefix matches such as `tools/tool2` and `tools/tool20` are unrelated.

Clone the owner's facts and set the configured ID and target path. For a derived target record the owning directory in reserved internal metadata `project_root`, using `.` for a known root. A shared accessor falls back to the target directory for existing exact cases. Validate the owner as a contained ancestor. Never accept this metadata from YAML. The existing plan comparison includes metadata, and the report allowlist omits the private key. This avoids a replay schema change and prevents one sibling from mutating another's facts.

### Prove that selection permits each possible boundary

Reuse the component selection logic in `internal/source/scope.go` via a pure file-coverage predicate built once from the effective scope. Share the matcher through a neutral package if needed to preserve package dependencies. Evaluate a possible file using file semantics. A directory visited solely to reach a selected descendant does not imply its other files were selected. This check neither requires nonexistent files as includes nor alters capture.

At each directory below the first discovered owner, including the target, require coverage of its possible `go.mod` before accepting absence. Stop at an exact owner even if ancestors above it were excluded. Keep mandatory filters and regular-file-only snapshot semantics. Never follow links, query excluded trees or consult a host parent. An excluded or uncovered candidate fails binding even if it might never have existed. Surface a source configuration diagnostic in CLI and the existing safe invalid configuration response in Web.

| Selection | Target | Result |
| --- | --- | --- |
| Include `go.mod` and `service1` | `service1` | Root owner if the service has no module |
| Include `go.mod` and `services/api` | `services/api` without its own manifest | Reject the gap at `services/go.mod` |
| Include `go.mod` and `services` | Same directory | Accept the nearest owner if no exclusions hide a boundary |
| Exclude `tools/tool2/go.mod` | `tools/tool2/cmd` | Reject fallback to root |
| Include only `tools/tool2` with its manifest | `tools/tool2/cmd` | Nested owner |

### Separate operation roots

- In `internal/language/golang/native_tools.go`, use the owner for manifest reads, version requirements, toolchain probing, dependency download, vendor choice and local replacement containment. Preserve cache policy, disposable inputs and `GOWORK=off`. Supply owner dependency facts to applicability.
- Keep compilation in the target directory using the existing compile-only `./...` command and test sources. Resolve relative compiler diagnostics against the issued working directory and absolute ones against the recorded workspace root. Retain containment checks and fail closed on unclassifiable paths.
- In `packageConflict`, check placement under the target, evaluate ignore rules relative to the owner and check intervening module boundaries up to that owner. Preserve existing source collision checks. Keep planning, replay, expected evidence and public target identity relative to the selected service.
- Preserve `BindGates` order and scope rules. In `withModuleMetadata` pass the resolved owner as `Gate.ModuleRoot`. Keep the go-test adapter independent of Go discovery. Package-derived paths start at the owner, command-relative locations at gate scope. Retain fallback for unrelated packages. Running all commands from the module root would broaden `./...` and change user gates.

### Keep review and execution consistent

Inspection stays provisional. Repository and replacement YAML validation use the shared binder over the selected snapshot at the inspected SHA. Return only eligible configured IDs and paths. Preserve existing clear-and-revalidate recovery for a stale selection. Launch rechecks the existing source binding, document, selected ID and authorization. The runner derives the same owner from the handed-off snapshot and document. A client cannot supply an owner. No API, UI control or stored report migration is required.

## Risks / Trade-offs

- Narrow includes can hide a boundary → document the conservative failure and show how to include a common ancestor with safe sibling exclusions.
- Module-wide dependency preparation can still fail, and explicit repository gates may inspect siblings → document both limits and test separate preparation, baseline and validation outcomes.
- Two services may share names or package suffixes → test sibling findings, trimmed frames, nested modules and replay rejection across target identities.

## Migration Plan

Ship binding, Go operations, evidence handling, backend integration and bilingual guides together after planning approval. Existing module-root configurations keep their behavior. A rollback requires switching new directory declarations back to module roots or removing them before using an older binary. No persistent data migration is needed.
