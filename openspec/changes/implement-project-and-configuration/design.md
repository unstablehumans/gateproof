# Design

## Context

Change 01 supplies `engine.SourceProvider.Files` as a map of bytes, a workspace manager port, a registry detector, a flat gate list and an engine that selects a detected ID. The Go module returns `ErrNotImplemented`. The catalog is empty and the application has no production adapters. Architecture tests check transitive imports for concrete modules and `os/exec`.

The agreed boundary assigns local and remote sources to 02. Change 03 owns the creation and release of working copies and all native process execution. See [proposal.md](proposal.md) for the scope.

## Goals / Non-Goals

Give CLI and Web one path from source and YAML to a validated single-target assessment. Keep configuration independent of command-line flags, presentation, Go internals and process execution. Use the existing workspace port with test implementations throughout 02.

## Decisions

### 1. Separate document validation from assessment preparation

Use `internal/config` for an embedded template, reader-based decoding and typed validation. The caller supplies an explicit file separately from project-controlled data. Validate that file before acquisition when supplied. Otherwise read the default from the captured root, never by reopening the original after discovery. A missing file is an error. Template retrieval is explicit and read-only.

Use the existing YAML v3 dependency. Bound input to 1 MiB, require a single mapping and check keys, node kinds and scalar tags before typed conversion. Reject aliases, merges, explicit custom tags and trailing documents. Return a stable reason, field path and location where available. Translate through existing bundles and omit raw parser text, values and untrusted key text from diagnostics. Loose decoding could silently drop a misspelled gate.

Proposed v1 example with an illustrative adapter supplied by a test registry

```yaml
version: 1
locale: en
targets:
  - id: api
    language: go
    path: services/api
    gates:
      - name: unit
        executable: go
        args: [test, "./..."]
        scope: "."
        adapter: go-test
        findings: stdout
        timeout: 2m
        success: {exit_codes: [0]}
        blocking: {exit_codes: [1]}
gates: []
selection:
  profile: standard
  include: {categories: [], ids: []}
  exclude: {categories: [], ids: []}
limits: {timeout: 15m, output_bytes: 1048576}
report: {format: terminal}
```

- Only `version` is required at the root. Omitted lists are empty. The template shows these defaults with no target or gate. Configuration locale feeds the existing explicit/configured/English resolver. Reporting accepts `terminal` and `json`.
- Durations use positive Go duration strings. Output bytes are a positive integer per gate across both streams. Caller ceilings cap configured limits. For captured repository YAML, each unspecified ceiling defaults independently to 15 minutes or 1 MiB. An explicit caller file remains subject to the supplied ceilings. Project settings cannot change trusted acquisition limits.
- Target declarations require a nonblank ID, a registered language and a path. Use slash paths, `.` for the root and no absolute, drive-qualified, backslash, empty, dot or parent components inside paths. Apply the same rules to scopes and file locations.
- Top-level and nested gates share one shape. Only `scope` and `args` default to `.` and an empty sequence. Require nonblank command, adapter and name, string arguments, a positive timeout and nonempty lists of exit codes in 0–255. Preserve `findings` as `stdout`, `stderr`, `both` or a mapping with a single `file` relative to the gate directory. The scope must exist at preparation time. Output files can be created later. Capture and parsing belong to later changes.
- Map to the existing gate model, adding the findings source. Reuse `gates.Validate` for each repository-plus-target set. Different targets can reuse names because only one runs.
- Use catalog profile queries for `standard` and `extended`. For `custom`, start with all entries and require inclusions. Apply the include union then subtract exclusions in catalog order. Use the existing category parser and catalog lookup for every referenced ID.
- Resolve registered capabilities and require nonempty gates and scenarios before baseline. Keep the starter template structurally valid with empty registries. A successful parse alone cannot produce a runnable assessment. Use fixtures to exercise preparation without shipping adapters or scenarios.

### 2. Capture one source with its identity

Add `internal/source` and carry identity alongside the captured files through the source port and engine result. Update in-memory providers with the port. Use the existing bounded map representation and copy on delivery to a mutable consumer. Re-reading a directory or a moving ref for each scenario would make the baseline unreliable.

Treat the current directory and an explicit directory identically. Use a rooted, read-only filesystem view, reject unsafe paths and collisions, skip links and non-regular files and guard against swaps during reads. Capture the working bytes without Git checkout, index changes or host configuration. Select regular source and support files using a documented positive selection supplied by the caller. Always consider the root default configuration when needed. Hard exclusions take precedence, including VCS metadata, credential stores, environment files and private key material. Reject known secret-bearing content before publishing a snapshot. Keep language-specific file selection in modules. Use synthetic fixtures only.

