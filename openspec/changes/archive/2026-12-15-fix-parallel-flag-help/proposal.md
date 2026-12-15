# Proposal

## Why

Both English and Russian scan help show `cli.flag.parallel` instead of
explaining how many scenarios may run at once.

## What Changes

Restore the localized `--parallel` description, including its bounds and
default, in both scan help forms. Link the English and Russian CLI reference
to the corresponding help command.

## Capabilities

### Modified Capabilities

- `cli` — make the existing localized help contract explicit for `--parallel`.

## Impact

User-requested CLI maintenance following the archived Phase 2 change
`complete-cli-and-reporting` and `parallelize-scenario-execution`.
See the [implementation roadmap](../../../../docs/product/implementation-roadmap.md)
and [requirements](../../../../docs/product/gateproof-mvp-requirements.md)
§§8, 14 and 21. CLI owns the help contract, tests and CLI strings in the
shared locale files. Track D's existing CLI references are the only guides
affected. No changes to the engine, cache work, translation mechanism,
argument handling or runtime limits.
