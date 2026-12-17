# native-execution Specification

## Purpose

Run approved commands on a trusted host with explicit limits and observable outcomes for gates and toolchain checks.

## Requirements

### Requirement: Trusted native execution
Native execution SHALL require authorization from the host caller independent of project input. Before the first command in an assessment the system SHALL issue one localized warning that commands run directly on the host without container isolation, that internal Go operations may fetch toolchains and dependencies from the public Go module proxy, and that a trusted environment is required. A project SHALL NOT grant trust or suppress the warning.

#### Scenario: An authorized assessment begins
- **WHEN** an authorized assessment probes a toolchain and then runs two gates with Russian selected
- **THEN** the caller receives one Russian warning before the probe and no duplicate warning for the gates

#### Scenario: Missing authorization
- **WHEN** only the captured configuration requests a command
- **THEN** no native command starts without host authorization

#### Scenario: Warning discloses remote fetches
- **WHEN** the localized native execution warning is rendered in any supported locale
- **THEN** it mentions that toolchain and dependency fetches from the public Go module proxy may occur during the assessment

### Requirement: Controlled invocation
Each command SHALL use an approved executable and argument vector, a contained working directory, closed input and an explicit environment with private writable home and temporary storage. The runner SHALL NOT inherit ambient credentials, agent sockets, extra open handles or command search paths from the parent or project. Operational logs and diagnostics SHALL exclude raw arguments, environment values and tool output.

#### Scenario: Host and workspace supply conflicting inputs
- **WHEN** the workspace contains a namesake tool and the parent environment contains a synthetic token, an agent socket and an untrusted search directory
- **THEN** the approved host tool runs without those values or access through inherited handles
- **AND** synthetic markers in arguments, environment and output are absent from operational logs and error messages

#### Scenario: Invalid request
- **WHEN** the program or arguments are unauthorized, the working directory is missing or linked outside the copy, or a required limit is nonpositive
- **THEN** execution fails before starting a process

### Requirement: Bounded capture
Each invocation SHALL enforce a single byte limit across standard output and standard error, preserve bytes separately in each stream and account for any selected findings file within the same limit. Overflow SHALL stop active work and return an explicit incomplete result. A truncated prefix SHALL NOT be accepted as complete output.

#### Scenario: Exact limit
- **WHEN** a process emits three stdout bytes and five stderr bytes with an eight-byte limit and no findings file
- **THEN** both streams are retained verbatim and the output fits

#### Scenario: Concurrent output exceeds the limit
- **WHEN** concurrent writes to the two streams exceed the combined budget
- **THEN** the process is stopped and the retained stream bytes together stay within the limit
- **AND** the caller can distinguish overflow from a normal exit and a timeout

### Requirement: Bounded process lifetime
The runner SHALL enforce the earlier of the command deadline and assessment deadline and honor cancellation. It SHALL stop remaining processes under its supervision, reap its direct child and close I/O before releasing command resources on every exit path. Failure to establish supervision SHALL prevent execution. Failure to finish cleanup SHALL be reported within a bounded wait.

#### Scenario: Interrupted process with a child
- **WHEN** a command with a running child is cancelled or exceeds its deadline
- **THEN** both processes stop, output collection finishes and the caller receives the interruption cause

#### Scenario: A child outlives the command
- **WHEN** the direct process exits and its child still holds a pipe open
- **THEN** the runner stops the child and finishes collecting output without waiting indefinitely or leaving background work

#### Scenario: Cancellation before launch
- **WHEN** cancellation is already observable at launch
- **THEN** no process starts and the caller receives the cancellation

### Requirement: Local assessment containment

Native assessment SHALL exclude ambient descriptors from probes and gates
and SHALL prevent scratch or cache writes to the original local project.

#### Scenario: Inherited descriptor
- **WHEN** the CLI inherits a nonstandard open handle
- **THEN** no native tool inherits the handle and the normal result is unaffected

#### Scenario: Unsafe local storage
- **WHEN** the configured temporary directory lies inside the original or a writable cache overlaps it directly or through a link
- **THEN** execution fails before writes to the original, including creation of missing descendants
- **AND** safe external cache reuse and independent temporary allocations still work

