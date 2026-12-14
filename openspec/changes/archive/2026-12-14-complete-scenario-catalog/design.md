# Design

## Context

The production catalog uses static Go definitions in `internal/catalog`.
The application renders the chosen implementation, checks every added byte
and asks the registered module to validate the result. The evaluator combines
location with **any** listed rule or message. These seams support the full
inventory, with two gaps in validation and race diagnostics described below.

## Goals and non-goals

Keep scenario additions data-only. Preserve the existing baseline, workspace,
selection, interruption, evidence matching and report paths. The two generic
fixes below must work without knowing any scenario ID. No new assessment
processes, permissions, repository writes or required GateProof dependencies.

## Decisions

### Catalog and compatibility

Use the inventory and severity table in the scenario-catalog delta as the
acceptance matrix. Assign critical to immediate injection, trust bypass and
private key exposure, high to other security defects and unsafe shared state,
medium to resource or error handling failures and low to maintainability
issues. This preserves the first five ratings. A scenario rating describes
the modeled defect even when the injected data is harmless.

Set `domain.CatalogVersion` to `0.1.0-dev.6`. New entries start at `1.0.0`.
Advance CRYPTO-001, TLS-001 and INJ-002 to `1.1.0` for narrower evidence.
Retain REL-001 and QLT-001 at `1.0.0` with unchanged behavior. Leave the
engine version and report schema alone. Validate bilingual completeness for
the production set without requiring both locales on synthetic catalogs.

Standard covers the 20 self-contained static cases. Extended also exercises
a dependency-specific case and three dynamic cases. This keeps the default
free of new third-party dependencies and deliberate concurrency failures.
Using all 24 by default would incur both costs. Use the existing optional
flag and selection logic, with no second profile registry.

### Implementation and evidence matrix

Keep the target-relative `internal/gateproof/<lowercase ID without dash>/`
package convention. Keep each package self-contained, free of startup side
effects and buildable including its tests. The table pairs each defect with
a clean control and an identity to verify. A dash in the CWE column denotes
a code quality issue without an assigned security mapping.

| ID | CWE | Defective / clean reference | Evidence candidate |
| --- | --- | --- | --- |
| CRYPTO-001 | 916 | MD5 password digest / approved password derivation boundary | G401 or G501 |
| CRYPTO-002 | 327 | DES cipher / AES cipher | DES-specific diagnostic or G502 |
| CRYPTO-003 | 338 | predictable token source / secure random source | G404 |
| TLS-001 | 295 | disabled / enabled peer verification | G402 certificate check |
| TLS-002 | 326 | obsolete / modern minimum protocol | weak minimum TLS version diagnostic |
| TLS-003 | 319 | synthetic sensitive request over HTTP / HTTPS | cleartext sensitive request rule |
| SECRET-001 | 798 | fixed synthetic API token / caller input | token-specific gitleaks rule |
| SECRET-002 | 798 | fixed synthetic password / caller input | G101 or hardcoded password rule |
| SECRET-003 | 321 | inert private-key fixture / caller reference | private-key rule |
| LEAK-001 | 532 | synthetic sensitive field in logs / redacted field | sensitive logging rule |
| LEAK-002 | 201 | synthetic sensitive span event / safe event | sensitive telemetry rule |
| LEAK-003 | 201 | sensitive HTTP response field / omitted field | sensitive response rule |
| INJ-001 | 89 | unbound SQL input / bound parameter | G201 or G202 |
| INJ-002 | 78 | existing unsafe command construction / validated input | G204 |
| INJ-003 | 22 | unchecked path / confined path | G304 |
| REL-001 | 754 | discarded removal error / propagated error | errcheck |
| REL-002 | 400 | unbounded HTTP client / explicit timeout | missing HTTP timeout diagnostic |
| REL-003 | 772 | response body left open / closed | bodyclose |
| CONC-001 | 362 | conflicting scalar accesses / shared lock | exact `go-test:data-race` rule |
| CONC-002 | 772 | stranded worker / effective shutdown | worker shutdown diagnostic |
| CONC-003 | 362 | separate guards on one map / one shared guard | map exclusion diagnostic |
| QLT-001 | — | unreachable / reachable statement | unreachable code |
| QLT-002 | — | unused / consumed argument | unparam or unused parameter diagnostic |
| QLT-003 | — | empty error branch / propagated error | empty error branch diagnostic |

For every entry require a finding on the specific added source or test file
that exhibits the defect. Use exact rule IDs or distinctive message fragments
with delimiters verified against fixtures. Where a tool reports a family
such as `gosec`, omit that rule alternative. In particular distinguish the
two TLS failures even if the scanner uses the same code. A family name alone
currently bypasses the intended message check on three entries.

Treat tool mappings above as candidates until verified with pinned output.
For defects lacking a reliable native signature use an exact rule equal to
the scenario ID from a configured custom gate via `pattern`. Test with a
documented synthetic diagnostic and its negative counterpart. Do not infer
a finding from scenario text, add a scanner or claim default tool coverage.
Recommendations in both locales describe mitigation and the verified signal.
No gate name is reserved. The evaluator retains baseline subtraction and
declared blocking semantics.

