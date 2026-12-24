# Design

## Context

TextAdapter separates the trailing rule marker from the message. In #174
the rule is `config`. Both identityMatches and GateRun.Evaluate search the
remaining text for a catalog substring. The latter publishes the first
matching predicate and clears the message. A reader sees only `G502:`.

## Goals / Non-Goals

Keep rule and message interpretation consistent across adapters while
preserving raw findings for internal baseline comparison. Leave generic
substring predicates, exact rules and run completion semantics intact.

## Decisions

### Declare scanner diagnostics in the catalog

Give EvidenceSpec a separate list of diagnostic alternatives carrying the
tool, code and accepted description prefixes. Preserve these through
validation, path anchoring and per-gate overrides. Move the corresponding
message entries into this list so a substring cannot bypass the check.
Keep scanner vocabulary out of the language-agnostic evaluator.

Use the catalog acceptance fixtures and pinned scanner wording as follows.

| Code | Description starts with |
| --- | --- |
| G401 | Use of weak cryptographic primitive or weak cryptographic primitive |
| G501 | Blocklisted import crypto/md5 |
| G502 | Blocklisted import crypto/des |
| G404 | Use of weak random number generator |
| G402 | TLS InsecureSkipVerify set for TLS-001, TLS MinVersion too low for TLS-002 |
| G101 | Potential hardcoded credentials |
| G201 | SQL string formatting |
| G204 | Subprocess launched |
| G304 | Potential file inclusion |
| SA9003 | empty branch |

Match case-sensitively at the start after trimming outer whitespace and
allowing one corresponding tool label (`gosec: ` or `staticcheck: `).
Require the complete code followed by a colon, then the description at
a token boundary. Allow trailing details separated by whitespace or
punctuation such as the colon after crypto/des. Reject lookalikes such
as crypto/desx. A supplied rule must equal the code or its tool name.
An absent marker is valid. A generic linter label alone proves nothing.
When golangci-lint hides its name, TextAdapter can interpret a trailing
explanation as a rule. Recognize this form only when the message equals
the catalog prefix and the captured field equals the exact catalog
explanation. G404 carries the explanation `math/rand or math/rand/v2
instead of crypto/rand`. Other trailing markers still require the code
or tool name. This preserves existing adapter parsing.

Retain existing SARIF normalization of split rule IDs and messages.
Searching for a code anywhere or only checking the leading code would
still credit configuration errors. Whole-message equality would lose
valid variants with additional scanner detail.

### Select the public identity with the finding

Use one internal matching path returning the original finding and its
catalog identity. Apply the effective override, completion, original
baseline key and file checks before accepting an identity. Evidence
continues to return original findings. GateRun.Evaluate uses the selected
identity on a copy, keeping existing public labels and clearing the
message. Never copy untrusted suffixes into the report. Leave unmatched
completed runs and failed runs on their existing verdict paths.

### Describe the predicate accurately

Render diagnostic prefixes distinctly from “Message contains” in
`scenarios show`. Teach the bilingual catalog reader and generator to
carry this distinction through to the guides. Keep existing report
and API shapes.

## Risks / Trade-offs

- Scanner wording may drift. Pin positive fixtures for supported forms
  and review new variants against negative controls before accepting them.
- Synthetic diagnostics can imitate valid output. This change addresses
  attribution and leaves the trusted execution boundary unchanged.
- Previously inflated rates may fall. Demonstrate the corrected result
  with a clean baseline and a single configured gate in the guides.
