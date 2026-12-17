# project-sources Specification

## Purpose

Provide a reproducible, bounded view of a local project or a remote Git revision without modifying the original project.

## Requirements

### Requirement: Local working tree snapshot

The system SHALL capture selected regular files from the current or specified directory, including selected modified and untracked sources. It SHALL preserve the original tree and derive a stable snapshot ID from the selected relative paths and contents.

#### Scenario: Local changes without a commit
- **WHEN** a selected source has uncommitted edits and a new selected file is untracked
- **THEN** the snapshot contains both current contents and the original files and repository state remain unchanged

#### Scenario: Reproducible identity
- **WHEN** two directories contain identical selected names and bytes with different timestamps
- **THEN** their snapshot IDs match
- **AND** renaming or editing a selected file changes the ID

### Requirement: Documented selection boundaries

The system SHALL document its selection rules, exclude repository administration data and recognized secret and credential files, and prevent links, special files, traversal or conflicting paths from introducing unintended content. Project input SHALL NOT override these boundaries. File contents SHALL NOT be analyzed for secret-like patterns: committed content is project material and never aborts capture.

#### Scenario: Sensitive inputs excluded
- **WHEN** a local tree includes source files, Git metadata, environment files, private keys and host credential stores
- **THEN** only permitted files enter the snapshot and excluded contents do not appear in diagnostics

#### Scenario: Source names resemble credential files
- **WHEN** selected local or Git sources include `internal/env/env.go`, `credentials.go` and `secrets.go` alongside `.env.local` and `credentials.json`
- **THEN** the source files remain eligible and the two sensitive files are excluded

#### Scenario: Secret-shaped content is captured as project material
- **WHEN** a selected file's contents contain strings that resemble API keys, passwords or private key material
- **THEN** the file is captured like any other selected file and no capture error names its contents

#### Scenario: Unsafe entries
- **WHEN** a local link points outside the source or a Git tree contains an escaping path
- **THEN** no outside content is read or written and no unsafe entry is made available

### Requirement: Remote revision identity

The system SHALL resolve a permitted public HTTPS Git source at its default revision, a branch, a tag or a full commit SHA. It SHALL capture the selected tree and actual commit SHA together, without modifying the remote or executing repository code.

#### Scenario: Ref pinned to a commit
- **WHEN** the default ref, a branch, an annotated tag and a commit SHA point to the same commit
- **THEN** each yields the same selected content and commit SHA even if the branch moves after capture

#### Scenario: Invalid reference
- **WHEN** the requested ref is ambiguous, missing or does not resolve to a commit
- **THEN** acquisition fails without falling back to the default branch

### Requirement: Restricted Git access

Remote reads SHALL enforce trusted protocol, host and destination constraints on every connection and prevent server-side request forgery. They SHALL reject embedded credentials and SHALL NOT use ambient credentials, follow redirects, invoke helpers, run hooks or fetch submodules.

#### Scenario: Disallowed destination
- **WHEN** a source uses a local transport, URL credentials, a forbidden host or an address outside policy
- **THEN** acquisition fails before contacting the prohibited destination and diagnostics omit credentials

#### Scenario: Redirect or changed resolution
- **WHEN** a permitted endpoint redirects or a later connection would resolve to a prohibited address
- **THEN** no request reaches the new destination and acquisition cannot return a partial snapshot

### Requirement: Bounded acquisition

Source acquisition SHALL enforce trusted time, entry and byte limits during reading and expansion. Failures and cancellation SHALL release acquired resources and return no usable partial source.

#### Scenario: Oversized source
- **WHEN** the transfer, expanded data or file count exceeds its configured ceiling
- **THEN** acquisition stops with a limit error and discards the partial result

#### Scenario: Interrupted capture
- **WHEN** a source read fails, times out or is cancelled
- **THEN** capture preserves the failure cause, releases resources and provides no snapshot

### Requirement: Server-authorized Git reads

Web capture SHALL require an exact operator-authorized HTTPS repository
and apply the existing destination and size policy to every read. Only
the matching private repository SHALL receive its explicit server-side
read-only credential. Acquisition SHALL expose no write operation.

#### Scenario: Anonymous and private capture
- **WHEN** an approved public repository and an approved private repository on the same host are captured
- **THEN** only private upload-pack requests carry that repository's credential
- **AND** neither the snapshot nor diagnostics include the credential

#### Scenario: Denied access
- **WHEN** an unlisted path, embedded credential, redirect, forbidden destination, invalid ref, oversized pack or rejected credential is encountered
- **THEN** capture fails without credential forwarding, alternate identity or partial success

### Requirement: Consistent source session
A session SHALL support reading the default configuration before capture under the same safety and acquisition controls. The published input SHALL agree with any such read, including absence. Explicit configuration SHALL retain precedence.

#### Scenario: Repository configuration drifts
- **WHEN** Local observes a different configuration, presence or absence during capture than during the preliminary read
- **THEN** it rejects the conflicting capture and releases staging without starting assessment commands

#### Scenario: A tag moves
- **WHEN** a permitted tag changes after resolution
- **THEN** configuration, files and reported commit all use the originally pinned commit or acquisition fails closed

### Requirement: Private disk publication
Local and Remote Git SHALL publish only complete private disk snapshots outside the original, with read-only access independent of acquisition resources. Capture SHALL stream payloads with bounded memory and preserve existing identity and selection rules.

#### Scenario: Checkout disappears
- **WHEN** the developer removes the checkout after capture including modified and untracked inputs
- **THEN** concurrent readers still see the captured bytes and the same path-and-content ID as before the storage change

#### Scenario: Staging fails
- **WHEN** an unsafe path substitution, short write, disk error or cancellation interrupts capture
- **THEN** no snapshot is published and cleanup attempts cover all partial data with failures reported alongside the cause

### Requirement: Bounded Git reconstruction
Remote Git SHALL bound payload memory independently of transfer, inflated object and delta result sizes. It SHALL enforce cumulative transfer and expansion budgets throughout acquisition, including pending instructions, reconstructed objects and selected bytes.

#### Scenario: Chained resolution
- **WHEN** a valid pack combines forward reference deltas and offset deltas
- **THEN** the selected files match the pinned commit without retaining pack or object bodies in memory beyond bounded buffers

#### Scenario: Invalid expansion
- **WHEN** the stream is truncated, a base cannot resolve, a copy exceeds its base, expansion exceeds budget or cancellation occurs during reconstruction
- **THEN** acquisition stops, closes the transport and attempts removal of all temporary data without exposing credentials or a partial tree
