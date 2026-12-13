# Spec Delta

## ADDED Requirements

### Requirement: Native gate execution facts
The runner SHALL execute the prepared command in the effective scope of the gate's own copy and retain its identity, duration, separate streams, termination reason and exit code when available. It SHALL retain a verified tool version when supplied and indicate when it is unknown. It SHALL NOT run undeclared gates or guess version commands.

#### Scenario: Repository and target scopes
- **WHEN** a repository gate and a gate scoped to a subdirectory of the selected target run
- **THEN** each observes the corresponding prepared directory in its own copy and receives its exact arguments including empty strings, spaces and shell metacharacters
- **AND** no additional gate or implicit version probe runs

#### Scenario: Normal nonzero exit
- **WHEN** an approved command produces parseable output and exits normally with a declared blocking code
- **THEN** the adapter receives the selected input and the result retains the actual code for criteria evaluation
- **AND** the code alone provides no evidence of detection

### Requirement: Declared findings input
Only the selected findings source SHALL be provided for normalization. Stream selection SHALL preserve stream identity. File selection SHALL require a new regular file inside the effective working directory, reject links and pre-existing destinations and enforce the remaining output budget. The original captured streams SHALL remain separate from adapter input.

#### Scenario: Stream selection
- **WHEN** both streams contain findings and the source selects stdout, stderr or both
- **THEN** the adapter sees only the selected streams in their respective channels and the result retains both streams

#### Scenario: File selection in a nested scope
- **WHEN** the gate creates its declared report relative to its working directory and writes unrelated console output
- **THEN** only the report contents reach the adapter and the console output remains in the result

#### Scenario: Stale or unsafe report
- **WHEN** the report already exists before launch, is missing after exit, resolves through a link, aliases another file or is a special file
- **THEN** the gate reports an infrastructure error without normalizing the report or reading an external target

#### Scenario: Excess report bytes
- **WHEN** stdout and stderr together use six bytes of a ten-byte allowance and the report contains five bytes
- **THEN** the result records overflow and the adapter receives no partial report

### Requirement: Incomplete execution cannot supply evidence
A gate timeout, failure to start, abnormal termination, capture failure or unusable findings input SHALL leave the gate incomplete with an explicit reason and no usable findings. Only complete input from a normal exit SHALL be normalized. Adapter failures SHALL also leave the result incomplete.

#### Scenario: Finding-like text before failure
- **WHEN** a process emits apparent evidence and then times out, is terminated by a signal or exceeds its output limit
- **THEN** the result distinguishes the cause, skips normalization and matches neither success nor blocking criteria

#### Scenario: Adapter rejects completed output
- **WHEN** a process exits with a declared success code but parsing fails
- **THEN** the gate reports an adapter error and cannot establish detection or a reliable absence of findings
