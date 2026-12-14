# Design

## Task and navigation

Publish one article per language with a short category outline, linkable
scenario IDs and consistent entry fields. Use the guide menu and link the
task index, scenario selection and relevant gate instructions. Explain how
to locate an ID in CLI and Web. Pair an observed positive match with a
non-match and a dependency case. Relate the recommended code fix to the
question of whether a gate covers that defect.

## Keep facts aligned

Use the built-in catalog exposed through the local CLI. Run a trusted
binary from the checkout with fixed list and show arguments in both
languages. Validate IDs before lookup. Read only the public fields. Reject
unexpected formats, missing translations, duplicate IDs and inconsistent
technical values. Treat output as data and escape markup. Generate
deterministically and preserve the separately authored commentary.

Commit generated content so Docs CI and local readers require neither a
Go toolchain nor a running service. Check shape, completeness, parity and
drift offline with a recorded fingerprint of relevant source inputs.
Cover every fingerprint input with Docs CI path filters for both PRs
and pushes to `main`. Test filter coverage so an input-only change cannot
silently skip the check. This remains a read-only static check without Go.
Document explicit regeneration and a read-only comparison with a fresh
binary. Cover missing or edited facts with negative tests. Never execute
examples from the page.

## Trade-offs

CLI display changes may require updating the parser. A tolerant import
could silently discard evidence. Fail closed with an actionable message
and compare the published details to current output. Keep the outline
compact and avoid dense tables or a separate page per scenario.
