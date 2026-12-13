# Tasks

Begin in a separate implementation PR after this planning PR is approved
and merged. Start each behavior with a failing check, implement the smallest
passing change and rerun the affected checks. Use synthetic data throughout.
Regenerate the client types with each contract edit.

## 1. Contract tooling and initial operations

- [x] 1.1 Pin Web dependencies for local OpenAPI validation, example checking, type generation and client calls. Review install scripts and verify a frozen install with the W01 toolchain.
- [x] 1.2 Introduce the contract root and capabilities operation. Test offline resolution, unique operation IDs, versioned paths, valid examples and rejection of broken or remote references and missing required fields.
- [x] 1.3 Generate strict TypeScript types and implement a read-only drift check. Verify identical consecutive outputs and failure on a deliberately stale temporary copy.
- [x] 1.4 Document generation and verification in Web developer notes. Add the contract checks and both API path filters to Web CI. Verify the commands from the Web directory and review triggers for API-only edits.

## 2. Session and setup contracts

- [x] 2.1 Describe bootstrap, resume, refresh, termination and shared errors. Test the security declarations, expiry, no-store responses, mutation protections and examples for rejected access. Document the session lifecycle in the API notes.
- [x] 2.2 Define catalog and inspection schemas. Validate examples for public and pre-approved private sources, supported ref forms, resolved SHA, multiple candidates, alternate language IDs and rejected sources without using Git access.
- [x] 2.3 Define template and validation operations. Check repository and explicit inputs, selection overrides, capped limits, ambiguous targets, unsupported language and safe YAML diagnostics. Document precedence and verify examples against the shared configuration rules.

## 3. Execution and report contracts

- [x] 3.1 Bind launch-ready validation to a prospective ID. Verify changed inputs and limits, required acknowledgment, queue saturation, lost responses and duplicate launch examples against the contract.
- [x] 3.2 Define status and cancellation. Check pinned inputs, all lifecycle states, failed baseline and terminal cancellation races using synthetic snapshots.
- [x] 3.3 Describe report retrieval and download against the latest Phase 2 reporting artifacts. Record the source revision and provisional fields. Validate full, partial, unavailable and pending cases, including examples without provisional fields.
- [x] 3.4 Test report examples for identity, matrix attribution, recommendations, mixed evidence and timeout, counts, unavailable and zero rates, categories and high or critical escapes. Verify that no client scoring or changes to the shared model are needed.
- [x] 3.5 Document the operation and error matrix. Check all assessment routes for unknown and foreign IDs, expiry and restart loss. Verify that synthetic sensitive markers and gate arguments are absent from public outputs.

## 4. Event stream contract

- [x] 4.1 Describe event framing and typed payloads in the API contract. Validate framed examples for every event kind, bounded masked logs, heartbeat and reset. Reject missing fields, unknown kinds and mismatched IDs.
- [x] 4.2 Document snapshot, replay and recovery sequences. Verify ordered examples covering events between snapshot and subscribe, cursor precedence, duplicates, gaps, stale cursors, stream failure, expiry and terminal recovery.

## 5. Typed Web client

- [x] 5.1 Implement the same-origin client with injected transport. Check invalid requests at compile time. Exercise setup, launch, status, cancellation and report operations against static example responses. Verify request paths, headers, cookies, redirect rejection and no implicit launch retry.
- [x] 5.2 Handle safe API and transport errors. Test stable codes and field locations, rejected cross-origin calls, expired access, malformed responses, HTML and synthetic sensitive content. Verify no automatic session replacement.
- [x] 5.3 Add the stream URL builder and runtime message decoder. Test valid cursors, invalid payloads, wrong assessment IDs and sequence handling. Verify credentials never enter the URL and no stream opens on import.
- [x] 5.4 Document typed calls and W04 handoff in Web developer notes. Check examples against the generated API and verify the W02 shell still starts without API requests or new storage writes.

## 6. Integration verification

- [x] 6.1 From a clean checkout run the documented frozen install, contract checks, Biome, strict type check, unit and integration tests, production build and Chromium checks. Confirm no live server dependency, bundled contract examples or tracked file changes.
- [x] 6.2 Verify Web and Go CI, strict OpenSpec validation, Gitleaks and whitespace checks. Review the diff against the scenarios and record any provisional mappings or deviations in the implementation PR.
