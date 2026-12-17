# Track S target architecture for sources and workspaces

**Status** — Design direction for S01–S04. The [roadmap](../product/source-workspace-roadmap.md)
defines scope, order and performance measurements. The [architecture
overview](architecture.md) describes the implementation. Check the current
code and [OpenSpec capabilities](../../openspec/specs) before planning each
increment. This document does not approve any implementation or change
the [product requirements](../product/gateproof-mvp-requirements.md).

The primary user runs the CLI against a local checkout. Once capture
finishes, the developer can edit or remove that checkout without changing
what any gate sees. Remote Git uses the same assessment lifecycle.

## What must stay identical

Every baseline gate starts with the selected snapshot files. Every gate
for a scenario starts with those files plus the exact operations validated
for that scenario. Only the results of a gate cross its workspace boundary.
The trusted dependency caches have a separate lifetime and policy.

```mermaid
flowchart TD
    Client[CLI or Web] --> Engine[Assessment engine]
    Engine --> Session[Source session]
    Session --> Config[Resolve configuration and source scope]
    Config --> Snapshot[Immutable disk snapshot]
    Engine --> Scheduler[Scenario scheduler]
    Scheduler --> Pool[Assessment workspace pool]
    Budget[Host resource budget] --> Pool
    Snapshot --> Pool
    Pool --> Backend[Streaming copy backend]
    Pool -.-> Native[Future native VCS backend]
    Backend --> Lease[Exclusive workspace lease]
    Native -.-> Lease
    Engine --> Planner[Mutation planner]
    Planner --> Plan[One fixed plan per scenario]
    Plan --> Replay[Apply plan]
    Lease --> Replay
    Replay --> Validation[Language validation]
    Replay --> Gate[Scenario gate]
    Lease --> Baseline[Baseline gate]
    Baseline --> Evidence[Evaluate against baseline]
    Gate --> Evidence
```

Validation and each gate use **different leases**. The arrows show data
dependencies. Execution follows the ordering below.

## Assessment lifecycle

1. **Resolve the input.** Open a source session. For Git, authorize the
   repository and pin the requested ref to its actual commit. Honor explicit
   configuration precedence. Otherwise read the repository configuration
   with the same path, credential and size controls as capture. Resolve
   source selection before traversing the project.
2. **Capture once per assessment.** Write selected regular files into a
   private staging directory outside the original. Preserve relative paths,
   reject unsafe entries and enforce acquisition limits throughout. Publish
   the snapshot only on success. Bind local identity to selected paths and
   bytes, including uncommitted changes. Use the same configuration bytes
   for selection and assessment or reject a conflicting read. A local
   capture does not guarantee an atomic view of concurrent edits during
   traversal. Close acquisition resources once the snapshot owns its data.
3. **Prepare.** Acquire a clean workspace, discover and bind the target,
   authorize gates, prepare the toolchain and dependencies once, and
   evaluate applicability. Release the workspace. Check that later gates
   need no undeclared output from this step. In particular, test manifest
   and lockfile writes during dependency preparation. Discard writes in
   disposable command copies while retaining authorized cache effects.
   Fail preparation if protected project inputs change. Let baseline
   gates judge the captured files even when a temporary repair succeeded.
4. **Run the baseline.** Acquire a fresh lease per configured gate. Preserve
   each result, including declared report files needed by adapters, before
   release. Finish the baseline before generating mutations. An unsuccessful
   baseline stops scenario execution.
5. **Validate one defect.** For each applicable scenario, render once and
   bind the plan to the snapshot, selected target and scenario version.
   Check paths, collisions and add-only preconditions before writing.
   Apply in a fresh workspace and ask the language module to check defect
   presence and project validity. Preserve INVALID for failed validation
   and distinguish operational failure and interruption. Release this
   lease before requesting any gate lease.
6. **Replay and assess.** For each gate in the scenario, acquire a clean
   workspace and apply the same plan. Verify the input binding and
   resulting changes. On mismatch, skip execution of that gate and record
   the execution failure. Never infer detection or a miss from a failed
   replay. Run gates independently, subtract baseline findings and retain
   selection order even when other scenarios finish first.
7. **Finish or interrupt.** Stop scheduling on cancellation or deadline.
   Stop supervised processes before disposing of directories. Drain leases,
   close the pool, then release the snapshot. Use a bounded cleanup context
   that survives request cancellation. Preserve the original failure and
   surface cleanup errors before terminal status.

