# Proposal

## Why

Changes 01 and 02 can prepare a captured project and orchestrate assessments with test doubles. Roadmap change 03 supplies the working copies and bounded host processes needed to run those contracts with real tools in a trusted environment.

## What Changes

- Materialize private, disposable copies from captured bytes for preparation, scenarios and independent gate runs. Surface incomplete cleanup.
- Provide direct native execution with a startup warning, explicit host authorization, controlled environment, time and output limits, cancellation and child process cleanup.
- Run effective gates in their prepared scopes, route only the declared findings source to the registered adapter and retain execution facts. Keep infrastructure failures distinct from evidence.
- Supply installed Go toolchain facts and compile diagnostics through the Go module's existing provider boundary.
- Connect these components through shared application composition and exercise them with controlled fixtures.

## Capabilities

### New Capabilities

- `workspace-management` owns the creation, containment and release of temporary project copies.
- `native-execution` owns the trusted execution boundary and lifetime of a host command.

### Modified Capabilities

- `quality-gates` specifies native result handling, findings input selection and failure classification.
- `language-modules` specifies native Go version and compilation checks.
- `assessment-engine` specifies assessment-wide interruption, partial results and cleanup failure handling.

## Impact

Depends on archived changes 01 (`bootstrap-core-architecture`) and 02 (`implement-project-and-configuration`). Reuse the engine ports, selected target, snapshot, version 1 configuration, registries, localization and evaluator. Add native infrastructure, narrow the process import boundary, update architecture notes and add automated integration and security tests.

See [MVP v1.1](../../../../docs/product/gateproof-mvp-requirements.md) §§4–5, 7–11, 13–14, 18, 21, 23–25 and 27–28 and the [implementation roadmap](../../../../docs/product/implementation-roadmap.md).

## Non-Goals

- No changes to source acquisition, YAML, success or blocking criteria, evidence rules or metrics.
- No production scenarios, tool adapters, assessment command, report rendering or first end-to-end assessment (04–07).
- No Web service, queue, session management or server command policy (10–12).
- No sandbox for hostile code, containers, network isolation or host resource quotas beyond MVP time and output limits.