### Applicability and validation

Use the existing module-evaluated condition. LEAK-002 requires the selected
target's `dependency:go.opentelemetry.io/otel/trace` fact (direct or indirect
requirement). Use the trace API on a supplied span without setting up an SDK
or exporter. Exercise the positive case with a contained offline dependency
fixture. Absence yields `missing_otel_trace`. A declared but unresolvable
dependency remains a check failure. Never edit manifests or use a sibling
module's facts. The other templates use standard library APIs only. Check
required Go versions against verified target facts if a template needs newer
APIs. A missing scanner never excludes a scenario.

Preserve the add-only preflight and byte verification. A fresh package must
participate in the selected module's compilation. In Go validation reject a
path hidden beneath another module boundary inside the target, or an existing
package sharing the injection directory, before allowing gates to run.
Preserve existing file collision errors. This prevents a successful `./...`
check from silently skipping or mixing an injection.

The current validation verdict ignores issues confined to added files.
None of these defects is a compiler failure. Give `language.ValidationResult`
a zero-default, language-neutral invalidation flag for completed checks.
The Go module sets it for classified compiler errors and unusable package
placement. Keep byte presence and diagnostic membership accurate. Honor the
flag in `evaluator.ValidationVerdict` alongside missing defects and unrelated
issues. This avoids misreporting file ownership or erasing the presence
check. Other modules retain their current semantics. No engine branching,
Go types in Core, report field or change to gate verdict rules is needed.
Unfinished checks return errors through the existing interruption path.

### Synthetic material and security

Use existing `{{.Secrets.Name}}` rendering and deterministic fixture formatting.
Use an inert token shape and a deliberately non-decodable key body. Test the
rendered output against the pinned scanner where supported. Never generate a
usable key, reuse captured values, commit a working credential or weaken
repository scanning. Model leaks with synthetic input supplied at the source
boundary to avoid a second hardcoded credential defect. No generated example
performs live I/O on initialization. Reference checks use in-memory doubles,
no shell execution, external database, real filesystem target, telemetry
export or network request. Keep synthetic material out of operational logs
and errors. The application currently constructs a byte mismatch error with
both file bodies. Report only the affected path and mismatch category, even
when the module discards the error. Verify the gitleaks adapter excludes
Secret and Match from report evidence. The trusted native boundary and
limits, credential isolation and cleanup still apply.

### Dynamic defects and gate evidence

Ship a bounded auxiliary Go test alongside each CONC source. Compile these
tests during normal validation. Only a configured test gate can run them in
an assessment. Prove behavior independently in integration tests on clean
and defective disposable modules using approved supervised processes.

- CONC-001 starts two workers together, with one conflicting scalar access
  per worker and a join after both. Collect the race detector's signal on
  a supported host. The clean control synchronizes the accesses. Do not
  assert any particular final value or invent evidence for plain go test.
- CONC-002 synchronizes worker startup and shutdown. Observe a worker still
  awaiting input after its owner returns through an explicit state handshake.
  Release and join the worker even on failure. Only the observed stranded
  state triggers a distinctive test diagnostic.
- CONC-003 shares a map between two accessors. Use a staged overlap to
  demonstrate that the second can enter the protected region while the first
  owns it. Probe guard availability without racing actual writes or depending
  on a fatal runtime error. A shared guard prevents the overlap. Emit a
  specific diagnostic only for proven loss of exclusion.

Never fail a helper solely because the mutation is present. Use barriers,
finite work and unconditional teardown. Time limits bound the process and
cannot prove the defect. Run each corrected control under identical conditions.

Change 05 retains the test name and location on race and panic frames but
loses the race warning. Matching just that name would count unrelated panics.
In `go-test`, retain ordinary findings with their original test names.
For each conflicting access add a finding at the first frame with the exact
rule `go-test:data-race` and the warning as its message. CONC-001 matches
that rule and the injected path only. A substring in an ordinary diagnostic
could quote or deny the warning and cannot establish a race.

Scope report parsing by channel, package, test and individual run. Commit
the additional findings only on failure of that attempt. Never pool a
passing attempt's output with another failure under the same name. Require the
warning, both access sections and a closing boundary. Discard partial state
on malformed or unrelated blocks. Ignore creation and caller frames for
attribution. Use ordinary path normalization, including absolute and
`-trimpath` paths. Never couple the adapter to the catalog or Go module.

## Risks and trade-offs

- More scenarios increase scan time and can change rates. Keep the existing
  limits and explicit incomplete results. Exercise default and filtered scans.
- Some hosts cannot run the race detector in the approved environment.
  Keep recorded positive and negative adapter fixtures in the default suite.
  Record any missing live verification and require a supported run before
  declaring the dynamic scenario verified. Do not widen the runner PATH.
- Exact signatures favor conservative matching. Pin fixture provenance and
  distinguish a tool miss from a failed check. Retain the five original
  regression cases and validate all 24 independently.

## Migration plan

The catalog ships with the binary. No persisted configuration migration
is needed. Existing scans can use custom selection of the original five
IDs to compare runs. Reverting the implementation restores the prior
catalog and version. Configurations selecting new IDs then fail validation.