Web inspection and review own their temporary captures. Keep the existing
launch-time check of the reviewed revision and effective inputs. Transfer
ownership of a launch capture to the admitted job exactly once. Rejection,
queue cancellation, session expiry and runner failure all need cleanup
paths. An abandoned review must not keep a working tree alive.

## Contracts and ownership

These Go sketches show boundaries. Each OpenSpec design chooses concrete
types, package placement and signatures. Keep the existing language-neutral
engine ports and containment-checked workspace wherever possible.

```go
type Source interface {
    Open(context.Context) (SourceSession, error)
}

type SourceSession interface {
    ReadConfig(context.Context) ([]byte, error)
    Capture(context.Context, SourceScope) (Snapshot, error)
    Close() error
}

type SourceScope struct {
    Include []string
    Exclude []string
}

type Snapshot interface {
    Revision() string
    FS() fs.FS
    Close() error
}
```

The source owns transport and credentials. Only the session resolves refs
or reads the original. The snapshot owns captured data and exposes a
read-only view. The assessment binds the selected scope and configuration
alongside the revision because one Git SHA can yield different selections.
A filesystem interface alone cannot enforce immutability or containment.
Keep writable handles private and preserve checked opens and path validation.

```go
type MutationPlanner interface {
    Generate(context.Context, Snapshot, Target, Scenario) (MutationPlan, error)
}

type MutationPlan interface {
    Apply(context.Context, *Workspace) error
}

type MutationValidator interface {
    Validate(context.Context, *Workspace, Target, MutationPlan) (ValidationResult, error)
}
```

The planner fixes the operations, relative paths and rendered bytes once.
Keep operation storage private. The validator needs read-only access to
affected paths and the defect predicate through the existing language
mutation contract. The engine owns the plan until the last gate finishes.
A future generator that edits existing files would record expected input
hashes and fixed replacement bytes. Replay must never call the generator.
Only additions and synthetic secrets are allowed in Track S.

```go
type WorkspacePool interface {
    Acquire(context.Context) (WorkspaceLease, error)
    Close(context.Context) error
}

type WorkspaceLease interface {
    Workspace() *Workspace
    Release(context.Context) error
}

type WorkspaceBackend interface {
    Create(ctx context.Context, snapshot Snapshot, destination string) (Allocation, error)
}

type Allocation interface {
    Root() string
    Release(context.Context) error
}
```

The workspace manager binds one pool to one snapshot and a trusted budget.
It chooses destinations, validates allocation identity, tracks ownership
and authorizes release. The backend creates a private tree and owns its
physical teardown. It cleans partial allocations on failure. A future
provider may offer a native backend at this boundary. It must keep VCS
metadata and credentials out of gate inputs and release registrations or
mounts before directory removal. Never silently retry a security failure
through a different backend.

The scheduler admits scenarios in selection order within the trusted
concurrency limit. A lease grants exclusive access for one operation.
The resource budget reserves space before allocation and releases it only
after successful cleanup. These responsibilities can live in existing
components without adding separate public interfaces.

## Resource model

```text
free --> reserved --> creating --> in use --> cleaning --> free
                        |                       |
                        +--> clean partial      +--> retire on failure
```

A slot becomes free only after verified cleanup, including partial creation.
A failed cleanup leaves its remaining allocation charged. Repeated release
must be safe. Reject foreign workspaces. Never wait for another slot while
holding one. This permits progress with a single slot.

The [native executor](../../internal/execution/native/run.go) currently
copies the caller workspace for internal commands, including Go dependency
download and validation. Count both trees while they coexist. S04 must
cover internal copies with the same slot and disk limits and avoid a
caller waiting for another slot while retaining the last one. Verify
one-slot progress and isolation of command writes through cleanup.

For streaming copy, let S be selected file bytes and K the number of active
or retiring full copies. The snapshot and these copies account for roughly
`(1 + K) * S` bytes before filesystem overhead and generated data.
Twenty-four scenarios with four gates produce 96 scenario gate executions.
With four slots, one GiB of selected files occupies about five GiB at peak
for those trees, even though the scenario gates alone copy about 96 GiB
over the run. Preparation, validation and baseline contribute additional I/O.

