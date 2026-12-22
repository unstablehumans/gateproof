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

## Manual review

Run `pnpm dev:mock` from `web/` and open the printed loopback address in
a dedicated browser profile. Use synthetic data only. Start with Home and
the demo, try [project setup](#project-setup) and [configuration](#configuration),
then follow the [local mock API walkthrough](#local-mock-api) for a
report and JSON download. Use the `v2` case to try HTML too. Stop the server with Ctrl+C.

Для ручной проверки установите указанные выше версии Node.js и pnpm.
В каталоге `web/` выполните `pnpm install --frozen-lockfile`, затем
`pnpm dev:mock`. Откройте показанный локальный адрес в отдельном профиле
браузера. Используйте только синтетические данные. Начните с главной
страницы и демо-отчёта, проверьте проект и YAML. Для отчёта со скачиванием
JSON пройдите [запуск оценки](#local-mock-api). Для проверки HTML выберите
сценарий `v2`. Ctrl+C остановит сервер.

### Explore Home and the Demo Report

On [Home](docs/home.png), choose **Set up an assessment** to reach the
empty Online Assessment entry. **Set up project** opens the Git form.
Navigation alone starts no session or project inspection.

Return to Home and choose **View demo report**, or open
`#/assessment/demo` directly. This fictional example ships in the application.
No assessment ran. The demo has no access deadline or JSON download.
Online reports require the owning session, including for download.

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

## Project setup

In **Online Assessment** choose **Set up project** and enter
`https://git.example.test/team/sample.git`. Leave the ref empty or try
`main`, `v1.0` or the displayed commit SHA. **Inspect project** creates
or resumes a session and requests language capabilities and inspection.
Select `api`, then use the arrow keys to select `worker`. Only one target
can be selected. Compare [desktop](docs/project-setup.png) and
[mobile](docs/project-setup-mobile.png). Editing either field clears the
result. Leaving setup or losing access clears the draft.

В разделе **Онлайн-оценка** нажмите **Настроить проект**, укажите
`https://git.example.test/team/sample.git` и ветку `main`. Нажмите
**Проверить проект** и выберите `api`. Стрелкой переключитесь на `worker`.
Изменение адреса или ветки сбрасывает результат. При выходе из раздела
или потере доступа черновик удаляется. Проверка не запускает оценку.

## Configuration

After inspection, choose **Validate configuration** to check the root
`.gateproof.yaml` at the resolved SHA. The server keeps this document
private. To replace it, select **Use my YAML** and type text, choose
**Load template** or **Load file**. Without a repository configuration
the explicit editor opens empty. Validation never starts an assessment.

1. With `worker` selected, validate the repository file. Switch to
   **Use my YAML** and load [explicit.yaml](mock/explicit.yaml) including
   its final newline. Validate again. The file defines only `api`.
2. Choose **Clear target** and validate again to discover `api`.
   No target is selected automatically.
3. Replace the text with `version: synthetic-private-value` without a final
   newline and validate. Expect a diagnostic at line 1, column 10.
4. Choose **Load template**, confirm replacement and validate the
   [corrected document](docs/configuration.png). The mock accepts
   [fixed inputs](#inputs) only.

The file stays local until validation sends the full explicit document.
Keep it free of secrets. UTF-8 documents can be up to 1 MiB. The mock
also caps the whole JSON request at 1 MiB, so escaping and other fields
can make a valid-size document too large to send. Unedited imports keep
their original line endings. Editing uses browser LF line endings.
Changing the document or target clears validation. An obsolete revision
requires a new inspection.

Выберите `worker` и нажмите **Проверить конфигурацию**. Файл
`.gateproof.yaml` остаётся на сервере. Выберите **Свой YAML**, нажмите
**Загрузить файл** и откройте [пример](mock/explicit.yaml) с завершающим
переносом строки. Проверьте конфигурацию. В файле есть только `api`.
Нажмите **Снять выбор** и повторите проверку, чтобы увидеть `api`.

Замените текст на `version: synthetic-private-value` без переноса строки
в конце и повторите проверку. Сравните [диагностику](docs/configuration-mobile.png)
в строке 1, столбце 10. Нажмите **Загрузить шаблон**, подтвердите замену
и проверьте документ ещё раз. Оценка не запускается. Используйте файлы
UTF-8 до 1 МиБ без секретов. Весь JSON-запрос тоже ограничен одним МиБ.

### Try a single directory

Validate the sample repository file. Under **Select one target**, enter
`services/api/internal` in **Target directory**. Validate again. Check
`custom:go:services/api/internal`, the root `go.mod` and both gate directories.
Try `services/api` to see the original `api` identity. A path edit clears
confirmation and acknowledgment. Clear the path to return to discovery.
Loading [explicit.yaml](mock/explicit.yaml) resets the permission. Validate
it to see the restricted list without a path field.

Проверьте файл из репозитория примера. Введите `services/api/internal` в поле
**Каталог оценки** и повторите проверку. Сверьте идентификатор
`custom:go:services/api/internal`, корневой `go.mod` и рабочие каталоги обеих
проверок. Для пути `services/api` сохранится идентификатор `api`. При изменении
пути подтверждение запуска сбрасывается. Очистите поле, чтобы вернуться к
списку. Загрузите [explicit.yaml](mock/explicit.yaml) и проверьте его.
Останется только список без поля для пути.

## Scenario selection

After inspection, choose **Load catalog**. Open **Conditions** under
REL-001. The catalog describes when a scenario applies. The engine
checks applicability during assessment. You can still validate the
configuration without loading the catalog.

После проверки проекта нажмите **Загрузить каталог**. Раскройте
**Условия** под REL-001. При оценке движок проверит, применим ли
сценарий. Проверить конфигурацию можно и без загрузки каталога.

Select **custom**. Include category REL and scenario REL-001, then
exclude REL-002. Validate to see only REL-001. Exclude REL as well and
validate to see the rejection. Clear that exclusion and retry. Choose
**Use configuration** to clear all overrides and validate again. The
sample repository selects both scenarios.

Выберите **custom**. Включите категорию REL и сценарий REL-001,
исключите REL-002 и проверьте конфигурацию. Останется только REL-001.
Исключите также REL и повторите проверку, чтобы увидеть ошибку.
Снимите это исключение и повторите проверку. Выберите **Из конфигурации**,
чтобы сбросить фильтры. После проверки примера из репозитория в списке
будут оба сценария.

### Review effective settings

Choose `worker` with the repository file and validate. Compare the
[selection](docs/selection.png) and [effective settings](docs/review.png).
Only the service determines the selected IDs, gate names and limits.
Changing a filter, target or document clears the review. If the catalog
changes, reload it explicitly, choose the filters again and revalidate.

Clear the target, upload [the exact file](mock/explicit.yaml) and validate.
Discovery lists `api` without choosing it. Select it and validate again.
Expect `vet`, `unit`, 10.5 seconds and 4096 bytes per gate. Load the
template, confirm and validate to see an incomplete review with no gates.
Validation never starts an assessment.

Выберите `worker` и проверьте файл репозитория. Сравните
[выбор сценариев](docs/selection-mobile.png) и
[итоговые настройки](docs/review-mobile.png). Сервер определяет набор
сценариев, проверки и лимиты. При изменении фильтров, объекта или YAML
сводка исчезнет. Если версия каталога изменилась, обновите его, заново
задайте фильтры и повторите проверку.

Снимите выбор объекта, загрузите [пример файла](mock/explicit.yaml)
и проверьте его. Выберите найденный объект `api` и повторите проверку.
В сводке появятся `vet`, `unit`, лимит 10,5 секунды на оценку и 4096 байт
на вывод каждой проверки. Загрузите шаблон, подтвердите замену и проверьте
его. В нём нет проверок. Оценка не запускается.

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

## Open a saved JSON report

After the [mock walkthrough](#local-mock-api), save the report with
**Download JSON**. You can also use CLI JSON or the JSON downloaded
inside a standalone HTML report. On Home choose **Open JSON report**
to reach the [local reader](docs/import.png) at `#/assessment/import`.
Select one file or drop it in the dashed area. No server access is
needed once the production page has loaded.

For the mock example, filter by **Gate** `unit` and expand **Details**
for REL-001. Compare the timeout with the finding from `vet` in the
[filtered report](docs/import-report.png). Change language and theme
with the details open. Drop an HTML file to see the [JSON error](docs/import-mobile.png),
then reopen the original JSON file.
**Close report**, navigation away and reload clear the in-memory copy.
The original file remains on disk. Opening a file neither restores
online access nor verifies who produced the report.

Use one UTF-8 JSON document, schema 1 or 2, up to 64 MiB. The reader
rejects duplicate keys, private schema 2 fields and malformed reports.
It hides unsafe legacy details and leaves missing results unspecified.
The browser limits nesting to 12 steps and counts at most 250,000 values
including containers. The matrix allows 20,000 cells and 4,194,304 UTF-16
code units of repeated gate labels. A report over a limit produces an
error without displaying a truncated result.

## Local mock API

Run `pnpm dev:mock` and open the printed `http://127.0.0.1` address in a
dedicated browser profile. Cookies on one host span ports. The mock uses
the HttpOnly cookie `gateproof_mock_session` at `/api/v1`, a 30-minute
setup window and 24-hour retention
for each completed or interrupted run. It accepts 32 sessions, 64 reviews ready for launch per session
and eight simultaneous subscribers per run. Restart to reset all state.
Use synthetic inputs only. No source is contacted and no command runs.
The mock cannot establish backend safety or live assessment behavior.

The mock ignores the real server's `gateproof_session` cookie. Both
servers can receive both cookies, so use only trusted local services.
If **Access ended** repeats after using an older mock on `127.0.0.1`,
try a separate browser profile. Alternatively, in browser storage remove
only `gateproof_session` with path `/api/v1` on that host. Keep the cookie
at `/`. Inspect the approved repository again and check the resolved SHA.

### Launch and follow an assessment

1. Inspect `https://git.example.test/team/sample.git`, choose `api` and
   validate **Repository file**. Alternatively load [explicit.yaml](mock/explicit.yaml)
   with its final newline, select `api` and validate again. Discovery alone
   cannot launch. Check the SHA, gates, scenarios and effective limits.
2. Read **Native execution**. Real gates run under the host account without
   container isolation. Use trusted projects and environments with no
   production access. In this synthetic walkthrough, check the acknowledgment
   and choose **Launch assessment**. Changing the review resets consent.
   Launch clears the draft even if the request is refused.
3. Follow the [progress screen](docs/execution.png). Inspect baseline gate
   outcomes, scenario counts and masked logs. Expand **Current disk usage**
   with Enter. Check that each count stays beside its category, even for
   [large byte counts](docs/disk-large-mobile.png). Reload during RUNNING.
   The same session reads status and resumes from the latest sequence.
   Refresh never submits a new job. If [updates pause](docs/execution-recovery.png), use **Check status**.
4. After COMPLETED, choose **Open report** and try [JSON download](#inspect-evidence-and-download-the-report).
   Repeat with **Cancel assessment** during RUNNING. The current state stays
   visible until confirmation. Closing the page does not cancel the run.

The address is `#/assessment/:id/execution`. A lost response triggers a
status check. If acceptance is still uncertain, check again or explicitly
choose **Retry launch** for the same ID and input. The browser discards
the retry payload at the setup cutoff. After that or after a reload,
only status checks are available. A launch already under review can
still start. Losing access or reaching the result deadline clears
protected data. Return to setup to start a new assessment.

### Запуск оценки

1. Проверьте проект `https://git.example.test/team/sample.git`, выберите
   `api` и проверьте конфигурацию из репозитория. Для своего YAML загрузите
   [пример](mock/explicit.yaml) с завершающим переносом строки, выберите
   `api` и повторите проверку. Сверьте SHA, проверки, сценарии и лимиты.
2. Прочитайте [предупреждение о запуске](docs/execution-warning.png). Реальные команды получают
   права учётной записи запуска без контейнерной изоляции. Нужны доверенные
   проект и среда без доступа к производственным системам. В этом примере
   мок не исполняет команды. Подтвердите доверие и нажмите **Запустить оценку**.
   Изменение настроек сбрасывает подтверждение. При запуске черновик удалится.
3. На экране [Ход оценки](docs/execution-mobile.png) проверьте результаты
   базовой проверки, счётчик сценариев и журнал. Обновите страницу во время
   RUNNING. Обновление страницы не прервёт оценку и не запустит её повторно.
   Раскройте [Диск сейчас](docs/disk-current-mobile.png) клавишей Enter.
   Если обновления остановились, нажмите **Проверить состояние**.
4. После COMPLETED нажмите **Открыть отчёт**, раскройте
   [Состав диска на пике](docs/disk-peak-mobile.png) и сравните значения
   с полем `resource_usage.disk.peak_breakdown` в скачанном JSON. В новом
   запуске нажмите **Отменить оценку** и дождитесь фактического результата.
   Закрытие страницы не отменяет оценку.

Если ответ на запуск потерян, приложение проверит состояние по тому же ID.
Пока результат неизвестен, можно проверить его снова или нажать **Повторить
запуск** для отправки того же запроса. После обновления страницы или
истечения срока настройки доступна только проверка состояния. Сервер
может завершить уже начатую проверку запроса и запустить оценку.
При утрате доступа или истечении срока результата данные исчезнут.

### Inputs

- Use the sample URL above or `https://git.example.test/private/sample`
  with no ref, `main`, `v1.0` or the returned SHA. Ref `unsupported` gives
  a language error. `https://git.example.test/team/empty.git` has no
  repository config. Other sources are denied.
- Omit the target for discovery. With repository config choose `api` or
  `worker`. For explicit YAML choose **Use my YAML** and load the exact
  [sample file](mock/explicit.yaml) including its trailing newline.
  It resolves `api` and uses 10.5 seconds and 4096 bytes. The command-free
  template and the [W03 one-hour example](../api/examples/setup.json)
  demonstrate discovery and a capped timeout without launch. Other
  documents yield errors. No general YAML validation takes place.
- Use `standard` (default), `extended` or `custom` with the sample category
  `REL` and IDs `REL-001` and `REL-002`. Both entries are standard.
  For one scenario, choose **custom** and include only REL-001 before review.

### Repeatable cases

Select a case at startup, for example
`GATEPROOF_MOCK_CASE=baseline pnpm dev:mock`. Unknown names fail startup.
Ordinary development, production builds and `pnpm preview` have no mock API.

| Case                   | Expected result                                                                                                      |
| ---------------------- | -------------------------------------------------------------------------------------------------------------------- |
| `success` (default)    | Completed report. REL-001 has confirmed detection with incomplete coverage and a gate timeout. REL-002 is missed.    |
| `baseline`             | Separate baseline failure, no scenarios.                                                                             |
| `slow`                 | Hold the first baseline command for eight extra seconds. Cancel while it runs to inspect interrupted history.        |
| `launch-failure`       | A baseline command fails to start. No gate start, exit code or duration appears in the log.                          |
| `failure`, `timeout`   | Failure after baseline or timeout after one scenario. These and failed baseline have unavailable reports.            |
| `queue`, `unavailable` | Launch fails with 429 or 503 before acceptance.                                                                      |
| `stale`                | Launch lowers the timeout cap to 60 seconds. Review again after a 409. The explicit 10.5-second setup remains valid. |
| `lost`                 | Launch disconnects after acceptance. The UI automatically finds the same run by ID without another launch.           |
| `logs`                 | 130 additional masked logs. After 100 entries the UI marks truncation and shows the latest 100 summaries.            |
| `expiry`               | Setup and each result expire independently after two seconds. Active work continues.                                 |
| `v2`                   | Full schema 2 results or a partial report if cancelled during the first scenario. Both JSON and HTML are available.  |

For a partial report, choose **Cancel assessment** while REL-001
is running its first gate (steps 7–9 of the default run: both scenarios
of the first wave have started, REL-001 has not completed). Other active
cancellations omit the report. Cancellation during FINALIZING leaves
completion in control. A pending report returns 409 REPORT_PENDING.
A terminal run with no report returns 409 REPORT_UNAVAILABLE. Optional
report fields remain provisional as documented in the API notes.
For precise timing, run `pnpm exec vitest run mock/http.test.ts` with
its manual clock, including dropped connections and replay cursor tests.

Для проверки ошибок перезапустите сервер с нужным вариантом, например
`GATEPROOF_MOCK_CASE=baseline pnpm dev:mock`. При BASELINE_FAILED сценарии
не запустятся. Сравните `queue` (очередь заполнена), `lost` (восстановление
по ID), `logs` (последние 100 записей) и `expiry` (по две секунды на настройку и хранение результата). В режиме `v2` доступны JSON и HTML.
Для частичного отчёта в обычном запуске отмените оценку, пока в REL-001
выполняется `vet`. При отмене на этапе FINALIZING оценка успеет завершиться.

## Report overview

For both export options run `GATEPROOF_MOCK_CASE=v2 pnpm dev:mock`.
Choose **Download HTML** and open the file with networking disabled.
Verify that filters and evidence work and **Download JSON** recovers
the entire original document. Legacy schema 1 supports only JSON.
A saved file contains project data and remains accessible after cleanup.

Запустите `GATEPROOF_MOCK_CASE=v2 pnpm dev:mock`. Нажмите **Скачать HTML**
и откройте файл без сети. Фильтры и подробности работают локально,
а **Скачать JSON** сохраняет полный отчёт. Для старой схемы 1 доступен
только JSON. Поле **Доступен до** показывает время удаления результата
в UTC. По умолчанию это 24 часа после завершения оценки. Перезапуск
сервера, отзыв доступа или потеря cookie закроют доступ раньше. Сохранённые
файлы содержат данные проекта и не удаляются вместе с отчётом на сервере.

Complete the [mock walkthrough](#local-mock-api) and choose **Open report**
when results are available. For a failed baseline without a report, inspect
the individual gates on the progress screen.

Нажмите **Открыть отчёт** после завершения оценки. Отчёт доступен только
в сессии владельца. Одного идентификатора для доступа недостаточно.

The direct link is `#/assessment/:id/report`. Only the owning session can
read the assessment. Opening this link reads the current session, then the
snapshot, then the report if available. The ID grants no access by itself.
**Available until** gives the result deadline in UTC. Each result has
its own fixed deadline, normally 24 hours after termination. Restart,
revocation or cookie loss can end access earlier. Reload before expiry
to read the latest snapshot. A pending view does not poll. Expiry or a
401 clears the results. After restarting the mock server, reload to verify
that the session is unavailable. Another tab ending the session is detected
on the next protected read.

- In the default case expect REL-001 (DETECTED, incomplete) and REL-002
  (MISSED), 50% detection and 100% scenario coverage. Switch theme or
  language without reloading. See the [default run](docs/report.png) and
  [default case in Russian on mobile](docs/report-mobile.png).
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
and [mobile](docs/analysis-mobile.png) layouts. Set **Status** to
`DETECTED` and **Gate** to `unit`. Add category `REL` and severity `high`.
Only REL-001 remains. The overview still covers both scenarios. Changing
language or theme keeps filters. Opening another report or reloading
clears them. **Reset filters** restores both rows.

Выберите статус `DETECTED` и проверку `unit`, категорию `REL` и
серьёзность `high`. Останется REL-001. В сводке по-прежнему учтены
оба сценария. Смена языка или темы сохраняет фильтры. Для сравнения
обоих сценариев нажмите **Сбросить фильтры**.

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

Keep the `DETECTED` and `unit` filters in the default mock. Focus
**Details** on row #1 REL-001 and press Enter. The [expanded row](docs/evidence.png) still includes both
runs. The finding on line 4 of `sample.go` belongs to `vet` (run #1).
`unit` timed out. Switch language to read the translated recommendation
and press Space to collapse the row.

Choose **Download JSON**. Inspect `gateproof-<assessment_id>.json`. The file
contains both scenarios and both translations. Each click checks the current
report against the displayed document. Restart the mock server and try
again. Access loss clears the report and prevents download. The original
UTC deadline still applies.

Only one exact gate name match within the scenario can identify a run.
If the report changes or access ends, the results disappear and no file
is saved. After a temporary failure, retry the download explicitly.

В отчёте из примера оставьте фильтры `DETECTED` и `unit`.
Перейдите к кнопке **Подробности** в строке #1 REL-001 и нажмите Enter.
В [раскрытой строке](docs/evidence-mobile.png) видны оба запуска.
Проблему в строке 4 файла `sample.go` нашла проверка `vet` (запуск #1).
Проверка `unit` завершилась по таймауту. Смените язык, чтобы прочитать
перевод рекомендации. Пробел сворачивает строку. **Скачать JSON**
сохраняет весь отчёт с обоими сценариями и переводами.

Перезапустите сервер с моком и повторите попытку
скачивания. После потери доступа результаты исчезнут, файл не сохранится.

## Development

Use `pnpm dev` for ordinary development without the mock API. Open the
loopback address printed by Vite. Home (`#/`), the Demo Report
(`#/assessment/demo`) and Online Assessment (`#/assessment`) open from
static assets. Inspection and protected reports need an API.

Use the header buttons to switch language or theme. The first Tab reveals
the skip link. Enter moves focus to the main landmark. Changing section
moves focus there too. Switching language or theme keeps focus on the
control. The only persisted values are `gateproof.locale` (`en` or `ru`)
and `gateproof.theme` (`dark` or `light`). Defaults are English and dark.
If local storage is unavailable, the choices work in memory.

## Design system

Compare the verdict key on [Home in English](docs/home.png) with
[narrow Home in Russian](docs/home-mobile.png). The
[setup example](docs/project-setup.png) shows the second section.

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

## Standalone report viewer

`src/offline.tsx` renders HTML exports from the CLI and Web using the same report
components. It reads the embedded document and uses in-memory preferences.
The local download saves the original JSON. Keep session checks and
authorized downloads in the hosted route.

After changing shared presentation, run `pnpm viewer:refresh` from `web/`
with the pinned tools and commit `internal/report/viewer.html` alongside
the source. Run `pnpm viewer:check` to rebuild in memory and compare bytes.
The template includes third-party notices. When upgrading the validator,
check its [upstream license](scripts/cfworker-LICENSE.md). Neither a Go
build nor a normal SPA build regenerates the template.

После изменения общих компонентов отчёта выполните `pnpm viewer:refresh`
из `web/` с закреплёнными версиями инструментов. Добавьте в коммит
`internal/report/viewer.html` вместе с исходниками. Команда
`pnpm viewer:check` повторяет сборку в памяти и сверяет результат побайтно.
При обновлении валидатора проверьте [текст лицензии](scripts/cfworker-LICENSE.md).
Обычные сборки CLI и Web не перезаписывают шаблон.

## Verification

Run the same checks as [Web CI](../.github/workflows/web-ci.yml) after setup.

```sh
pnpm api:check
pnpm check
pnpm typecheck
pnpm test
pnpm viewer:check
pnpm build
pnpm test:e2e
```

Biome checks formatting and lint rules without writing changes. TypeScript
checks the application, tests and tool configuration. Vitest runs component
tests once. Vite builds `dist/index.html` and `dist/assets/` for a static
server rooted at `dist/`.

Playwright serves the production build on `127.0.0.1:4173` with
`pnpm preview` and starts `pnpm dev:mock` on `127.0.0.1:4174`.
Keep both ports free. Rebuild after edits. See the [browser test guide](e2e/README.md)
for isolation rules, repeated runs and timing comparisons. The suites check static
assets, native SSE, session isolation, history, reload, keyboard focus,
contrast, layout and axe-core accessibility.

Open actual screenshots under `test-results/` for the affected flows in
EN/RU and both themes at 320 and 1280 CSS pixels. Include representative
screenshots in the implementation PR. Obtain independent review from an
agent who did not implement the change. Fix findings and recheck them.

Откройте снимки Playwright в `test-results/`. Проверьте изменённые
экраны на английском и русском, в обеих темах при ширине 320 и 1280
пикселей. Проверьте клавиатурную навигацию, фокус, контраст и вёрстку.
Приложите примеры к PR и передайте изменения на независимое ревью
агенту, который не участвовал в реализации. Исправьте замечания и
повторите проверку.

The Go workflow remains independent. Web dependencies, browser reports and
generated assets stay out of version control.

## Trusted live verification

After setup, run `pnpm exec playwright install webkit` and `pnpm build`
in `web/`, then return to the repository root. Stop other Vite dev servers
in this checkout and leave `127.0.0.1:4175` free for the mock. The switching
tests inspect projects on the mock and gpweb in one browser profile and
revoke access independently without launching an assessment.
Use a dedicated trusted macOS or Linux environment with Git and Go on
PATH. Review both pinned commits for the
[clone URL](https://github.com/unstablehumans/gateproof/tree/62dbbb25e29088dfcce43f67ab3ce4f762f84b63)
and [GitHub page URL](https://github.com/unstablehumans/gateproof/tree/cb2134ea0089dccdd88d163ea64542b0c284526b)
and [the gate](live/vet.yaml) before opting in to native execution.

```sh
GATEPROOF_TEST_LIVE=1 go test -race -tags integration -count=1 -timeout 10m -run '^TestLiveWeb$' ./cmd/gpweb
```

Chromium and WebKit inspect the approved GitHub page without a ref,
then verify session revocation. This only inspects the default branch.
For the pinned page run, select the root Go module and validate the
repository configuration with no scenario overrides. After policy denial,
choose [**Load go vet example**](docs/policy-recovery.png). Review the
replacement and validate again.
The server still checks the command. Confirm native execution only for
the reviewed revision. The test reloads the report and checks both downloads.

В Chromium и WebKit проверка ссылки на разрешённый репозиторий GitHub
без указания ветки только читает проект. Для запуска укажите проверенный
коммит и выберите корневой модуль Go. Оставьте выбор сценариев из
конфигурации и нажмите **Проверить конфигурацию**. Если политика сервера
отклонит файл репозитория, нажмите
[**Загрузить пример go vet**](docs/policy-recovery-mobile.png). Проверьте
YAML и повторно нажмите **Проверить конфигурацию**. Пример заменяет
настройки только для этого запуска. Сервер проверит команду ещё раз.

The test serves the production bundle, exercises the normal public HTTPS
path and creates a disposable private Git repository on a local TLS
upload-pack server with a synthetic reader. Only the integration build
contains the fixture transport. The browser uses the actual API and
supervised runner. Check `test-results/live` for screenshots of [desktop
execution](docs/live-execution.png) and [mobile execution](docs/live-execution-mobile.png).
The opt-in test is separate from standalone CI and the mock walkthrough.

The live report check runs QLT-001 and QLT-002 with the same gate.
It expects one blocked and one missed defect. The browser hides the
second result with filters, opens the first finding, switches to Russian
and downloads JSON and HTML with a fresh authorized read for each.
The public run checks revocation. A second loopback listener uses a
five-second setup window and 60-second result retention for the private run.
The open report expires without
a reload. The CLI then reads the downloaded file offline. Compare the
[desktop report](docs/live-report.png) and [mobile report](docs/live-report-mobile.png)
with the screenshots in `test-results/live`.
