# Spec Delta

## MODIFIED Requirements

### Requirement: Module-aware location resolution

The engine SHALL provide the selected target's module path and owning directory as runtime
metadata on the gate definitions it executes, derived from language-module
target facts; the module path SHALL NOT be settable through configuration.
Package-relative locations reported by tools SHALL resolve against the
package directory derived from the reported package import path with the
module path removed; without a module path, locations resolve against the
gate scope.

#### Scenario: Engine enriches gates
- **WHEN** the engine runs the configured gates for a selected Go target with module path `example.com/mod`
- **THEN** every gate copy carries that module path and owning directory as runtime metadata

#### Scenario: Module path is not configuration
- **WHEN** a configuration document declares a module path on a gate
- **THEN** validation rejects the declaration as an unknown field

#### Scenario: Fallback without module path
- **WHEN** a package-relative location is reported and no module path is available
- **THEN** the location resolves against the gate scope

### Requirement: Reliable gate report interpretation

Structured adapters SHALL reject malformed results without crediting a
miss. Module-aware diagnostics SHALL distinguish the owning module root, selected directory and command scope.

#### Scenario: Invalid entries and suffixes
- **WHEN** gitleaks or golangci-lint input includes null or incomplete issues or unexpected trailing content
- **THEN** the adapter rejects the report while valid empty lists and the pinned lint summary remain supported

#### Scenario: Nested command
- **WHEN** a gate runs below a selected target and reports a package-relative diagnostic or a trimmed module path
- **THEN** the location resolves once from the owning module root, retaining scope fallback for unrelated packages

#### Scenario: Service path appears once
- **WHEN** a gate under `service1` in root module `example.org/platform` reports `auth_test.go` for `example.org/platform/service1/internal/auth`
- **THEN** the location is `service1/internal/auth/auth_test.go` and the same module-prefixed frame resolves identically

#### Scenario: Nested module and command
- **WHEN** the owner is `tools/tool2`, the target is `tools/tool2/cmd` and the gate runs in `tools/tool2/cmd/api`
- **THEN** a module-prefixed frame with suffix `cmd/api/check.go` and a command-relative `./check.go` both resolve to `tools/tool2/cmd/api/check.go`
