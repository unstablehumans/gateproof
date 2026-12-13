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

## Web contract

Edit [the OpenAPI contract](../api/openapi.yaml) and its synthetic examples
together. Run `pnpm api:generate` here and commit the regenerated files in
`src/shared/api/`. Only the generator uses TypeScript 5.9.3 through a
version-scoped pnpm hook because it needs the compiler API. The application
keeps its pinned TypeScript 7 compiler and strict checks.

`pnpm api:check` validates local references, operation and event examples,
and compares fresh output in memory without updating the checkout.
It runs for API-only edits too. No backend or Go installation is needed.

Use [the API notes](../api/README.md) for session, setup, replay, error
and report rules. The client exports typed calls and returns the validated
JSON body. `ApiFailure` carries a safe code, optional HTTP status and
diagnostics. Local failures use `INVALID_REQUEST`, `INVALID_RESPONSE` or
`TRANSPORT_ERROR`. Importing the modules has no network or storage effects.

```ts
import { createApi } from "./src/shared/api/client";
import { decodeEvent, streamUrl } from "./src/shared/api/events";

const api = createApi();
async function recover(id: string) {
  await api.session();
  const snapshot = await api.status(id);
  if (snapshot.report !== "pending") return snapshot;
  const url = streamUrl(id, snapshot.sequence);
  return { snapshot, url };
}
```

W04 can supply static exchanges through `createApi(transport)`, where
`transport` accepts a Request and returns a promise of a Response. Reuse
the generated `schema.ts` types and `validation.json` data. Keep examples
and mock handlers out of the production entry point. W08 owns opening and
closing EventSource. Pass the last applied sequence and the browser message
to `decodeEvent(id, sequence, message)`. Handle `apply`, `ignore` or `refresh`
as described in the API notes. The decoder never schedules retries.

## Development

Run `pnpm dev` and open the loopback address that Vite prints. Home (`#/`)
shows the scenario verdict key. Online Assessment (`#/assessment`) has an
empty state until the assessment flow is available. Both sections work on
a static host. Stop the server with Ctrl+C.

Use the header buttons to switch language or theme. The first Tab reveals
the skip link. Enter moves focus to the main landmark. Changing section
moves focus there too. Switching language or theme keeps focus on the
control. The only persisted values are `gateproof.locale` (`en` or `ru`)
and `gateproof.theme` (`dark` or `light`). Defaults are English and dark.
If local storage is unavailable, the choices work in memory.

## Design system

The [dark English](docs/dark.png), [light Russian](docs/light.png) and
[narrow Russian](docs/mobile.png) previews show the same verdict key.
The [assessment preview](docs/assessment.png) shows the second section.

Use the Tailwind tokens in `src/main.css` for both themes. Use `canvas` and
`panel` for surfaces, `selected` for hover and selection, `primary` and
`secondary` for text and `accent` for active navigation and focus. Use
`control` for essential edges and reserve `line` for decorative dividers.
Check text at 4.5:1 contrast and focus and control cues at 3:1 or higher.
The header moves navigation to a second row at narrow widths. Keep 12 px
gaps between controls and 16 px panel padding. Use system fonts, bundled
icons and local assets. Never fetch fonts or messages from a CDN.

Compose shared controls from `src/shared/ui/`. Give each icon button a
localized accessible name. For example, a two-state toggle uses
`<Button variant="icon" aria-label={t("darkTheme")} aria-pressed={dark} onClick={toggleTheme}>`
with a decorative icon inside. Group related content in `Panel`.
Present caller-supplied values independently, as in this component example.

```tsx
<Panel>
  <TechnicalLabel>TLS-001</TechnicalLabel>
  <Status value="DETECTED" severity="critical" incomplete />
</Panel>;
```

The client preserves the supplied verdict even when coverage is incomplete.
The engine owns evaluation and metrics. Keep IDs, commands, statuses,
verdicts, severity codes and YAML/JSON values unchanged. Render external
labels as text. Use only known keys when looking up translations.

Add the same message key to both dictionaries in
`src/shared/i18n/messages.ts`, then use `t("verdicts")` or the new key
from `useTranslation()`. Provide accessible names in both languages.
The component tests check key parity and English fallback.

## Verification

Run the same checks as [Web CI](../.github/workflows/web-ci.yml) after setup.

```sh
pnpm api:check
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
unexpected requests. It exercises keyboard navigation, history, contrast
and both sections in both languages and themes at 320 and 1280 CSS pixels.
Each layout gets an axe-core scan. Rebuild after edits. To inspect the build manually,
run `pnpm preview` and stop it before running the browser test. The test
fails if the port is occupied.

The Go workflow remains independent. Web dependencies, browser reports and
generated assets stay out of version control.
