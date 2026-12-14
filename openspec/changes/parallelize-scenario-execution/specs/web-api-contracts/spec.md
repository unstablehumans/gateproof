# Spec Delta

## MODIFIED Requirements

### Requirement: Project and configuration review

The contract SHALL support registered languages, the built-in versioned
catalog, authorized Git inspection, target discovery, command-free template
retrieval and validation of versioned YAML. It SHALL expose effective
selection and server limits for review, including the effective scenario
concurrency. Inspection and validation SHALL have no execution side effects.

#### Scenario: Pinned source and target

- **WHEN** an authorized public or pre-approved private repository is inspected with a branch, tag or SHA
- **THEN** the result identifies the resolved commit, target candidates and repository configuration availability
- **AND** launch binds one eligible target to that revision or fails if the reviewed input is stale

#### Scenario: Explicit input and selection

- **WHEN** an explicit document and selection override are supplied alongside a repository default
- **THEN** validation uses only the explicit document with the requested profile, category and ID filters replacing its selection
- **AND** the response identifies the effective scenario IDs, catalog version and capped limits

#### Scenario: Language capabilities change

- **WHEN** an example adds another registered language identifier
- **THEN** capability and target records accept it without changing their schemas
- **AND** an unsupported target has an explicit error code

#### Scenario: Rejected inputs

- **WHEN** a request includes a forbidden source, embedded credential, disallowed command, malformed YAML or ambiguous launch target
- **THEN** the contract defines a rejection with no queued assessment or fallback to another configuration

#### Scenario: Effective scenario concurrency

- **WHEN** review resolves limits for launch under an operator policy that sets the scenario concurrency to four
- **THEN** the response reports four as the effective scenario concurrency and a launched run executes with that limit

### Requirement: Assessment lifecycle

The contract SHALL define asynchronous creation after native execution
acknowledgment, status and cancellation. Status SHALL distinguish all
shared assessment states and expose baseline, progress as the ordered set
of active scenarios with completed and total scenario counts, bounded
masked logs, expiry, sequence and report availability. A cancellation
request SHALL preserve the actual state until termination is confirmed.

#### Scenario: Reviewed configuration changes

- **WHEN** validation resolves one target and all inputs for launch
- **THEN** it returns a session-bound prospective assessment ID without creating a run
- **AND** a permitted change to the YAML, selection or effective limits before launch requires 409 and a new review

#### Scenario: Launch and queue refusal

- **WHEN** a reviewed launch is accepted
- **THEN** the caller receives 202 with an assessment ID and initial snapshot
- **AND** missing acknowledgment and queue saturation have distinct failure responses without automatic launch retries

#### Scenario: Launch response is lost

- **WHEN** an accepted launch loses its response
- **THEN** the caller can retrieve status and request cancellation using the previously issued ID
- **AND** an identical explicit retry returns the existing snapshot without queueing another run

#### Scenario: Baseline failure

- **WHEN** the baseline fails
- **THEN** the terminal snapshot identifies BASELINE_FAILED with separate baseline outcomes and no mutation results

#### Scenario: Multiple active scenarios

- **WHEN** a running assessment reports three scenarios in flight and two completed
- **THEN** status lists the three active scenario IDs in selection order with completed and total counts that track completions

#### Scenario: Cancellation races completion

- **WHEN** cancellation is repeated after the run has already terminated
- **THEN** the response preserves the terminal outcome and report availability

#### Scenario: Interrupted run

- **WHEN** a run ends in FAILED, CANCELLED or TIMEOUT
- **THEN** the snapshot distinguishes an available partial report from an unavailable report
- **AND** requesting a pending or unavailable report returns a conflict with a distinct reason
