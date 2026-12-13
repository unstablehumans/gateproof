# Tasks

## 1. Fixtures and shared mapping

- [ ] 1.1 Pin adapter fixtures in `internal/gates/testdata/` with provenance comments (golangci-lint 2.16.0 JSON with issues and a clean report; gitleaks 8.30.1 JSON including a secret-bearing report; `go test -json` streams for a failing subpackage test, a package-level compile failure and a clean pass; SARIF 2.1.0 multi-run and a non-2.1.0 document) and verify a smoke test loads every fixture
- [ ] 1.2 Implement the shared severity mapping (golangci-lint names, SARIF levels, unrecognized to unknown, never an error) and verify its unit tests pass

## 2. JSON adapters

- [ ] 2.1 Write failing table tests for the golangci-lint adapter covering issue normalization, clean reports and invalid JSON, then implement the adapter until they pass
- [ ] 2.2 Write failing tests for the gitleaks adapter covering normalization, empty reports, invalid JSON and secret-material exclusion, then implement the adapter until they pass
- [ ] 2.3 Write failing tests for the SARIF adapter covering multi-run documents, results without location and unsupported versions, then implement the adapter until they pass

## 3. Go test adapter and module-aware resolution

- [ ] 3.1 Write a failing engine test asserting gate copies executed for a selected Go target carry the target's module path as runtime metadata and that YAML cannot declare it, then add the runtime field and engine enrichment until the test passes
- [ ] 3.2 Write failing tests for the go-test adapter covering subpackage failure resolution with the module path, fallback resolution without it, package-level failures, absolute-path passthrough, clean passes and non-test2json streams, then implement the adapter until they pass

## 4. Pattern adapter and configuration

- [ ] 4.1 Write failing configuration tests for the `pattern` field (accepted only with the pattern adapter, must compile, must capture `file` and `message`) together with EN/RU diagnostic message keys, then extend the parser and i18n bundles until they pass
- [ ] 4.2 Write failing tests for the pattern adapter covering matching lines, non-matching chatter and clean output, then implement the adapter until they pass
- [ ] 4.3 Update `docs/developer/configuration.yaml` with `-json` on the go-test example and a pattern-adapter gate example and verify the configuration doc test still parses it

## 5. Composition, integration and end-to-end

- [ ] 5.1 Register the five new adapters in the CLI composition root and verify a composition test asserts the registered adapter names
- [ ] 5.2 Add integration tests running pinned golangci-lint and gitleaks through the real runner on synthetic workspaces (skipping when a tool is unavailable), install gitleaks in the Go CI job, and verify the integration tests pass locally with the tools present
- [ ] 5.3 Add a scan E2E case using go test and go vet gates on a subpackage-containing module and verify the end-to-end path produces workspace-relative evidence findings
- [ ] 5.4 Add a fixture test running a pinned `go vet` output sample through the text adapter, documenting the go vet and custom-command integration coverage, and verify it passes
- [ ] 5.5 Run the full quality gates (`go test -race ./...`, `go tool golangci-lint run`) and verify every pre-existing test passes without modification

## Workflow follow-up

- Open the planning PR containing only these artifacts and send it for review.
- Implement in a separate PR after the planning PR is approved and merged, following TDD task order.
- Archive the change with explicit user approval only after the Completion criteria are met.
