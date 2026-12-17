# Track T — Target selection architecture

**Status** — Decisions for [T01 and T02](../product/target-selection-roadmap.md).
These examples describe the intended behavior after the respective changes
merge. Each OpenSpec design owns its internal interfaces and wire formats.

## Three paths in one assessment

Suppose a snapshot contains `go.mod`, `service1/internal/auth`, `service2`,
`libs/common`, `tools/tool1` and `tools/tool2/cmd`. Only `tools/tool2` has
another `go.mod`. All paths below are relative to the repository root.

| Selected directory | Governing manifest | Default working directory for a target gate |
| --- | --- | --- |
| `.` | `go.mod` | `.` |
| `service1` | `go.mod` | `service1` |
| `service1/internal/auth` | `go.mod` | `service1/internal/auth` |
| `tools/tool1` | `go.mod` | `tools/tool1` |
| `tools/tool2` | `tools/tool2/go.mod` | `tools/tool2` |
| `tools/tool2/cmd` | `tools/tool2/go.mod` | `tools/tool2/cmd` |

The repository root bounds capture and anchors repository gates. The module
root supplies build context. The target root anchors mutations, target gates
and the reported path. A gate can set a more specific working directory
with its existing relative `scope`. Commands retain their declared arguments
and may inspect other captured files. Choosing a directory provides no
process isolation.

## T01 — Bind a configured directory

1. Resolve the effective document and capture once under the
   [Track S guarantees](source-workspace-architecture.md). Local and Git
   sources use the same path rules. Retain the selected tree's layout.
2. Keep discovery deterministic and tool-free. Go advertises eligible
   module roots with their existing IDs. Do not enumerate every directory
   or infer services from package names, `cmd` or `main.go`.
3. Bind every declared language/path pair. Preserve exact matches. Let the
   registered language module resolve a directory within a discovered
   project when supported. Keep exact matching for languages without this
   capability. Share binding between engine preparation and backend review.
4. For Go, walk from the requested directory toward the repository root
   by whole path components. The closest eligible `go.mod` wins, including
   one in the directory itself. Retain the configured ID, selected path
   and owning module's facts. Reject a missing owner, an invalid nearer
   manifest or an unsafe path. Preserve discovery exclusions and errors.
   A service may have Go files only in child packages.
5. Apply existing single-target selection, gate authorization, baseline
   and scenario rules. Bind replay and evidence to the selected directory
   and captured revision. Keep user-visible module facts and target path
   distinct in the report.

### Filtered inputs

Never search the live checkout, parent directories outside the source or
excluded subtrees to compensate for a missing manifest. Preserve S03's
failure when filtering removes a declared module's manifest. For example,
excluding `tools/tool2/go.mod` while retaining the root manifest must not
silently assign the tool to the root module.

The T01 design must demonstrate how it establishes the nearest boundary
without widening capture. One option is to check selection coverage for
each possible manifest between target and owner using the existing source
selection rules. If coverage is uncertain, fail before native work and
explain which selection needs review. Test both a directly included service
with its root manifest and a deep include that could hide an intermediate
module. Preserve source safety filters, link checks and storage limits.

### Build and evidence

Keep module-specific decisions in the Go implementation. Carry the owning
root separately from the target path through a language-neutral contract.
Distinguish a known repository-root owner from absent metadata. Keep internal
facts out of public reports unless explicitly approved.

| Operation | Anchor |
| --- | --- |
| Go version, dependency preparation, vendor, local replacements and module ignore patterns | Owning module |
| Package compilation including tests, without running tests | Selected directory using `./...` and its imports |
| Added files, replay and expected evidence | Selected directory |
| Package-relative and module-prefixed Go test locations | Owning module plus the package suffix |
| Working-directory-relative diagnostics | Directory of the command that produced them |

Keep `GOWORK=off`, existing cache policy and containment checks. Dependency
preparation may still cover the module. A broken sibling outside the selected
package tree and import graph must not be compiled by the mutation check.
Explicit repository gates can still fail the baseline. Unrelated errors
never establish detection.

For module `example.org/platform`, a diagnostic for package
`example.org/platform/service1/internal/auth` and file `auth_test.go`
resolves to `service1/internal/auth/auth_test.go` exactly once, even when
the gate runs below `service1`. Test the same mapping for a nested module.

## Selection policy

T02 adds two optional top-level YAML v1 fields. `allow_custom_targets` is a
boolean. Preserve omission until the effective target list is known.
`target_gates` uses the existing gate schema and defaults to an empty list.

