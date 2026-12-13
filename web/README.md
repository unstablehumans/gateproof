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

## UI Preview

Open the [GitHub Pages preview](https://unstablehumans.github.io/gateproof/)
and choose **Screen and state** or use the arrows
under the header. Each selection has a shareable hash link. Try
[the incomplete report](https://unstablehumans.github.io/gateproof/#/assessment/face0001-4123-4fdb-8f6e-0123456789ab/report)
and switch language and theme without losing the selection. See the
[desktop](docs/preview.png) and [mobile](docs/preview-mobile.png) examples.

Для просмотра [интерфейса](https://unstablehumans.github.io/gateproof/)
выберите **Экран и состояние** или используйте стрелки под шапкой.
Ссылку на выбранный экран можно скопировать из адресной строки.
Все данные синтетические. Проверки не запускаются.

Build from a Git checkout with the setup above. No backend, Go, session
or development mock is needed.

```sh
pnpm build:preview
pnpm serve:preview
```

Open http://127.0.0.1:4175/gateproof/ and stop the server before running
Playwright. Only `dist-preview/` goes to Pages. The ordinary `pnpm build`
and `pnpm preview` use `dist/` and retain session checks. The production
guard checks both module graphs including workers and output files.
Preview-only code, translations, styles and data stay under `preview/`.
The build reads selected W04 cases locally. Browser reads use memory
through the W03 client. No API is served. Reload restarts the simulation.
The synthetic access deadline is one day from opening a case. Loading
waits until you navigate away. The expired case always denies access.

### Explore Home and the Demo Report

On [Home](docs/home.png), choose **Set up an assessment** to reach the
empty Online Assessment entry. **Set up project** opens the Git form.
Navigation alone starts no session or project inspection.

Return to Home and choose **View demo report**, or open the
[Demo Report](https://unstablehumans.github.io/gateproof/#/assessment/demo)
directly. The same fictional example ships in the application and Preview.
No assessment ran. The demo has no access deadline or JSON download.
Actual reports require the owning session, including for download.

Filter by **Status** `DETECTED` and **Gate** `tests`. Press Enter on
**Details** for REL-001. The matrix shows the timeout. The finding on
line 42 of `orders/store.go` came from `lint`. Change language to read
the translated recommendation. Add category `QLT` for zero matches, then
reset to compare both scenarios.

На главной странице нажмите **Настроить оценку**, затем **Настроить
проект**, чтобы открыть форму Git. Переход на страницу не создаёт
сессию и не запускает проверку проекта.

Вернитесь на главную и нажмите **Открыть демо-отчёт**. В этом
вымышленном примере оценка не запускалась. Срока доступа и скачивания
JSON нет. Реальный отчёт можно просматривать и скачивать только в
сессии владельца.

Выберите статус `DETECTED` и проверку `tests`. Нажмите Enter на кнопке
**Подробности** в строке REL-001. В матрице виден таймаут, а в
[подробностях](docs/demo-mobile.png) видно, что ошибку в строке 42
файла `orders/store.go` обнаружила проверка `lint`. Смените язык,
чтобы прочитать перевод рекомендации. Выберите категорию `QLT` для
пустой выборки и нажмите **Сбросить фильтры**, чтобы вернуть обе строки.

### Review scenario analysis

In **Incomplete report**, scroll to **Scenario analysis**. Set **Status**
to `DETECTED` and **Gate** to `unit`. REL-001 remains in both tables,
with an incomplete detection and a gate timeout. Switch to **Multiple
categories** and choose `DETECTED` and `QLT` for zero matches. **Reset
filters** restores REL-001 and QLT-001. Changing language or theme keeps
filters. Switching cases or reloading a link clears them.

В **Неполном отчёте** найдите **Анализ сценариев**. Выберите статус
`DETECTED` и проверку `unit`. В обеих таблицах останется REL-001.
Сценарий обнаружен, а проверка `unit` завершилась с вердиктом
`TIMEOUT`. Перейдите к примеру **Несколько категорий** и выберите
`DETECTED` и `QLT`. Совпадений нет. Нажмите **Сбросить фильтры**,
чтобы увидеть REL-001 и QLT-001. При смене языка или темы фильтры
сохраняются, при смене примера или перезагрузке страницы сбрасываются.

### Add a preview case

The [case list](preview/cases.ts) covers Home, Demo Report, Online Assessment entry and setup,
complete and incomplete results, no escapes, partial cancellation, empty
summaries, multiple categories, baseline failure with and without a
document, failure, timeout, cancellation, loading, pending, expired,
missing and read failure. The multi-category case intentionally includes
an unresolved escape and a literal markup-like label. **Sparse gates**
distinguishes duplicate names, missing runs and missing verdicts.
**Many gates** exercises long names and wrapping. **No gate runs**
retains a cancelled row with the gate control disabled. **No scenarios**
omits filtering entirely. **Empty summaries** still has a scenario.

1. For a new screen, register its path in [paths.ts](src/app/paths.ts)
   and use the real route in the shell. Keep both primary destinations.
2. First add the expected key and visible result in
   [preview.spec.ts](e2e/preview.spec.ts). Build both artifacts and run
   `pnpm exec playwright test e2e/preview.spec.ts` to see the missing case.
3. Add a row in `preview/cases.ts`. For another report use a fresh stable
   number, a unique key, EN/RU labels and a synthetic W03 report or
   snapshot. Preserve published IDs. For example, a timeout variant with
   no gates could use `entry(26, "early-timeout", "Early timeout", "Ранний таймаут", { state: "TIMEOUT" })`.
   Supply facts directly and avoid computing verdicts or rates. Never
   pass through unknown operations to the network.
4. Rebuild and run all checks below. Inspect mobile and desktop screenshots
   in `test-results/`. No workflow edit is needed for additional cases.

### Publication and recovery

Set the repository Pages source to GitHub Actions and allow only the
`main` branch in the `github-pages` environment. The
[Pages workflow](../.github/workflows/pages.yml) queues every push to
main, including documentation edits. It calls Web CI, which tests both
outputs and checks the preview file inventory and Git revision before
upload. PRs run Web CI without uploading or deploying. Only the deployment
job has Pages write and OIDC permissions. It checks ancestry before
publishing. The final job opens the returned URL in Chromium, allowing
bounded retries for propagation. Reproduce a live check from the matching
checkout with the URL reported by Actions.

```sh
PAGE_URL=https://unstablehumans.github.io/gateproof/ GITHUB_SHA="$(git rev-parse HEAD)" node e2e/verify.ts
```

A failed build leaves the last site intact. If a deployment or live check
fails, inspect the URL, expected revision, environment policy and workflow
logs. Retry a transient failure on the current revision. For broken
content, revert through a reviewed PR and verify the resulting deployment.
Unpublish immediately if sensitive content is exposed. Synthetic checks
cannot verify real assessments or production session security.

## Project setup

In [UI Preview](https://unstablehumans.github.io/gateproof/#/assessment?case=project),
choose **Project targets** and press **Inspect project**. Select `api`,
then use the arrow keys to select `worker`. Only one target can be
selected. In **Ambiguous targets**, both `api` entries share an ID and
`external` has an unsupported language. Only `worker` is available.
Try **No configuration** and **No targets** to compare independent cases.
See [desktop](docs/project-setup.png) and [mobile](docs/project-setup-mobile.png).

The Preview uses read-only synthetic examples. Select another case and
press **Inspect project** to try an invalid URL, held loading, a rejected
source, policy denial, unsupported language, lost access, unavailable
service or inspection failure. Reload to restore the example. Only a
fixed case key goes in the hash. No repository or service is contacted.

For editable fields, run `pnpm dev:mock` locally. In **Online Assessment**
choose **Set up project** and enter `https://git.example.test/team/sample.git`.
Leave the ref empty or try `main`, `v1.0` or the displayed commit SHA.
**Inspect project** creates or resumes a session and requests language
capabilities and inspection. Editing either field clears the result.
Leaving setup or losing access clears the draft. Continue to
[configuration](#configuration) to check the selected target.

В [превью](https://unstablehumans.github.io/gateproof/#/assessment?case=project)
выберите **Объекты оценки** и нажмите **Проверить проект**. Выберите
`api`, затем стрелкой переключитесь на `worker`. В примере **Повтор ID**
доступен только `worker`. Для проверки других состояний выберите пример
и снова нажмите **Проверить проект**. Чтобы восстановить исходные данные,
обновите страницу. Превью работает с готовыми примерами без обращения к Git.

Для ввода адреса запустите `pnpm dev:mock`. В разделе **Онлайн-оценка**
нажмите **Настроить проект**, укажите `https://git.example.test/team/sample.git`
и ветку `main`. Нажмите **Проверить проект** и выберите объект. Измените
ветку на `v1.0`. Предыдущий выбор сбросится. Проверка не запускает оценку.

## Configuration

After inspection, choose **Validate configuration** to check the root
`.gateproof.yaml` at the resolved SHA. The server keeps this document
private. To replace it, select **Use my YAML** and type text, choose
**Load template** or **Load file**. Without a repository configuration
the explicit editor opens empty. Validation never starts an assessment.

Use synthetic data only. With `pnpm dev:mock`, select `worker` for the
sample project, load [explicit.yaml](mock/explicit.yaml) including its
final newline and validate. Use **Clear target** and validate again to
discover `api`. No target is selected automatically. Replace the text with
`version: synthetic-private-value` without a final newline to see the
error at line 1, column 10. The mock supports [fixed inputs](#inputs).
See [a valid template](docs/configuration.png).

The file stays local until validation sends the full explicit document.
Keep it free of secrets. UTF-8 documents can be up to 1 MiB. The mock
also caps the whole JSON request at 1 MiB, so escaping and other fields
can make a valid-size document too large to send. Unedited imports keep
their original line endings. Editing uses browser LF line endings.
Changing the document or target clears validation. An obsolete revision
requires a new inspection.

In [YAML diagnostics](https://unstablehumans.github.io/gateproof/#/assessment?case=config-diagnostics),
choose **Inspect project**, **Use my YAML**, **Load file** and
**Validate configuration**. Try **Apply sample edit** and validate again.
Preview uses fixed local examples without opening real files. Follow
the steps beside the case selector to explore other outcomes.

После проверки проекта нажмите **Проверить конфигурацию**. Файл
`.gateproof.yaml` остаётся на сервере. Чтобы полностью заменить его,
выберите **Свой YAML**. В режиме `pnpm dev:mock` можно ввести текст,
загрузить файл UTF-8 до 1 МиБ или выбрать **Загрузить шаблон**.
Мок ограничивает и весь JSON-запрос одним МиБ. Используйте только
синтетические данные без секретов.

Выберите `worker`, загрузите [пример](mock/explicit.yaml) с завершающим
переносом строки и проверьте конфигурацию. Нажмите **Снять выбор**
и повторите проверку, чтобы увидеть `api`. Оценка не запускается.

В [примере с ошибками](https://unstablehumans.github.io/gateproof/#/assessment?case=config-diagnostics)
нажмите **Проверить проект**, **Свой YAML**, **Загрузить файл** и
**Проверить конфигурацию**. Сравните результат со
[снимком мобильной версии](docs/configuration-mobile.png). Нажмите
**Изменить пример** и повторите проверку. Превью работает с готовыми
примерами и не запрашивает доступ к файлам.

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

## Local mock API

Run `pnpm dev:mock` and open the printed `http://127.0.0.1` address in a
dedicated browser profile. Cookies on one host span ports. The mock uses
the v1 HttpOnly cookie and holds data in memory for 15 minutes from
bootstrap. It accepts 32 sessions, 64 reviews ready for launch per session
and eight simultaneous subscribers per run. Restart to reset all state.
Use synthetic inputs only. No source is contacted and no command runs.
The mock cannot establish backend safety or live assessment behavior.

Home and opening the project form make no API calls. Try this
in the browser developer console on the mock origin. All calls use the
W03 client. W08 owns the eventual browser subscription and recovery logic.

```js
const { createApi } = await import("/src/shared/api/client.ts");
const { streamUrl, decodeEvent } = await import("/src/shared/api/events.ts");
const api = createApi();
await api.bootstrap();
const url = "https://git.example.test/team/sample.git";
const { revision } = await api.inspect({ url, ref: "main" });
const setup = {
  url,
  revision,
  target_id: "api",
  config: { source: "repository" },
};
const { assessment_id, catalog_version } = await api.validate(setup);
const launch = {
  assessment_id,
  setup,
  catalog_version,
  native_acknowledged: true,
};
const initial = await api.launch(launch);
let cursor = initial.sequence;
const events = new EventSource(streamUrl(assessment_id, cursor));
events.onerror = () => events.close();
events.onmessage = async (message) => {
  const update = decodeEvent(assessment_id, cursor, message);
  if (update.action === "ignore") return;
  if (update.event) cursor = update.event.sequence;
  if (update.action === "refresh") {
    events.close();
    console.log(await api.status(assessment_id));
  }
};
```

Save the ID before reloading. Recreate the client, call `api.session()` and
`api.status(assessment_id)`, then subscribe after the returned sequence
if still active. A disconnect leaves the run advancing every 500 ms.
After completion use `await api.report(assessment_id)` for the same JSON
used for display and download. Open the [report overview](#report-overview)
before ending access with `await api.endSession()`.

### Inputs

- Use the sample URL above or `https://git.example.test/private/sample`
  with no ref, `main`, `v1.0` or the returned SHA. Ref `unsupported` gives
  a language error. `https://git.example.test/team/empty.git` has no
  repository config. Other sources are denied.
- Omit the target for discovery. With repository config choose `api` or
  `worker`. For explicit YAML use `{ source: "explicit", yaml }` with the
  exact [sample file](mock/explicit.yaml) including its trailing newline.
  It resolves `api` and uses 10.5 seconds and 4096 bytes. The command-free
  template and the [W03 one-hour example](../api/examples/setup.json)
  demonstrate discovery and a capped timeout without launch. Other
  documents yield errors. No general YAML validation takes place.
- Use `standard` (default), `extended` or `custom` with the sample category
  `REL` and IDs `REL-001` and `REL-002`. Both entries are standard.
  For example, set `setup.selection` to
  `{ profile: "custom", include: { ids: ["REL-001"] } }` before review.
  Preserve the exact setup and supply the resolved target on launch.

### Repeatable cases

Select a case at startup, for example
`GATEPROOF_MOCK_CASE=baseline pnpm dev:mock`. Unknown names fail startup.
Ordinary development, production builds and preview have no mock API.

| Case                   | Expected result                                                                                                                                      |
| ---------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------- |
| `success` (default)    | Completed report. REL-001 has confirmed detection with incomplete coverage and a gate timeout. REL-002 is missed.                                    |
| `baseline`             | Separate baseline failure, no scenarios.                                                                                                             |
| `failure`, `timeout`   | Failure after baseline or timeout after one scenario. These and failed baseline have unavailable reports.                                            |
| `queue`, `unavailable` | Launch fails with 429 or 503 before acceptance.                                                                                                      |
| `stale`                | Launch lowers the timeout cap to 60 seconds. Review again after a 409. The explicit 10.5-second setup remains valid.                                 |
| `lost`                 | The first launch disconnects after acceptance. Read status by the reviewed ID and explicitly retry the same launch to recover the existing run.      |
| `logs`                 | 110 additional masked logs. Reopen after 0 once sequence exceeds 32 for reset. Read status for the current cursor and truncated tail after 100 logs. |
| `expiry`               | Access ends after two seconds, including active streams. Protected calls return 401.                                                                 |

For a partial report, call `await api.cancel(assessment_id)` while REL-001
is running its first gate (steps 7–8 of the default run). Other active
cancellations omit the report. Cancellation during FINALIZING leaves
completion in control. A pending report returns 409 REPORT_PENDING.
A terminal run with no report returns 409 REPORT_UNAVAILABLE. Optional
report fields remain provisional as documented in the API notes.
For precise timing, run `pnpm exec vitest run mock/http.test.ts` with
its manual clock, including dropped connections and replay cursor tests.

## Report overview

Complete the [mock walkthrough](#local-mock-api) in a dedicated local browser
profile. Once the final status appears in the console, open the report in
the same tab with the ID from the walkthrough.

```js
location.hash = `/assessment/${assessment_id}/report`;
```

The direct link is `#/assessment/:id/report`. Only the owning session can
read the assessment. Opening this link reads the current session, then the
snapshot, then the report if available. The ID grants no access by itself.
The time shown is the fixed session deadline in UTC. Reload before expiry
to read the latest snapshot. A pending view does not poll. Expiry or a
401 clears the results. After `await api.endSession()`, reload to verify
that the session is unavailable. Another tab ending the session is detected
on the next protected read.

- In the default case expect REL-001 (DETECTED, incomplete) and REL-002
  (MISSED), 50% detection and 100% scenario coverage. Switch theme or
  language without reloading. See the [default run](docs/report.png) and
  [single-scenario example in Russian](docs/report-mobile.png).
- Repeat with the [cancellation case](#repeatable-cases) to compare N/A
  effectiveness rates with 0% coverage. Start the server with
  `GATEPROOF_MOCK_CASE=baseline pnpm dev:mock` and repeat the walkthrough
  to inspect failed baseline gates without a report document.
- Category summaries, high and critical escapes and completeness flags
  remain provisional. Missing summaries stay unavailable. The UI never
  recomputes them. Before live integration, the owners of changes 07 and
  10 need to reconcile the empty root path in the Go report with the
  nonempty target path required by Web v1.

### Read the matrix and scenario table

In the default mock, REL-001 has `vet` DETECTED and `unit` TIMEOUT.
REL-002 has MISSED for both. Compare the [desktop](docs/analysis.png)
and [mobile](docs/analysis-mobile.png) layouts. Use the same
[filter steps](#review-scenario-analysis) as in the incomplete preview
case. Add category `REL` and severity `high`. Only REL-001 remains.
The overview still covers both scenarios. Reset to compare both gates.

Status matches the scenario verdict. All four filters apply together.
Gate matches an exact run name and limits the matrix to that column.
The matching count uses the retained rows, even if the assessment ended
early. Row numbers follow report order and stay stable during filtering.

Only a unique run with an explicit provisional verdict can supply a cell.
**No run recorded** means the scenario has no record for that gate.
**Verdict unavailable** means the run lacks a verdict, as in the partial
cancellation example. **Ambiguous gate** means several runs share the
name within one scenario. The UI never infers a verdict from a baseline
result, exit code, timeout flag or finding count.

### Inspect evidence and download the report

In the default mock or **Incomplete report** in Preview, keep the
`DETECTED` and `unit` filters. Focus **Details** on row #1 REL-001 and
press Enter. The [expanded row](docs/evidence.png) still includes both
runs. The finding on line 4 of `sample.go` belongs to `vet` (run #1).
`unit` timed out. Switch language to read the translated recommendation
and press Space to collapse the row.

Choose **Download JSON**. Compare `gateproof-<assessment_id>.json` with
`await api.report(assessment_id)` in the mock. The file contains both
scenarios and both translations. Each click checks the current report
against the displayed document. End the mock session with
`await api.endSession()` and try again. Access loss clears the report
and prevents download. The original UTC deadline still applies.

In Preview, **Unresolved evidence** shows duplicate `vet` runs, an
unspecified gate and an unmatched `Vet`. Only one exact match within
the scenario can identify a run. **Partial cancellation** retains
details and a downloadable report. **Baseline report** allows download
without scenarios. **Failed baseline** has no document to save.

Try **Download JSON** in the four Preview cases labelled **JSON**.
In **waiting**, switch cases to cancel the read. **Changed** and
**access lost** clear the results without saving. In **retry**, click
again to download after the first failure.

В примере **Неполный отчёт** оставьте фильтры `DETECTED` и `unit`.
Перейдите к кнопке **Подробности** в строке #1 REL-001 и нажмите Enter.
В [раскрытой строке](docs/evidence-mobile.png) видны оба запуска.
Проблему в строке 4 файла `sample.go` нашла проверка `vet` (запуск #1).
Проверка `unit` завершилась по таймауту. Смените язык, чтобы прочитать
перевод рекомендации. Пробел сворачивает строку. **Скачать JSON**
сохраняет весь отчёт с обоими сценариями и переводами.

В примере **Неясный источник** два запуска `vet`, одна проблема без
указания проверки и одна со ссылкой на `Vet`. Для привязки нужно одно
точное совпадение в сценарии. В примере **Частичный отчёт** доступны
подробности и JSON. **Отчёт о сбое** можно скачать без сценариев.
В примере **Сбой базовой проверки** документа нет.

Нажмите **Скачать JSON** в каждом из четырёх примеров **JSON**.
В режиме **ожидание** смените пример, чтобы прервать запрос. В режимах
**изменён** и **нет доступа** результаты исчезнут без сохранения файла.
В режиме **повтор** нажмите кнопку ещё раз после ошибки. Чтобы проверить
истечение сессии, выберите **Сессия истекла**.

## Development

Run `pnpm dev` and open the loopback address that Vite prints. Home (`#/`)
shows the scenario verdict key. Online Assessment (`#/assessment`) opens
[project setup](#project-setup). Both sections open on a static host. Stop the server with Ctrl+C.

Use the header buttons to switch language or theme. The first Tab reveals
the skip link. Enter moves focus to the main landmark. Changing section
moves focus there too. Switching language or theme keeps focus on the
control. The only persisted values are `gateproof.locale` (`en` or `ru`)
and `gateproof.theme` (`dark` or `light`). Defaults are English and dark.
If local storage is unavailable, the choices work in memory.

## Design system

The [dark English](docs/dark.png), [light Russian](docs/light.png) and
[narrow Russian](docs/mobile.png) previews show the same verdict key.
The [setup example](docs/project-setup.png) shows the second section.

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
pnpm build:preview
pnpm test:e2e
```

Biome checks formatting and lint rules without writing changes. TypeScript
checks the application, tests and tool configuration. Vitest runs component
tests once. Vite builds `dist/index.html` and `dist/assets/` for a static
server rooted at `dist/`.

Playwright starts its own preview on `127.0.0.1:4173` and a separate mock
development server on `127.0.0.1:4174`, plus UI Preview on `127.0.0.1:4175/gateproof/`. It checks native SSE, session
isolation and reload against the mock. The preview suite checks
the built page on first load and reload, including asset failures and
unexpected requests. It exercises keyboard navigation, history, contrast
and both sections in both languages and themes at 320 and 1280 CSS pixels.
Each layout gets an axe-core scan. Rebuild after edits. To inspect the build manually,
run `pnpm preview` and stop it before running the browser test. The test
fails if any of these ports is occupied.

The Go workflow remains independent. Web dependencies, browser reports and
generated assets stay out of version control.