### Requirement: Gate command environment

Gate commands SHALL receive no environment values from their request.
Only the trusted host composition SHALL supply a fixed set of cache and
offline-policy environment values, and every gate command SHALL receive
exactly those values in addition to its private home and temporary
storage. Project input SHALL NOT influence them, gate commands SHALL NOT
inherit the parent environment, and the values SHALL be absent from
operational logs and diagnostics.

#### Scenario: Gate request carries environment values
- **WHEN** a gate request supplies environment values
- **THEN** execution fails before starting a process

#### Scenario: Composition-supplied gate environment
- **WHEN** the trusted host composition supplies gate environment values and a gate runs
- **THEN** the command receives exactly those values in addition to its private home and temporary storage, and nothing from the parent environment
- **AND** the values are absent from operational logs and error messages

#### Scenario: Reserved key in the gate environment
- **WHEN** the supplied gate environment names a reserved key such as the home directory, the search path or the temporary directory
- **THEN** execution fails before starting a process

#### Scenario: Project declares gate environment values
- **WHEN** the captured project configuration declares environment values for a gate
- **THEN** the configuration is rejected before any command runs

### Requirement: Gates do not fetch dependencies

Gate commands SHALL run with dependency resolution settings that forbid
network fetches. A gate that cannot complete because a required
dependency is unavailable SHALL fail without downloading, and its result
SHALL follow the gate's declared criteria without counting as detection
of an injected defect.

#### Scenario: Dependency missing during a gate
- **WHEN** a gate command needs a dependency that is not available locally
- **THEN** the gate run is unsuccessful with the tool's own diagnostic, no download occurs, and the result is classified by the gate's declared success and blocking criteria

#### Scenario: Baseline and scenario gates share the policy
- **WHEN** the same gate runs on the baseline and on a mutated workspace
- **THEN** both runs receive the same dependency resolution settings

### Requirement: Streamed disposable command copies
Internal commands SHALL receive exclusive ownership of the already streamed, verified private copy of the caller's current regular files, including any applied mutation, with bounded payload memory. Command writes SHALL remain disposable under the existing cache policy. The caller SHALL lose access during use. Only after process termination and verified disposal SHALL a fresh copy be streamed and verified in the same slot before caller access resumes.

#### Scenario: Validation writes to its copy
- **WHEN** validation reads the applied additions and repairs a manifest
- **THEN** the additions are visible during validation and neither the repair nor generated files reach the caller or subsequent gates

#### Scenario: Internal copy fails
- **WHEN** an unsafe entry, cancellation or write failure interrupts copying
- **THEN** the command never starts, partial resources receive cleanup and any cleanup failure remains visible separately from the original failure

### Requirement: Command storage lifetime
Command scratch and writes SHALL remain charged through process termination and disposal. Only authorized cache effects may persist as reusable files.

#### Scenario: Probe and dependency download
- **WHEN** a version probe and dependency download run with one slot and edit project files
- **THEN** each sees the captured input in a separate directory, at most one working tree exists at once and later offline gates retain authorized cache access

#### Scenario: Failed restoration
- **WHEN** disposal or reconstruction fails after successful command exit
- **THEN** execution reports an operational failure, no stale workspace resumes and that command supplies no detection evidence

### Requirement: Diagnostic identity after restoration
Internal validation SHALL preserve the repository-relative identity of diagnostics across generation changes. Absolute filenames SHALL match only the issuing command's exact private root and a contained regular file in the verified restored input. Classification SHALL NOT access retired directories.

#### Scenario: Compiler diagnostics
- **WHEN** a validation command removes an addition after producing a diagnostic for it
- **THEN** the caller resolves that diagnostic against the restored verified mutation and no command edits reach gates

#### Scenario: Retired absolute filename in a nested module
- **WHEN** a compiler reports an absolute filename for a planned addition under its invocation root and that tree has been removed
- **THEN** the diagnostic matches the same mutation file as its module-relative spelling without duplicating the module prefix

#### Scenario: Untrusted diagnostic filename
- **WHEN** a diagnostic uses traversal, a sibling with a similar prefix, a different invocation root or a file absent from the restored input
- **THEN** classification fails without attributing the diagnostic to the mutation