| Effective `targets` | `allow_custom_targets` | List and ID selection | Additional paths |
| --- | --- | --- | --- |
| Missing or empty | omitted | Discovered modules | Allowed |
| Missing or empty | `true` | Discovered modules | Allowed |
| Missing or empty | `false` | Discovered modules | Denied |
| Nonempty | omitted | Declared targets | Denied |
| Nonempty | `true` | Declared targets | Allowed |
| Nonempty | `false` | Declared targets | Denied |

A path matching an eligible target exactly always selects that target,
including its ID and additional checks. When restricted, reject every other
path, including descendants. When allowed, resolve other paths through the
language module. Do not inherit gates from ancestors. Enabling custom paths
does not expand the list, change implicit selection or bypass invalid
declarations. Reject ambiguous language ownership. Define stable custom IDs
and collision handling in T02 so no generated ID can acquire another
target's gates.

### Gate composition

Run these groups in order for baseline and each validated scenario,
preserving declaration order within each group.

| YAML | Applies to | Base for `scope` |
| --- | --- | --- |
| `gates` | Every assessment | Repository root |
| `target_gates` | Every selected target, including discovered and custom | Target root |
| `targets[].gates` | Only the matching declaration | Target root |

Validate adapters and gate definitions, reject duplicate names within any
effective set and require at least one effective gate for execution.
Authorize only bound commands. Never move repository gates to a service
or synthesize missing checks.

For example, the following proposed configuration runs vet in every selected
directory and adds tests for the named service.

```yaml
version: 1
allow_custom_targets: true
target_gates:
  - name: vet
    executable: go
    args: [vet, ./...]
    adapter: text
    findings: stderr
    timeout: 2m
    success: {exit_codes: [0]}
    blocking: {exit_codes: [1]}
targets:
  - id: api
    language: go
    path: service1
    gates:
      - name: tests
        executable: go
        args: [test, ./...]
        adapter: text
        findings: stdout
        timeout: 2m
        success: {exit_codes: [0]}
        blocking: {exit_codes: [1]}
```

## T02 — CLI and Web

| Proposed command | Result with the example above |
| --- | --- |
| `gateproof scan --target api` | Vet and tests in `service1` |
| `gateproof scan --target-path service1` | Same ID, checks and report identity |
| `gateproof scan --target-path service1/internal/auth` | Vet in the package directory |
| `gateproof scan --target-path tools/tool2/cmd` | Vet under the nested module |
| `gateproof scan ./service1` | Changes the source root. Parent files are unavailable |

Keep `--target ID` and `--target-path PATH` mutually exclusive. Resolve paths
relative to the captured project for both local and Git inputs. Preserve
noninteractive selection, configuration errors, remote trust checks and
clean JSON stdout. Show the resolved context and effective gate directories
in human-readable output before execution.

Web inspection remains configuration-neutral. Validation of the active
repository or replacement YAML returns eligible targets and the computed
permission. Offer list selection and, when allowed, a relative path field
with server validation. Show the resolved directory, language, manifest
and gate working directories before launch. Give actionable errors without
disclosing host paths. Changing the revision, configuration or selection
invalidates review. Discard stale responses.

The backend independently enforces the same policy for review and launch.
Bind the selector, effective target, module, gates, settings and snapshot to
the reviewed operation. Recheck before handing off to the runner. A client
cannot override the computed permission. Replacing the document can change
this setting, so server command and source policies remain independent.

## Starting points for the OpenSpec designs

- T01 — [eligibility and gate binding](../../internal/engine/project.go),
  [Web review](../../internal/backend/review.go), [language contract](../../internal/language/module.go),
  [Go discovery and placement](../../internal/language/golang/module.go),
  [native checks](../../internal/language/golang/native_tools.go) and
  [source selection](../../internal/source/scope.go). Reconcile exact-path
  binding and whole-module compilation requirements with directory targets.
- T01 — trace [gate metadata](../../internal/engine/engine.go) into
  [Go test locations](../../internal/gates/gotest.go). Update the existing
  target-root diagnostic scenario to distinguish all three roots. Check
  [replay identity](../../internal/mutation/plan.go) and report compatibility.
- T02 — follow [strict YAML parsing](../../internal/config/config.go),
  [scan options](../../cmd/gateproof/scan.go), [OpenAPI](../../api/openapi.yaml)
  and [Web validation](../../web/src/setup/useConfiguration.ts) through
  review, authorization and launch. Cover repository and replacement YAML,
  generated clients, mock fixtures, CLI help and translated diagnostics.
