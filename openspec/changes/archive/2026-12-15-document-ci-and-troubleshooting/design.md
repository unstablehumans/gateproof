# Design

## Move a reviewed command into a job

Show a provider-neutral shell step with explicit prerequisites and expected
working directory. Carry the scan result through output handling, keep
diagnostics separate and explain how to retain a report privately if one
is produced. Prefer a reproducible synthetic case with and without a
minimum to a provider-specific pipeline that assumes a runner policy.
Describe what the user must configure in their own CI. No new workflows.

Connect exit codes and threshold confirmation to the existing report
example. Include unrounded comparisons, missing denominators, incomplete
results and precedence. Distinguish scan outcomes from individual gate
exit codes and report viewing.

## Help at the point of failure

Use short linked pages for CI, safety and recovery. Start with decisions
a reader can make before native execution. Give readers the symptom, a
check, a safe action and a way to confirm recovery. Include concise FAQ
answers and a linked glossary using the product's vocabulary. Keep CLI and
Web steps together where relevant. Route readers to the existing catalog,
configuration and report examples instead of copying whole guides.

## Boundaries and verification

Use synthetic inputs, reviewed commands, a trusted host without credentials
or sensitive access and a private temporary output directory. Verify the
shell step separately against a trusted build, including failing outcomes.
Cover the exit contract with product tests. Never execute Markdown in CI.
Keep site checks static and use the local mock for Web paths.
Document the current limits of native execution and local file handling
without describing unshipped isolation, deployment or distribution.
