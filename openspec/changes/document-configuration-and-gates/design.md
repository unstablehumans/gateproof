# Design

## How readers choose

Keep a short task path from the assessment guide to a v1 field reference
and a separate set of copyable recipes. Start with a working file. Explain
defaults, required combinations, target binding, precedence and limits
near the relevant fields. Link both directions using matching section IDs
and show both interfaces at the point of choice. Present long values in
lists that fit narrow screens.

Group recipes by the tool the reader has. Cover go vet, go test,
golangci-lint (including where gosec fits), Gitleaks, custom text output
and SARIF. Map each to the registered adapter and output channel. Highlight
the difference between a gate command, a parsed finding and attributable
evidence. Include representative mistakes and ways to retry.

## Verification and safety

Share complete configurations as paired D02 examples. Validate each with
a trusted CLI using fixed `validate` arguments only. A general YAML parser
cannot check GateProof references or adapter-specific constraints.
Document this opt-in comparison and include a rejection case. Keep the
site and its CI independent of Go and never launch commands from Markdown.

Separately inspect each recipe and reproduce the reviewed invocations in
a credential-free environment on a disposable Go module, using the pinned
tools. Compare real baseline and scenario behavior to the reader's stated
outcome. Test negative paths and use controlled fixtures where appropriate.
Follow Web validation on loopback. Keep commands, synthetic data and IDs
the same across translations. Respect Web policy and the existing native
trust boundary.

## Trade-offs

Complete files repeat some keys but can be copied independently. Capture
stable observations and prerequisites in place of tool-specific promises.
An updated tool or schema requires another verification pass.
