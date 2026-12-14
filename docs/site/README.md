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

## Verify a change

Start with the locked install above and stop any existing preview. Run

```sh
pnpm test
pnpm build
pnpm links
pnpm test:e2e
```

The build checks source parity before Docusaurus renders either language.
Fix missing translations in `i18n/ru/docusaurus-plugin-content-docs/current/`
alongside the English originals in `docs/`. Use the same document ID, slug
and explicit section anchors in both files. Site messages live in
`src/messages/` and search labels in `src/components/Search/`.

The link check reads the generated files and the repository README in
this checkout. It checks README fragments without visiting GitHub.
Playwright starts its own preview. Inspect the PNG files under
`test-results/` for both languages, themes and widths. Docs CI also
attaches them to the workflow run as `docs-screenshots`.

## Search dependency upgrades

Pagefind 1.6.0 can treat a failed index request as an empty result.
The post-build step records segment hashes for the browser and removes
the error suppression around index loading in the generated client and
worker. A different bundle shape stops the build. When updating Pagefind,
recheck the upstream behavior and the missing-index tests before adapting
or removing the workaround. The package installation stays unchanged.
