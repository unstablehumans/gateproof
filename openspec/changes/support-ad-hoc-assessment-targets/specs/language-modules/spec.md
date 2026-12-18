## ADDED Requirements

### Requirement: Resolve unlisted directories safely

Language modules SHALL supply owning project context and a relative manifest location when applicable without running tools. Exact discovered roots SHALL remain usable without subdirectory support. Directory resolution SHALL distinguish no claim from an unsafe or indeterminate boundary. Go SHALL apply the same nearest eligible module and coverage rules to custom and configured paths.

#### Scenario: Nested tool
- **WHEN** an unlisted tools/tool2/cmd lies beneath tools/tool2/go.mod and a repository go.mod
- **THEN** its owner is tools/tool2 and the preview identifies tools/tool2/go.mod

#### Scenario: Unproven ownership
- **WHEN** an intermediate Go manifest is unusable or its absence cannot be verified under the source selection
- **THEN** resolution fails even if another language claims the directory

#### Scenario: Exact-only language
- **WHEN** a module supports discovery only
- **THEN** its discovered root can claim an unlisted exact directory but does not claim descendants
