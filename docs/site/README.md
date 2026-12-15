# GateProof documentation site

This package builds the English and Russian documentation for `main`. It
needs no GateProof server, Go toolchain or Web application install. Run
the commands below from `docs/site/`.

## Set up

Use the Node.js version in [`.node-version`](.node-version) and the pnpm
version in [package.json](package.json). With nvm, for example, run

```sh
nvm install "$(cat .node-version)"
npm install --global --ignore-scripts "$(node -p "require('./package.json').packageManager")"
pnpm install --frozen-lockfile
pnpm exec playwright install --only-shell chromium
```

For a Linux machine missing browser libraries, add `--with-deps` to the
Playwright install command. Installing system packages may require
administrator access.

## Add a guide to the menu

Register the article once in the appropriate group in
[`src/navigation.mjs`](src/navigation.mjs). Use the English route with a
trailing slash. Add a short, distinct label under the same key in
[`en.json`](src/messages/en.json) and [`ru.json`](src/messages/ru.json).
The sidebar and drawer share these groups. Tests compare the destinations
with the pages published in each language and verify the active link.

## Read locally

```sh
pnpm build
pnpm preview
```

Open [English](http://127.0.0.1:4178/) or [Russian](http://127.0.0.1:4178/ru/).
The preview serves only the contents of `build/` on loopback. Stop it with
Ctrl+C before rebuilding so that it picks up the new search index.

For fast edits use `pnpm dev` or `pnpm dev --locale ru`. Development serves
one language at a time. Test language switching and search in the built
preview. Pagefind indexes the rendered articles during `pnpm build`.

## Write a task page

Copy the [task-page template](../developer/product-page-template.md) into
`docs/`. Choose a unique ID and slug. Write the English page and put the
Russian translation at the same relative path under
`i18n/ru/docusaurus-plugin-content-docs/current/`. Keep the ID, slug and
explicit anchors such as `{#steps}` identical. The language switch links the
two pages. Link the task from an existing page in each language and remove
all author prompts before review.

### Share examples

In task pages, fence every code block, including blocks inside lists and
quotes. Leave blank lines between fenced examples and HTML or JSX.
Use Markdown fences in place of raw `<pre>` elements.
After the opening backticks write only `language example=name`.
Start each language and name with an ASCII letter or digit. The remaining
characters may be ASCII letters, digits, `_` or `-`.

The template uses `yaml example=reader`. Its synthetic data matches
[`examples/reader.yaml.txt`](examples/reader.yaml.txt). For each new example,
save the exact block body without fences in `examples/name.language.txt`.
Use a nonempty file with synthetic data. Avoid symlinks. Keep the same
examples in the same order in both languages.

Run `pnpm examples` to compare each block in the template and both page
trees with its fixture. The checker normalizes line endings and ignores
one final newline in the fixture. It checks syntax for `yaml`, `yml` and
`json` without executing any examples. If a block differs, check the intended
input against the feature before updating the fixture or either translation.

## Verify a change

Start with the locked install above and stop any existing preview. Run

```sh
pnpm test
pnpm examples
pnpm build
pnpm links
pnpm test:e2e
```

The build checks source parity before Docusaurus renders either language.
Site messages live in `src/messages/` and search labels in
`src/components/Search/`.

The link check reads the generated files and the repository README in
this checkout. It checks README fragments without visiting GitHub.
Playwright starts its own preview. Inspect the PNG files under
`test-results/` for both languages, themes and widths. Docs CI also
attaches them to the workflow run as `docs-screenshots`.

For a guide change, follow each path in both languages against the feature
in a trusted environment with synthetic inputs. Check the expected result
and recovery. Inspect any illustrations at reading size. Include the steps
tried, observed results, Docs checks and relevant screenshots in the
feature's implementation PR.

## Verify the first assessment

Run this additional check when reviewing the [quick start](docs/quick-start.md).
Use a reviewed checkout on a trusted Linux or macOS host with Go 1.26 and
no access to sensitive systems. The CLI runs Go commands natively.
Build the binary outside the checkout, then pass its absolute path to
the verifier. From `docs/site/`, run the following in one shell.

```sh
lab=$(mktemp -d) || exit 1
go build -o "$lab/gateproof" ../../cmd/gateproof
pnpm quick-start "$lab/gateproof"
```

The check uses a disposable module and the guide's vet configuration.
It verifies both baselines, the change from `MISSED` to `BLOCKED`, the
specific finding and an unsuccessful baseline. Inspect the actual output
alongside the instructions in both languages. Remove the temporary binary
and its directory after review. Docs CI checks the examples without
launching an assessment.

## Verify the CLI reference

When command syntax changes, compare [the reference](docs/cli.md) and
its translation with a trusted binary built from the same checkout.
From `docs/site/` on a trusted host, use the binary from the quick start
check or build a fresh copy.

```sh
lab=$(mktemp -d) || exit 1
go build -o "$lab/gateproof" ../../cmd/gateproof
pnpm cli "$lab/gateproof"
```

The check reads help for the reviewed command paths in both languages.
For a mismatch, inspect that command's help and implementation, then
update the inventory and both guides together. Check the defaults and
limits against actual behavior. Rerun `pnpm test` and the comparison
before removing the temporary binary and directory. Use synthetic data
to follow the [assessment guide](docs/assessment.md) and the
[local Web walkthrough](../../web/README.md#local-mock-api).

## Verify configuration and gate recipes

From `docs/site/` run `pnpm configs "$lab/gateproof"` with the trusted
binary built above. This checks the [configuration reference](docs/configuration.md),
[recipes](docs/gates.md) and quick start against the CLI. It runs
`validate` on each configuration and expects an unknown adapter to fail.
It never runs a gate. Static tests cover the reviewed adapter list and
examples without requiring the CLI.

For integration review, read each command first. Reproduce the recipes
one at a time on a fresh quick start module, on a trusted host with the
listed tool versions and no credentials. Keep the original source and
temporary output separate. Check the baseline, selected scenario,
exit status, finding and verdict. As negative controls, omit the pattern,
use a nonexistent SARIF output path for `findings` or omit `-json` from
the Go test arguments. Check that these stop at the baseline. Verify the
Web validation flow with the loopback mock and its fixed inputs.

## Update the scenario catalog

Keep the introduction and reviewed examples outside the catalog markers in
both articles. Build a trusted CLI from this checkout in a fresh private
directory. From `docs/site/` run the following on a trusted host.

```sh
lab=$(mktemp -d) || exit 1
go build -o "$lab/gateproof" ../../cmd/gateproof
pnpm catalog --write "$lab/gateproof"
pnpm catalog --check "$lab/gateproof"
pnpm test
```

The generator calls only `scenarios list` and `scenarios show ID` for
English and Russian. Review both generated regions, scenario links,
examples and the fingerprint diff. If a format, input path or category
changes, check the product first and update the parser, labels, input
list and Docs CI filters as needed. Rebuild the CLI before regenerating.
Remove the temporary binary and directory when done.

The static suite compares the public inventory and hashes of the catalog
inputs and generated regions with `scripts/catalog-hashes.json`. Docs CI
requires no CLI. The local `--check` additionally compares each field
with the built product and never writes files.

## Verify report examples

Follow the quick start through the second vet run on a trusted host
without credentials. Review the report example before running it manually
in the same temporary project with a new output path. Compare the matrix
in the terminal with `examples/report-matrix.text.txt`. Expect three
selected, two applicable and evaluated, one blocked and one missed.
Verify the evidence line, all rates and the absence of severe evaluations.

Use `report FILE --format json` to check the saved result. Try a symlink
and malformed synthetic JSON separately and expect exit code 2. Check
the Web report, import and portable viewer suites with synthetic data
and the local mock. Keep the examples offline in Docs CI. Never execute
article content in tests.

## Check the CI guide

Review the shell step before reproducing it manually in a fresh private
quick start project with the second vet configuration. Use a dedicated
worker without credentials. Keep each output directory outside the project.
Check the file permissions, JSON, diagnostic stream and actual job exit.
With the reviewed two-scenario selection, expect 0 at 50, 1 at 50.01,
0 without a threshold and 2 at 101. Select only LEAK-002 to verify
0 without a minimum and 1 at zero. Check that a repeated output path
fails before a scan and leaves the previous file unchanged.

Run the CLI and report tests from the repository root with
`go test -count=1 ./cmd/gateproof ./internal/report` to check precedence
and incomplete runs. Exercise access loss and recovery with the Web mock
and synthetic report fixtures. Site checks never execute the shell example.

## Search dependency upgrades

Pagefind 1.6.0 can treat a failed index request as an empty result.
The post-build step records segment hashes for the browser and removes
the error suppression around index loading in the generated client and
worker. A different bundle shape stops the build. When updating Pagefind,
recheck the upstream behavior and the missing-index tests before adapting
or removing the workaround. The package installation stays unchanged.
