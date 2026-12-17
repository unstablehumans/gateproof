# Spec Delta

## ADDED Requirements

### Requirement: Continuous Web storage ownership
Inspection and review SHALL each budget and release their temporary capture and discovery trees. Launch SHALL preserve one trusted run budget across revalidation, admission, queue, runner and final disposal. Borrowing the accepted snapshot SHALL neither reset capacity nor duplicate its charge. Job-local caches SHALL count until removed.

#### Scenario: Review and rejected launch
- **WHEN** review finishes, setup expires before admission or launch fails revalidation or admission
- **THEN** temporary storage is cleaned, failures are surfaced safely and no execution tree is retained for reuse

#### Scenario: Queue cancellation
- **WHEN** an accepted job waits beyond setup expiry
- **THEN** its snapshot remains charged and available until cancellation or execution
- **AND** cancellation in the queue disposes of it without starting a runner

#### Scenario: Runner pressure or loss
- **WHEN** job cache growth exhausts capacity or the runner exits unexpectedly
- **THEN** the backend stops supervised work, reconciles residual allocations and cleans the owned job before terminal publication
- **AND** resource and cleanup failures remain distinguishable without exposing paths, credentials or other sessions