For planning, subtract the snapshot, live acquisition data, job caches,
scratch reservations, retained allocations and safety margin from the
trusted disk budget. Divide the remainder by the reservation for a new
slot, including expected writes. Bound admission by both available space
and the host slot cap. Avoid double-counting reserved bytes. Wait if a
running slot can free enough space. Fail explicitly if even one clean
workspace cannot fit. On observed exhaustion stop new allocations and
clean up. Arbitrary native writes can outrun monitoring. Hard quotas
require host enforcement. Account for persistent CLI caches separately
from Web job caches. Measure both peak space and cumulative bytes copied
as specified in [NFR-01 and NFR-02](../product/source-workspace-roadmap.md#non-functional-requirements).

## Architecture decision records

| Decision | Context and alternative considered | Choice and consequence |
| --- | --- | --- |
| ADR-01 · Source acquisition | Clone, checkout and switch are Git-specific operations. | Resolve a source session and capture a revision. Provider details stay outside the engine. |
| ADR-02 · Local snapshot | Reading the checkout for each gate lets later edits change the experiment. | Capture once even for Local. Pay for one extra copy to preserve a stable input. |
| ADR-03 · Disk storage | A whole-project byte map duplicates memory across workers. | Stream into private disk storage. Bound Git pack buffering and delta reconstruction too. The owner must clean partial data. |
| ADR-04 · Streaming copy | Reflinks depend on filesystem support. Overlay mounts complicate unprivileged use. | Copy regular files with bounded buffers and cancellation checks. Each use still incurs full selected-tree I/O. |
| ADR-05 · Native workspaces | Some providers may create isolated views more efficiently. | Allow provider-specific allocation and teardown if they satisfy the same snapshot, containment and cleanup guarantees. |
| ADR-06 · Mutation replay | Regenerating per gate could change the defect. | Freeze one plan and validate once. Verify reproduction on each fresh input. |
| ADR-07 · No required fork | Cloning a validation tree also carries accidental tool writes. | Reconstruct from snapshot plus plan. Any required preparation output must be explicit. |
| ADR-08 · Independent defects and gates | A batch exit code cannot attribute blocking to one defect. Shared files let gates affect each other. | Keep one defect per scenario and a clean copy per gate, accepting additional executions. |
| ADR-09 · Bounded pool | Incremental reset can miss arbitrary edits, links or generated files. | Reuse capacity and replace directories. Charge cleanup failures against the budget. |
| ADR-10 · Source scope | A target directory may depend on sibling libraries. | Select explicit repository-relative files and trees. Preserve paths, then apply exclusions and mandatory safety filters. Git may still transfer a full pack. |
| ADR-11 · Trusted limits | A repository could request more resources than the host permits. | Keep concurrency and disk ceilings under caller or operator control. Project selection cannot raise them. |
| ADR-12 · Platform priority | Developers need local execution without privileged setup. | Target Linux first, preserve macOS and isolate OS-specific code. Windows execution remains deferred. |
| ADR-13 · Automatic fixes | A silent edit or deletion does not prove detection or remediation. | Keep findings and blocking criteria unchanged. Collect outputs and discard edits with the lease. |

## Migration and verification

| Change | Entry point in the pre-track code | Evidence before moving on |
| --- | --- | --- |
| S01 | [Mutation composition](../../internal/app/composition.go) and [engine](../../internal/engine/engine.go) | Publish paired Linux measurements against `7eb57cc` in the implementation PR before merge. Exercise all 24 scenarios, invalid plans, replay mismatch and an editing gate. Use existing snapshot storage for this step. |
| S02 | [Local capture](../../internal/source/local.go), [Git pack](../../internal/source/pack.go), [workspace manager](../../internal/workspace/manager.go) and [Web review](../../internal/backend/review.go) | Verify stable identity after checkout removal, bounded capture memory, hostile paths, interrupted acquisition and queued job cleanup. |
| S03 | [Project preparation](../../internal/engine/project.go) and [configuration](../../internal/config) | Verify omitted selection preserves behavior. Prove excluded local subtrees stay unread and included siblings retain relative paths. Test changed configuration and moving refs. |
| S04 | [Scheduler](../../internal/engine/engine.go) and [workspace ownership](../../internal/workspace/manager.go) | Exercise one-slot progress including internal commands, parallel isolation, exhaustion and failed disposal. Compare Linux timing, memory, disk and I/O with the baseline. |

Use the [roadmap sequence](../product/source-workspace-roadmap.md#sequence)
to identify the next eligible change. Document refinements in its OpenSpec
design. Update the implementation overview when behavior ships and keep
this decision record aligned with reviewed changes in direction.
