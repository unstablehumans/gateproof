# Design

## Reader path

Organize one guide around decisions shared by CLI and Web, with the
relevant interface named beside each action. Keep lookup details on a
second page so the walkthrough remains short. Link the task index, quick
start, workflow and reference in both languages. Keep heading IDs stable.
Use examples and short lists suitable for narrow screens.

## Sources and verification

Read the current commands, selection logic and Web labels. Compare local
and remote inputs, configuration precedence, target identity, effective
selection, bounded concurrency and interruption. Show which limits belong
to the host. Confirm UI steps with the loopback mock and synthetic data.
Exercise a trusted disposable CLI project and existing controlled tests
for branches such as Git acquisition. No live remote project or credentials
are needed. Label URL substitutions. Warn before native execution.

Use reviewed command and flag inventories in both translations, with an
opt-in comparison to a trusted binary built from the same checkout. Check
nested commands and inherited options. Compare names structurally so
translations and formatting changes do not mask missing or invented
options. Explain meanings using actual behavior. A generated dump of help
would reproduce terse or missing descriptions. Keep Docs CI static with
negative tests for drift, fixtures and browser navigation. Never run
commands copied from Markdown.

## Trade-offs

An offline inventory needs a fresh binary comparison when the CLI changes.
Document that step and how to investigate mismatches. The mock covers UI
state transitions only. Use CLI and product tests for execution semantics.
