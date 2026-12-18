## ADDED Requirements

### Requirement: Launch the reviewed selector

After explicit acknowledgment the UI SHALL submit the exact reviewed Setup including preview opt-in and original selector. It SHALL NOT substitute a resolved ID for a path or supply computed permission, ownership or gates. Changed input or stale review SHALL invalidate acknowledgment and require fresh validation before a new launch.

#### Scenario: Exact or custom path
- **WHEN** an acknowledged path resolves to a named service or a generated identity
- **THEN** launch carries target_path alone as selector with the original assessment ID and catalog version

#### Scenario: Stale path
- **WHEN** the server rejects an obsolete preview
- **THEN** the UI withdraws launch readiness and offers review again without automatic resubmission
