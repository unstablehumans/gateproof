# Tasks

For each behavior below, write and run a failing test before implementing the smallest change that passes it. Use synthetic data, controlled transports and test doubles for external processes.

## 1. Configuration contract

- [x] 1.1 Add bounded version 1 YAML decoding to `internal/config`. Test valid mappings, invalid types, unsupported versions, unknown and duplicate keys, aliases, merges, extra documents and oversized input.
- [x] 1.2 Return structured diagnostics and add English and Russian messages. Test that positions and safe field names survive and synthetic secret values never appear in either locale.
- [x] 1.3 Add explicit input, default root lookup and the embedded template. Test precedence, missing and unreadable files, no fallback on failure and no writes to the original.
- [x] 1.4 Validate target IDs, registered language/path pairs and portable paths. Test duplicate declarations, unsupported and reserved languages, root paths and traversal on both path syntaxes.
- [x] 1.5 Map both gate levels to the gate model and preserve findings sources. Test exact arguments, scopes, timeout, exit criteria, missing fields, invalid findings locations and duplicate effective names.
- [x] 1.6 Resolve filters through the catalog. Use fixtures to verify all profiles, optional IDs, exclusion precedence, stable ordering, unknown references and empty custom inclusions.
- [x] 1.7 Apply timeout and output limits, report settings and locale. Test defaults, explicit locale precedence, caller ceilings, invalid formats, overflow and nonpositive values.
- [x] 1.8 Document the v1 fields, defaults and precedence in developer documentation. Parse the documented example and template in tests.

## 2. Source identity and local capture

- [x] 2.1 Carry identity and file bytes through the source port and engine result. Adapt existing fakes and verify one capture, stable identity and isolation from subsequent writes.
- [x] 2.2 Implement trusted selection rules and bounded reads. Test exclusions for VCS data, credentials, environment files and synthetic secret content, plus file count, byte and deadline limits.
- [x] 2.3 Capture current and explicit local directories read-only. Verify edited and untracked files, original state preservation, link and special-file handling, path collisions, cancellation and read failures in temporary trees.
- [x] 2.4 Compute snapshot IDs. Test stable results across base directories, traversal orders and timestamps, changes after renames or edits and independence from excluded files.
- [x] 2.5 Document selection, exclusions, limits and identity in the architecture overview. Verify the documented file set against a mixed local fixture.

## 3. Remote Git capture

- [x] 3.1 Select and pin in-process Git transport and object packages. Verify the dependency graph with `go list -deps` and run the existing import-boundary test without exceptions.
- [x] 3.2 Implement trusted URL and connection validation. Test disallowed schemes, hosts, ports, credentials, private and mixed addresses, redirects and DNS changes with a recording dialer.
- [x] 3.3 Resolve default HEAD, branches, tags and full SHAs. Verify commit pinning with a controlled Git fixture including a moving branch, ambiguous names, missing objects and non-commit tags.
- [x] 3.4 Read the selected tree through the common file policy. Test malformed paths, object integrity, excluded entries and the absence of ambient authorization, helper, hook and submodule activity.
- [x] 3.5 Enforce transfer and expansion budgets. Verify interruption, truncation, oversized data, cancellation and timeout close all readers and expose no partial source.
- [x] 3.6 Document supported URLs, ref resolution and access restrictions. Cross-check examples with the offline transport tests.

## 4. Go language module

- [x] 4.1 Replace the detection stub with contained manifest discovery. Test root and nested modules, deterministic IDs, vendor exclusions, empty projects, invalid manifests, links, cancellation and generic metadata.
- [x] 4.2 Introduce the Go toolchain collaborator and preparation logic. Test verified versus declared versions, unavailable providers and failure propagation without starting processes.
- [x] 4.3 Supply contained files and target, dependency and toolchain facts to applicability. Test accepted and rejected conditions with and without matching gates.
- [x] 4.4 Implement defect checks and classify toolchain issues. Verify missing defects, unrelated errors, escaping diagnostics and provider failures cannot become successful detections.
- [x] 4.5 Replace remaining stub assertions with the shared contract kit using a root fixture and controlled toolchain. Verify both Go and synthetic modules pass. Update the documented module boundary and example.

## 5. Assessment preparation

- [x] 5.1 Wire configuration and capture through shared composition. Test an invalid explicit file prevents acquisition and default configuration remains tied to the captured bytes after the source changes.
- [x] 5.2 Reconcile detected targets with configured IDs and reuse single-target selection. Test missing, ambiguous, unsupported and explicitly selected targets with Go and synthetic fixtures.
- [x] 5.3 Bind ordered repository and target gates to contained directories. Verify sibling target gates are absent, missing or escaping scopes fail, and no hidden gates appear.
- [x] 5.4 Resolve adapters, scenarios and toolchain facts before baseline. Verify unresolved inputs and empty production registries prevent all gate and mutation calls while the template still parses.
- [x] 5.5 Exercise cancellation, deadlines and cleanup during preparation. Assert terminal states, no baseline calls and release of every acquired workspace through the test manager.
- [x] 5.6 Integrate each source with the same project fixture and recording ports. Verify equivalent targets, metadata, scopes and settings with distinct source identities. Document the preparation flow and dependencies on change 03.

## 6. Cross-package verification

- [x] 6.1 Run `go test -race ./...`, including import boundaries and synthetic-language extensibility, and verify all packages pass.
- [x] 6.2 Run `go tool golangci-lint run` and the pinned `$(go env GOPATH)/bin/gitleaks detect`. Resolve findings without weakening checks.
- [x] 6.3 Run `openspec validate implement-project-and-configuration --strict`. Review the diff against the four delta specs, verify scenario coverage and confirm no product requirements or later roadmap features changed.

## 7. PR #5 review

- [x] 7.1 Preserve selected source files and package directories with credential-like names. Test local and Git captures and verify sensitive files remain excluded.
- [x] 7.2 Distinguish suspected secret content from unsafe paths. Verify capture fails with a relative path, no matching data and no partial snapshot.
- [x] 7.3 Bound repository configuration when caller ceilings are absent. Test default, partial, stricter and raised ceilings and document the trust boundary.
