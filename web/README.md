# GateProof Web

Run the following commands from `web/`. The standalone entry page works
without Go, a backend, a repository to assess or credentials.

## Setup

Use a Node.js version manager to select the version in [`.node-version`](.node-version).
For example, with nvm on macOS or Linux, run `nvm install "$(cat .node-version)"`.
Use the pnpm version pinned in [package.json](package.json). If needed, install
it into the active Node environment with npm.

```sh
manager=$(node -p "require('./package.json').packageManager")
npm install --global --ignore-scripts "$manager"
pnpm --version
```

Install the locked dependencies and Playwright's matching Chromium headless shell.

```sh
pnpm install --frozen-lockfile
pnpm exec playwright install --only-shell chromium
```

On Linux machines that also need browser system libraries, use
`pnpm exec playwright install --with-deps --only-shell chromium` for the
browser step. Installing system packages may require administrator access.
Initial setup needs network access. The entry page uses only local assets.

## Development

Run `pnpm dev` and open the loopback address that Vite prints. The page
shows a single GateProof heading. Stop the server with Ctrl+C.

## Verification

Run the same checks as [Web CI](../.github/workflows/web-ci.yml) after setup.

```sh
pnpm check
pnpm typecheck
pnpm test
pnpm build
pnpm test:e2e
```

Biome checks formatting and lint rules without writing changes. TypeScript
checks the application, tests and tool configuration. Vitest runs component
tests once. Vite builds `dist/index.html` and `dist/assets/` for a static
server rooted at `dist/`.

Playwright starts and stops its own preview on `127.0.0.1:4173`. It checks
the built page on first load and reload, including asset failures and
unexpected requests. Rebuild after edits. To inspect the build manually,
run `pnpm preview` and stop it before running the browser test. The test
fails if the port is occupied.

The Go workflow remains independent. Web dependencies, browser reports and
generated assets stay out of version control.
