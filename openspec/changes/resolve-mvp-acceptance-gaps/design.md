## Evidence

Use the existing language-independent adapter registry and bounded
findings channel. Support the [SARIF 2.1.0](https://docs.oasis-open.org/sarif/sarif/v2.1.0/os/sarif-v2.1.0-os.html)
static analysis subset with explicit runs, tool driver name, results
arrays, active failure results with ruleId, message.text and direct
physical locations with artifactLocation.uri and region.startLine.
Require one complete report on the configured stream or file. Reject
failed invocations, unsupported result semantics, suppression, ambiguous
or missing locations and malformed reports as adapter errors. No external
properties, base resolution, links or network reads. Resolve percent-decoded
relative URIs from gate scope and local absolute paths through existing
workspace relativization. Never follow a URI or present a secondary
location as primary evidence. Preserve engine masking and matching.
Use only supplied severity metadata supported by the common mapping.

Reject invalid issue entries and unexpected trailing content for
gitleaks and golangci-lint while retaining the pinned human summary for
the latter. Preserve valid empty lists and drop sensitive fields.
Carry the selected target root alongside module identity on runtime
gate copies. Package-relative and trimmed module paths belong to that
root. Working-directory-relative and unrelated diagnostics retain
scope semantics. Do not guess tool versions or add implicit probes.

## Containment and admission

Before creating CLI temporary data, check whether the temp directory
resolves inside the project. Reject overlapping writable Go caches
before any internal command, even when only their ancestors exist.
Allow ordinary external caches and temp parents that contain the project
as a descendant with a separate allocation. Resolve links and fail
closed on ambiguity. Reuse close-on-exec protection for direct native
execution, including probes. Keep explicit Web control pipes private
and preserve process-group cleanup. Confine test subprocess markers to
test-owned storage and avoid ambient shell interpolation. Do not disable
linters or weaken process-loss assertions.

Enforce empty request bodies for bodyless operations, including chunked
requests, before access or mutations. Reject conflicting or unsupported
media types for JSON operations. Preserve legitimate application/json
parameters and existing API error codes. No new endpoint or session rule.

## Partial verdicts

The engine already emits optional nonnegative integer `partial` counts
for overall and category metrics when a positive finding accompanies an
incomplete gate. Declare exactly this property in MetricsV2, retain
safe-integer bounds, regenerate the typed client and validator and prove
a mixed BLOCKED and TIMEOUT document displays and downloads intact.
Keep schema 1 and rejection of unknown fields. No scoring change.

## Split rule diagnostics

Standalone scanner output can carry a rule code separately from the
message. Normalize a standalone G-number rule and its text to the
existing diagnostic form (for example `G402: TLS InsecureSkipVerify set
to true.`) while retaining the rule and message content. Do not duplicate
a prefix already present. Match the same catalog predicates and paths
used for text diagnostics. Do not count G402 alone as either TLS defect.
Ignore snippets, fixes and secret material. Do not introduce a dedicated
gosec integration.
