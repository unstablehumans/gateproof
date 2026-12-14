## ADDED Requirements

### Requirement: Single configuration and host decision

For a configured scan, the engine SHALL use one validated configuration
and one bounded capture across selection, presentation, authorization and
execution. An explicit file SHALL be validated before acquisition. The
default SHALL come from the captured tree. After binding the effective gates
the engine SHALL allow the host to reject the set before any native work.
Timeout accounting SHALL include acquisition.

#### Scenario: Changed file or ref
- **WHEN** the explicit file changes after validation or a branch moves after capture
- **THEN** authorized arguments, effective limits, target, executed gates and reported revision still correspond to the original inputs

#### Scenario: Explicit configuration fails
- **WHEN** an explicit file fails validation
- **THEN** no remote fetch, toolchain operation or gate occurs

#### Scenario: Approval fails
- **WHEN** the host denies one bound command
- **THEN** no probe, baseline or mutation starts and acquired resources are released

### Requirement: Retain the selected population

The engine SHALL retain the complete ordered selection separately from
started scenarios. After target and toolchain preparation it SHALL determine
applicability on clean input before baseline, preserve per-ID reasons and
reuse those decisions. An unresolved check SHALL remain distinguishable
from a negative decision. Interruption SHALL retain known facts without
manufacturing runs, verdicts or completion events.

#### Scenario: Failed baseline
- **WHEN** three scenarios are selected, two apply and baseline fails
- **THEN** selection and applicability remain available with baseline outcomes and zero scenario runs

#### Scenario: Interrupted preparation
- **WHEN** cancellation interrupts applicability checks
- **THEN** the terminal state is CANCELLED, pending checks remain unknown and no baseline or scenario runs

#### Scenario: Inapplicable entry
- **WHEN** baseline succeeds and a selected scenario has a negative applicability decision
- **THEN** its result is NOT_APPLICABLE with the retained reason and no mutation or gate runs for it
