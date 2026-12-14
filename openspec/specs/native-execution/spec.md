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