Apply hidden-store exclusions to directories and files. Restrict credential filename rules to regular files with recognized names or configuration and key extensions. A content match returns a distinct error with the quoted relative path and no matched bytes, including for explicitly selected test sources.

Compute the local ID as SHA-256 over sorted slash paths and contents, each length-prefixed. Ignore timestamps and absolute locations. A Git result records its resolved commit SHA. Apply finite, trusted budgets during traversal, transfer and decompression. Proposed starting ceilings are 60 seconds, 10,000 entries, 64 MiB transferred and 128 MiB expanded per capture. Budget intermediate objects as well as selected files. Return no partial data on error and close readers on every path.

### 3. Restrict remote reads to public HTTPS Git

Use an in-process read-only Git transport and object reader. Inspect the dependency graph before adoption and pin compatible packages. Avoid a checkout, Git CLI, hooks, external filters, helpers, submodule fetches and ambient proxy or credential configuration. A direct Git subprocess would cross the execution boundary. If a candidate imports `os/exec` transitively, choose narrower transport and object packages and retain the architecture check.

Validate URL, host policy, port and addresses before access. Allow HTTPS on port 443, reject user information, query strings, fragments, redirects and non-public destinations. Use a dedicated resolver and dial only validated addresses, preserving hostname verification for TLS. Revalidate each new connection. Keep policy outside the repository. Test with injected resolution and a controlled transport without external network access.

Resolve the default HEAD or an explicit branch, tag or full commit SHA. Reject ambiguous short names and missing refs. Peel annotated tags to commits. Bind tree reads to the resolved commit, verify object integrity and reject unsafe tree entries. Apply the shared file policy before exposing content. Private server credentials belong to the backend work.

### 4. Bind configuration during PREPARING

Keep `internal/app` responsible for registry wiring. Pass validated settings through a language-neutral preparation step before baseline. Use the existing workspace manager port to materialize the captured files. Match declarations by language and normalized path, retaining the detected metadata and replacing the candidate ID with the configured ID. With no declarations use the full detected set. Reuse a single target selector for both paths and reject ambiguous IDs.

Combine repository gates and selected target gates in declaration order. Resolve each scope from its owner and verify containment and directory existence through the workspace view. Normalize to repository-relative gate scopes. Preserve target, source identity and effective settings for later reporting, keeping raw arguments out of diagnostics. Check context at blocking boundaries before classifying errors and release acquired workspaces even on cancellation. Existing direct engine tests can continue to supply assembled inputs.

### 5. Keep Go facts and validation in the Go module

Walk `Workspace.FS()` in stable order, skip links, VCS and vendor directories, and parse eligible `go.mod` files through `golang.org/x/mod/modfile` (already pinned indirectly). Derive candidate IDs from the language and directory, for example `go:.` and `go:services/api`. Normalize YAML root `.` to the empty root path in the module contract. Use the filesystem view for root directory access because `Workspace.Resolve` rejects `.` and empty file paths. Preserve module path, declared Go version, toolchain directive and dependency facts as generic metadata. Never follow replacement paths outside the workspace.

Inject a narrow Go-specific collaborator for verified toolchain facts and diagnostics. Change 02 uses controlled test responses and returns an explicit availability error when no provider is wired. A manifest cannot establish the installed version. Keep verified and declared facts separate and pass the prepared facts to applicability. Invoke the mutation defect check on the contained view, validate diagnostic paths and classify exact membership in added files. Propagate infrastructure failures separately. Reuse the contract kit with a root module fixture and retain the synthetic-language flow. The native implementation follows in 03.

## Risks / Trade-offs

- A positive file selection can omit required assets. Document the selection, exclusions and how to include support files. No filename or content rule can guarantee discovery of arbitrary embedded credentials.
- Conservative remote policy excludes private network hosts. Keep private repository authorization separate from public acquisition.
- In-memory snapshots multiply memory use when copied. Enforce limits during reads and keep the existing sequential execution model.
- The empty production catalog and absent runner prevent real assessments at this stage. Use test fixtures and verify production preparation fails explicitly.

## Migration Plan

The new YAML contract has no predecessor. Update internal providers, test doubles and architecture documentation together. Existing `version` behavior and locale contracts remain unchanged. Reverting the change requires no data migration.
