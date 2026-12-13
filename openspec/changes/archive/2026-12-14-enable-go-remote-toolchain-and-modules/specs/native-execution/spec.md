# native-execution Specification Delta

## MODIFIED Requirements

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
